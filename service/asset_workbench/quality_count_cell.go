package assetworkbench

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/xuri/excelize/v2"

	"workflow/domain"
)

var qualityOrderLike = regexp.MustCompile(`^[0-9]{12,}$|^[0-9]{6}-[0-9]{6,}$`)
var qualityNameLike = regexp.MustCompile(`^\p{Han}{2,5}$`)

// Report cell positions from the actual header layout, including any template preamble.
func qualityCountCellError(rows [][]string, first, countCol, nameCol int, hasName bool, orderCol int, hasOrder bool) *domain.AppError {
	col, _ := excelize.ColumnNumberToName(countCol + 1)
	firstCell := fmt.Sprintf("%s%d", col, first+1)
	raw := []rune(excelCell(rows[first], countCol))
	value := string(raw)
	if len(raw) > 32 {
		value = string(raw[:32]) + "…"
	}
	message := fmt.Sprintf("%s「出错张数」填了“%s”，请填写大于或等于 0 的整数。", firstCell, value)
	count, last := 1, first
	swapped := func(row []string) bool {
		return hasName && hasOrder && excelOptionalCell(row, orderCol, hasOrder) == "" && qualityOrderLike.MatchString(excelOptionalCell(row, nameCol, hasName)) && qualityNameLike.MatchString(strings.TrimSpace(excelCell(row, countCol)))
	}
	likelyShift := swapped(rows[first])
	for i := first + 1; i < len(rows); i++ {
		text := strings.TrimSpace(excelCell(rows[i], countCol))
		if text == "" {
			continue
		}
		if _, err := parseExcelNonNegativeInt(text, "error_count", i+1); err != nil {
			count++
			last = i
			likelyShift = likelyShift && swapped(rows[i])
		}
	}
	if count > 1 {
		if last-first+1 == count {
			message += fmt.Sprintf("\n请检查 %s 至 %s%d，共 %d 行。", firstCell, col, last+1, count)
		} else {
			message += fmt.Sprintf("\n本表的「出错张数」共有 %d 行填写错误，请检查 %s 列。", count, col)
		}
	}
	if likelyShift {
		name, _ := excelize.ColumnNumberToName(nameCol + 1)
		order, _ := excelize.ColumnNumberToName(orderCol + 1)
		message += fmt.Sprintf("\n这些错误行疑似列错位。请逐行核对：先把 %s 列的订单号复制到 %s 列「线上订单号」（保留文本格式），再把 %s 列的姓名复制到 %s 列「出错人」，最后在 %s 列填写每条记录实际出错的张数。", name, order, col, name, col)
	}
	return domain.NewAppError(domain.ErrCodeInvalidRequest, message, map[string]int{"row": first + 1})
}
