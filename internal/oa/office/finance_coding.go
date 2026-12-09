package office

import (
	"context"
	"database/sql"
	"net/http"
	"slices"
	"strings"

	"workflow/internal/oa/platform"
)

type categoryGroup struct {
	L1 string   `json:"l1"`
	L2 []string `json:"l2"`
}

var financeCategories = []categoryGroup{
	{"采购成本", strings.Fields("产品采购 辅材采购 采购税点 样品采购 外加工采购 代发采购 采购运费 采购差旅费")},
	{"运营费用", strings.Fields("运营支出 店铺费用 合规认证费")},
	{"管理费用", strings.Fields("快递费 水电费 办公费用 职工培训费 差旅费 知识产权服务费 维修费 职工福利费 通讯费 业务招待费 交通费 物业费 房租 招聘费 保险费")},
	{"仓储费用", strings.Fields("仓储耗材 仓储费")},
	{"职工薪酬", strings.Fields("劳务报酬 奖金 津贴和补贴 工资薪金")},
	{"运费", strings.Fields("外贸运费 内贸运费 样品运费")},
}

type financeCategory struct {
	L1 string `json:"l1_category,omitempty"`
	L2 string `json:"l2_category,omitempty"`
}

func categories(w http.ResponseWriter, r *http.Request) {
	platform.JSON(w, 200, map[string]any{"groups": financeCategories})
}
func (c *financeCategory) normalize(legacy string) bool {
	c.L1, c.L2 = strings.TrimSpace(c.L1), strings.TrimSpace(c.L2)
	first, second, path := strings.Cut(legacy, "/")
	first, second = strings.TrimSpace(first), strings.TrimSpace(second)
	if path {
		if first == "" || second == "" || c.L1 != "" && c.L1 != first || c.L2 != "" && c.L2 != second {
			return false
		}
		c.L1, c.L2 = first, second
	} else if c.L2 != "" && first != "" && first != c.L2 {
		return false
	}
	for _, g := range financeCategories {
		if slices.Contains(g.L2, c.L2) || c.L2 == "" && slices.Contains(g.L2, first) {
			if c.L1 != "" && c.L1 != g.L1 {
				return false
			}
			c.L1 = g.L1
			if c.L2 == "" {
				c.L2 = first
			}
			return true
		}
	}
	// A legacy free-text category has no verified taxonomy assignment.
	return !path && c.L1 == "" && c.L2 == ""
}
func (a *application) normalizeCoding() string {
	for _, p := range []struct {
		v *string
		k string
	}{{&a.L1, "一级科目"}, {&a.L2, "二级科目"}} {
		if v := strings.TrimSpace(a.Extra[p.k]); v != "" {
			if *p.v != "" && strings.TrimSpace(*p.v) != v {
				return "单头科目与补充字段不一致"
			}
			*p.v = v
		}
	}
	if !a.financeCategory.normalize("") {
		return "请核对单头一、二级科目的对应关系"
	}
	a.ShopID = strings.TrimSpace(a.ShopID)
	a.Warehouse = strings.TrimSpace(a.Warehouse)
	if len(a.ShopID) > 128 || len(a.Warehouse) > 128 {
		return "店铺或场地名称过长"
	}
	return ""
}

func saveCategoryIndex(ctx context.Context, tx *sql.Tx, d document) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM oa_office_document_coding WHERE document_id=?", d.ID); err != nil {
		return err
	}
	const insert = "INSERT INTO oa_office_document_coding(document_id,line_no,l1_category,l2_category,shop_id,site_warehouse,amount_cents) VALUES(?,?,?,?,?,?,?)"
	head := d.financeCategory
	if d.FinalCategory != nil {
		head = *d.FinalCategory
	}
	if len(d.Items) == 0 {
		if _, err := tx.ExecContext(ctx, insert, d.ID, 0, head.L1, head.L2, d.ShopID, d.Warehouse, d.Amount); err != nil {
			return err
		}
	}
	for i, l := range d.Items {
		if d.FinalCategory != nil {
			l.financeCategory = *d.FinalCategory
		}
		if _, err := tx.ExecContext(ctx, insert, d.ID, i+1, l.L1, l.L2, d.ShopID, d.Warehouse, l.Amount); err != nil {
			return err
		}
	}
	return nil
}
func saveFinanceCoding(ctx context.Context, tx *sql.Tx, d document) error {
	if err := saveCategoryIndex(ctx, tx, d); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM oa_office_document_orders WHERE document_id=?", d.ID); err != nil {
		return err
	}
	for _, l := range d.Orders {
		_, err := tx.ExecContext(ctx, "INSERT INTO oa_office_document_orders(document_id,online_order_no,order_id,shop_id,platform,link_purpose,order_amount_cents,linked_amount_cents,is_brush) VALUES(?,?,?,?,?,?,?,?,?)", d.ID, l.Number, l.ID, l.ShopID, l.Platform, l.Purpose, l.Amount, l.LinkedAmount, l.Brush)
		if err != nil {
			return err
		}
	}
	return nil
}
