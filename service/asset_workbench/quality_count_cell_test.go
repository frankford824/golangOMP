package assetworkbench

import (
	"strings"
	"testing"
)

func TestQualityCountCellError(t *testing.T) {
	rows := [][]string{{"说明"}, {"线上订单号", "出错张数", "出错人"}, {"", "小明", "261030-098880734784009"}, {"", "小红", "3317160828062000769"}}
	_, err := parseErrorRecordsSheet(rows, 1)
	if err == nil {
		t.Fatal("expected review failure")
	}
	for _, want := range []string{"B3", "小明", "B3 至 B4，共 2 行", "C 列的订单号复制到 A 列", "B 列的姓名复制到 C 列"} {
		if !strings.Contains(err.Message, want) {
			t.Errorf("missing %q: %s", want, err.Message)
		}
	}
	rows = append(rows, []string{"", " ", "测试"}, []string{"", "-1", "测试"})
	_, err = parseErrorRecordsSheet(rows, 1)
	if err == nil || !strings.Contains(err.Message, "3 行填写错误") || strings.Contains(err.Message, "列错位") {
		t.Fatalf("mixed error types: %+v", err)
	}
}
