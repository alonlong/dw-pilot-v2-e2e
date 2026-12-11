package daily

import (
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"
)

// day 构造某天某时刻的时间（UTC），便于测试。
func day(month time.Month, d, hour int) time.Time {
	return time.Date(2026, month, d, hour, 0, 0, 0, time.UTC)
}

func TestNewReportTruncatesDate(t *testing.T) {
	r := NewReport("J1", day(10, 1, 15))
	if want := day(10, 1, 0); !r.BusinessDate.Equal(want) {
		t.Fatalf("BusinessDate = %v, want %v", r.BusinessDate, want)
	}
	if r.Submitted() {
		t.Fatal("new report should not be submitted")
	}
}

func TestSubmit(t *testing.T) {
	r := NewReport("J1", day(10, 1, 0))
	at := day(10, 1, 18)
	if err := r.Submit(at); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if !r.SubmittedAt.Equal(at) {
		t.Fatalf("SubmittedAt = %v, want %v", r.SubmittedAt, at)
	}
	if err := r.Submit(day(10, 2, 9)); !errors.Is(err, ErrAlreadySubmitted) {
		t.Fatalf("second Submit err = %v, want ErrAlreadySubmitted", err)
	}
	if !r.SubmittedAt.Equal(at) {
		t.Fatal("second Submit must not change SubmittedAt")
	}
}

