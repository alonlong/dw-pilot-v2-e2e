package daily

import (
	"os"
	"reflect"
	"strings"
	"testing"
)

// TestAPIRegistry 只在 GitHub Actions 上运行：Report 的每个导出方法都要在 daily/API.md 登记一行（- `方法名`）。
func TestAPIRegistry(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("只在 CI 上检查")
	}
	doc, err := os.ReadFile("API.md")
	if err != nil {
		t.Fatalf("读取 daily/API.md：%v", err)
	}
	typ := reflect.TypeOf(&Report{})
	for i := 0; i < typ.NumMethod(); i++ {
		name := typ.Method(i).Name
		if !strings.Contains(string(doc), "`"+name+"`") {
			t.Errorf("daily/API.md 缺少 Report.%s 的登记（每个导出方法一行：- `%s`）", name, name)
		}
	}
}
