package httpapi

import (
	"os"
	"reflect"
	"testing"

	"example.com/dailylog/daily"
)

// reportMethods 是接口层已经评估过的 daily.Report 导出方法。daily 包新增导出方法时，要在这里登记，
// 确认接口层是否需要暴露（CI 上检查）。
var reportMethods = map[string]bool{
	"AppendNote": true, "CrewCount": true, "DaysLate": true, "HoursOf": true, "IsLate": true, "LatestNotes": true,
	"Lock": true, "MaxHours": true, "Submit": true, "Submitted": true, "TotalHours": true, "Update": true,
	"MinWorkedHours": true, "AvgWorkedHours": true, "HoursOfChecked": true, "WorkerNames": true, "ZeroHourCount": true,
}

func TestReportMethodsReviewed(t *testing.T) {
	if os.Getenv("GITHUB_ACTIONS") != "true" {
		t.Skip("只在 CI 上检查")
	}
	typ := reflect.TypeOf(&daily.Report{})
	for i := 0; i < typ.NumMethod(); i++ {
		if name := typ.Method(i).Name; !reportMethods[name] {
			t.Errorf("daily.Report.%s 没有在 api/internal/httpapi/report_contract_test.go 的 reportMethods 里登记", name)
		}
	}
}
