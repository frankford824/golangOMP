package mysqlrepo

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"workflow/repo"
)

func TestProductIIDPageSizeAndExactOrder(t *testing.T) {
	key := mysqlSchemaCacheKey{kind: "column", table: "products", column: "i_id_gen"}
	old, ok := mysqlSchemaPresenceCache.Load(key)
	storeMySQLSchemaPresenceCache(key, true)
	t.Cleanup(func() {
		if ok {
			mysqlSchemaPresenceCache.Store(key, old)
		} else {
			mysqlSchemaPresenceCache.Delete(key)
		}
	})

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	products := NewProductRepo(&DB{db: db})
	for _, size := range []int{100, 101, 160, 200} {
		mock.ExpectQuery("SELECT COUNT.*FROM products WHERE i_id_gen IS NOT NULL GROUP BY i_id").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(4080))
		mock.ExpectQuery("ORDER BY product_count DESC, i_id ASC LIMIT .* OFFSET").WithArgs(size, size).WillReturnRows(sqlmock.NewRows([]string{"i_id", "category", "category_name", "product_count"}).AddRow("KT", nil, nil, 1))
		rows, total, err := products.ListIIDs(context.Background(), repo.ProductIIDListFilter{Page: 2, PageSize: size})
		if err != nil || total != 4080 || len(rows) != 1 {
			t.Fatalf("page size %d: total=%d, rows=%d, err=%v", size, total, len(rows), err)
		}
	}
	mock.ExpectQuery("SELECT COUNT.*product_name LIKE").WithArgs("%喷绘%", "%喷绘%", "%喷绘%", "%喷绘%", "%喷绘%").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(300))
	mock.ExpectQuery("ORDER BY \\(i_id = \\?\\) DESC, product_count DESC, i_id ASC LIMIT").WithArgs("%喷绘%", "%喷绘%", "%喷绘%", "%喷绘%", "%喷绘%", "喷绘", 1, 0).WillReturnRows(sqlmock.NewRows([]string{"i_id", "category", "category_name", "product_count"}).AddRow("喷绘", nil, nil, 1))
	rows, _, err := products.ListIIDs(context.Background(), repo.ProductIIDListFilter{Q: " 喷绘 ", Page: 1, PageSize: 1})
	if err != nil || len(rows) != 1 || rows[0].IID != "喷绘" {
		t.Fatalf("exact lookup: %v %v", rows, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
