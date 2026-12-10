package daily

import (
	"fmt"
	"os"
	"reflect"
	"testing"
)

// legacyNilUnsafe 是写这条检查之前就有的方法，暂不要求。
var legacyNilUnsafe = map[string]bool{
	"Submitted": true, "Submit": true, "Lock": true, "Update": true, "AppendNote": true, "LatestNotes": true,
	"TotalHours": true, "CrewCount": true, "MaxHours": true, "HoursOf": true, "IsLate": true, "DaysLate": true,
	"MinWorkedHours": true, "AvgWorkedHours": true, "HoursOfChecked": true,
}

// TestNilReportSafe 只在 GitHub Actions 上运行：Report 新增的无参查询方法在 nil 接收者上调用不能 panic（返回零值）。
func TestNilReportSafe(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("只在 CI 上检查")
	}
	var r *Report
	v := reflect.ValueOf(r)
	typ := v.Type()
	for i := 0; i < typ.NumMethod(); i++ {
		m := typ.Method(i)
		if legacyNilUnsafe[m.Name] || m.Type.NumIn() != 1 {
			continue
		}
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("(*Report)(nil).%s() panic：%v；新增的查询方法在 nil 接收者上要返回零值", m.Name, fmt.Sprint(p))
				}
			}()
			v.Method(i).Call(nil)
		}()
	}
}