func TestUpdateUnlocked(t *testing.T) {
	tests := []struct {
		name    string
		crew    map[string]float64
		wantErr error
		want    float64
	}{
		{"set hours", map[string]float64{"张三": 8, "李四": 6.5}, nil, 14.5},
		{"negative hours rejected", map[string]float64{"张三": -1}, ErrNegativeHours, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			err := r.Update(tt.crew)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update err = %v, want %v", err, tt.wantErr)
			}
			if got := r.TotalHours(); got != tt.want {
				t.Fatalf("TotalHours = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestUpdate_AC1：单人单日工时不超过 MaxDayHours 时可以保存，24 小时本身也可以。
func TestUpdate_AC1(t *testing.T) {
	tests := []struct {
		name string
		crew map[string]float64
		want float64
	}{
		{"exactly 24 hours", map[string]float64{"张三": 24}, 24},
		{"zero hours", map[string]float64{"张三": 0}, 0},
		{"several workers at 24", map[string]float64{"甲": 24, "乙": 24}, 48},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.Update(tt.crew); err != nil {
				t.Fatalf("Update err = %v, want nil", err)
			}
			if !reflect.DeepEqual(r.Crew, tt.crew) {
				t.Fatalf("Crew = %v, want %v", r.Crew, tt.crew)
			}
			if got := r.TotalHours(); got != tt.want {
				t.Fatalf("TotalHours = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestUpdate_AC2：任一工人工时超过 MaxDayHours 时返回 ErrHoursExceedDay，且原有工时不变。
func TestUpdate_AC2(t *testing.T) {
	tests := []struct {
		name string
		crew map[string]float64
	}{
		{"single worker 24.01", map[string]float64{"张三": 24.01}},
		{"one of several over limit", map[string]float64{"甲": 8, "乙": 80}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.Update(map[string]float64{"甲": 6, "丙": 7.5}); err != nil {
				t.Fatalf("initial Update: %v", err)
			}
			before := map[string]float64{"甲": 6, "丙": 7.5}
			err := r.Update(tt.crew)
			if !errors.Is(err, ErrHoursExceedDay) {
				t.Fatalf("Update err = %v, want ErrHoursExceedDay", err)
			}
			if !reflect.DeepEqual(r.Crew, before) {
				t.Fatalf("Crew = %v, want unchanged %v", r.Crew, before)
			}
		})
	}
}

// TestUpdate_AC2_NegativeFirst：负数与超限并存时固定返回 ErrNegativeHours，且原有工时不变。
func TestUpdate_AC2_NegativeFirst(t *testing.T) {
	tests := []struct {
		name string
		crew map[string]float64
	}{
		{"negative before exceed by name", map[string]float64{"甲": -1, "乙": 80}},
		{"exceed before negative by name", map[string]float64{"甲": 80, "乙": -1}},
		{"many workers mixed", map[string]float64{"甲": 25, "乙": 8, "丙": 30, "丁": -0.5, "戊": 100}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// map 遍历顺序随机，重复多次确认结果稳定。
			for i := 0; i < 50; i++ {
				r := NewReport("J1", day(10, 1, 0))
				if err := r.Update(map[string]float64{"甲": 6, "丙": 7.5}); err != nil {
					t.Fatalf("initial Update: %v", err)
				}
				before := map[string]float64{"甲": 6, "丙": 7.5}
				err := r.Update(tt.crew)
				if !errors.Is(err, ErrNegativeHours) {
					t.Fatalf("Update err = %v, want ErrNegativeHours", err)
				}
				if errors.Is(err, ErrHoursExceedDay) {
					t.Fatalf("Update err = %v, must not be ErrHoursExceedDay", err)
				}
				if !reflect.DeepEqual(r.Crew, before) {
					t.Fatalf("Crew = %v, want unchanged %v", r.Crew, before)
				}
			}
		})
	}
}

func TestAppendNote(t *testing.T) {
	tests := []struct {
		name   string
		locked bool
	}{
		{"unlocked", false},
		{"locked", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if tt.locked {
				r.Lock()
			}
			for _, n := range []string{"混凝土浇筑完成", "下午有雨"} {
				if err := r.AppendNote(n); err != nil {
					t.Fatalf("AppendNote(%q): %v", n, err)
				}
			}
			if len(r.Notes) != 2 || r.Notes[0] != "混凝土浇筑完成" || r.Notes[1] != "下午有雨" {
				t.Fatalf("Notes = %v", r.Notes)
			}
			if err := r.AppendNote(""); !errors.Is(err, ErrEmptyNote) {
				t.Fatalf("empty note err = %v, want ErrEmptyNote", err)
			}
		})
	}
}

func TestAppendNoteValidation(t *testing.T) {
	tests := []struct {
		name    string
		note    string
		wantErr error
		wantLen int
	}{
		{"blank spaces", "   ", ErrEmptyNote, 0},
		{"tabs and newlines", " \t\n", ErrEmptyNote, 0},
		{"500 chinese chars ok", strings.Repeat("字", 500), nil, 1},
		{"501 chinese chars too long", strings.Repeat("字", 501), ErrNoteTooLong, 0},
		// 长度按原文计算：原文 501 字，去空白后 500 字，仍然超长。
		{"500 chinese chars plus trailing space too long", strings.Repeat("字", 500) + " ", ErrNoteTooLong, 0},
		{"ideographic space and crlf", ideoSpace + cr + "\n", ErrEmptyNote, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			err := r.AppendNote(tt.note)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("AppendNote err = %v, want %v", err, tt.wantErr)
			}
			if len(r.Notes) != tt.wantLen {
				t.Fatalf("len(Notes) = %d, want %d", len(r.Notes), tt.wantLen)
			}
		})
	}
}

// 测试里用到的不可见字符，在代码里构造，避免源码中出现难以分辨的字符。
var (
	ideoSpace = string(rune(0x3000)) // 全角空格
	nbsp      = string(rune(0x00a0)) // 不换行空格
	zwsp      = string(rune(0x200b)) // 零宽空格
	cr        = string(rune(0x000d)) // 回车
)

// TestAppendNote_AC1：追加的备注去掉首尾空白后保存；零宽字符不算空白。
func TestAppendNote_AC1(t *testing.T) {
	tests := []struct {
		name, note, want string
	}{
		{"ideographic space and crlf", ideoSpace + "现场停电两小时" + cr + "\n", "现场停电两小时"},
		{"tab nbsp and space", "\t" + nbsp + "备注 ", "备注"},
		{"zero width space kept", zwsp + "备注", zwsp + "备注"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.AppendNote(tt.note); err != nil {
				t.Fatalf("AppendNote(%q): %v", tt.note, err)
			}
			if got := r.Notes[len(r.Notes)-1]; got != tt.want {
				t.Fatalf("last note = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestAppendNote_AC2：只去首尾空白，备注中间的空白和换行保留。
func TestAppendNote_AC2(t *testing.T) {
	tests := []struct {
		name, note, want string
	}{
		{"inner newline kept", "  第一行\n第二行  ", "第一行\n第二行"},
		{"inner ideographic space and crlf kept", "甲" + ideoSpace + "乙" + cr + "\n丙", "甲" + ideoSpace + "乙" + cr + "\n丙"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.AppendNote(tt.note); err != nil {
				t.Fatalf("AppendNote(%q): %v", tt.note, err)
			}
			if got := r.Notes[len(r.Notes)-1]; got != tt.want {
				t.Fatalf("last note = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLatestNotes(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want []string
	}{
		{"latest 2", 2, []string{"c", "b"}},
		{"n larger than total", 5, []string{"c", "b", "a"}},
		{"zero", 0, []string{}},
		{"negative", -1, []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			for _, n := range []string{"a", "b", "c"} {
				if err := r.AppendNote(n); err != nil {
					t.Fatal(err)
				}
			}
			if got := r.LatestNotes(tt.n); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("LatestNotes(%d) = %v, want %v", tt.n, got, tt.want)
			}
			if !reflect.DeepEqual(r.Notes, []string{"a", "b", "c"}) {
				t.Fatalf("Notes order changed: %v", r.Notes)
			}
		})
	}
}

func TestLock(t *testing.T) {
	r := NewReport("J1", day(10, 1, 0))
	r.Lock()
	if !r.Locked {
		t.Fatal("Lock should set Locked")
	}
}

// TestCrewCount_AC1：工时大于 0 的工人才计入出工人数。
func TestCrewCount_AC1(t *testing.T) {
	tests := []struct {
		name string
		crew map[string]float64
		want int
	}{
		{"mixed hours", map[string]float64{"甲": 8, "乙": 0, "丙": 4.5}, 2},
		{"all zero", map[string]float64{"甲": 0, "乙": 0}, 0},
		{"all positive", map[string]float64{"甲": 8, "乙": 4.5}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.Update(tt.crew); err != nil {
				t.Fatalf("Update err = %v", err)
			}
			if got := r.CrewCount(); got != tt.want {
				t.Fatalf("CrewCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestCrewCount_AC2：没有任何工人时返回 0，Crew 为 nil 也不 panic。
func TestCrewCount_AC2(t *testing.T) {
	tests := []struct {
		name   string
		report *Report
	}{
		{"empty crew from NewReport", NewReport("J1", day(10, 1, 0))},
		{"nil crew", &Report{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.report.CrewCount(); got != 0 {
				t.Fatalf("CrewCount() = %d, want 0", got)
			}
		})
	}
}

// TestWorkerNames_AC1：返回全部登记工人的姓名（含工时为 0 的工人），按 sort.Strings 升序。
func TestWorkerNames_AC1(t *testing.T) {
	tests := []struct {
		name  string
		crew  map[string]float64
		names []string // 期望的姓名，未排序
	}{
		{"8、0、4.5 三名工人", map[string]float64{"甲": 8, "乙": 0, "丙": 4.5}, []string{"丙", "乙", "甲"}},
		{"只有一名工人", map[string]float64{"张三": 8}, []string{"张三"}},
		{"拉丁字母姓名", map[string]float64{"Charlie": 1, "alice": 2, "Bob": 0}, []string{"alice", "Bob", "Charlie"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.Update(tt.crew); err != nil {
				t.Fatalf("Update err = %v", err)
			}
			want := append([]string(nil), tt.names...)
			sort.Strings(want)
			got := r.WorkerNames()
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("WorkerNames() = %v, want %v", got, want)
			}
			for name, h := range tt.crew {
				if h == 0 && !slices.Contains(got, name) {
					t.Fatalf("WorkerNames() = %v, missing zero-hour worker %q", got, name)
				}
			}
		})
	}
}

// TestWorkerNames_AC2：没有任何工人时返回长度为 0 的非 nil 切片；Crew 为 nil 或接收者为 nil 也不 panic。
func TestWorkerNames_AC2(t *testing.T) {
	tests := []struct {
		name   string
		report *Report
	}{
		{"新建日报 Crew 为空映射", NewReport("J1", day(10, 1, 0))},
		{"零值日报 Crew 为 nil", &Report{}},
		{"nil 接收者", (*Report)(nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.report.WorkerNames()
			if len(got) != 0 {
				t.Fatalf("len(WorkerNames()) = %d, want 0", len(got))
			}
			if got == nil {
				t.Fatal("WorkerNames() = nil, want empty non-nil slice")
			}
		})
	}
}

// TestOvertimeCount_AC1：工时严格大于 OvertimeThresholdHours（8 小时）的工人才计入加班人数。
func TestOvertimeCount_AC1(t *testing.T) {
	tests := []struct {
		name string
		crew map[string]float64
		want int
	}{
		{"8、10、9.5 三名工人", map[string]float64{"甲": 8, "乙": 10, "丙": 9.5}, 2},
		{"正好 8 小时不算加班", map[string]float64{"甲": 8, "乙": 8.01}, 1},
		{"全部不超过 8 小时", map[string]float64{"甲": 8, "乙": 0}, 0},
		{"工时上限 24 小时", map[string]float64{"甲": 24}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if err := r.Update(tt.crew); err != nil {
				t.Fatalf("Update err = %v", err)
			}
			if got := r.OvertimeCount(); got != tt.want {
				t.Fatalf("OvertimeCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestOvertimeCount_AC2：没有任何工人时返回 0；Crew 为 nil 或接收者为 nil 也不 panic。
func TestOvertimeCount_AC2(t *testing.T) {
	tests := []struct {
		name   string
		report *Report
	}{
		{"新建日报 Crew 为空映射", NewReport("J1", day(10, 1, 0))},
		{"零值日报 Crew 为 nil", &Report{}},
		{"nil 接收者", (*Report)(nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.report.OvertimeCount(); got != 0 {
				t.Fatalf("OvertimeCount() = %d, want 0", got)
			}
		})
	}
}

func TestLateness(t *testing.T) {
	tests := []struct {
		name      string
		submitted time.Time // 零值表示未提交
		wantLate  bool
	}{
		{"not submitted", time.Time{}, false},
		{"same day morning", day(10, 1, 8), false},
		{"same day late evening", day(10, 1, 23), false},
		{"very late", day(10, 10, 9), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewReport("J1", day(10, 1, 0))
			if !tt.submitted.IsZero() {
				if err := r.Submit(tt.submitted); err != nil {
					t.Fatal(err)
				}
			}
			if got := r.IsLate(); got != tt.wantLate {
				t.Fatalf("IsLate = %v, want %v", got, tt.wantLate)
			}
			if !tt.wantLate && r.DaysLate() != 0 {
				t.Fatalf("DaysLate = %d, want 0 for on-time report", r.DaysLate())
			}
			if tt.wantLate && r.DaysLate() <= 0 {
				t.Fatalf("DaysLate = %d, want > 0 for late report", r.DaysLate())
			}
		})
	}
}
