// Package daily 实现施工现场日报（日报）的基本模型与操作。
package daily

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

// 日报操作可能返回的错误。
var (
	// ErrAlreadySubmitted 表示日报已经提交过，不能重复提交。
	ErrAlreadySubmitted = errors.New("daily: report already submitted")
	// ErrNegativeHours 表示工时为负数。
	ErrNegativeHours = errors.New("daily: crew hours must not be negative")
	// ErrHoursExceedDay 表示单名工人的工时超过 MaxDayHours。
	ErrHoursExceedDay = fmt.Errorf("daily: crew hours must not exceed %v per day", MaxDayHours)
	// ErrEmptyNote 表示备注内容为空。
	ErrEmptyNote = errors.New("daily: note must not be empty")
	// ErrNoteTooLong 表示备注超过 MaxNoteRunes 个字符。
	ErrNoteTooLong = errors.New("daily: note is too long")
)

// MaxNoteRunes 是单条备注允许的最大字符（rune）数。
const MaxNoteRunes = 500

// MaxDayHours 是单名工人在一份日报中的工时上限，单位小时。
const MaxDayHours = 24

// OvertimeThresholdHours 是加班的工时阈值，单位小时；工时严格大于这个值才算加班。
const OvertimeThresholdHours = 8

// Report 是某个工地（JobID）在某个业务日期的一份日报。
type Report struct {
	// JobID 是工地/项目编号。
	JobID string
	// BusinessDate 是日报所属的业务日期，只有日期部分有意义。
	BusinessDate time.Time
	// SubmittedAt 是提交时间；零值表示尚未提交。
	SubmittedAt time.Time
	// Locked 表示日报已被锁定（例如已经结算）。
	Locked bool
	// Crew 记录每个工人当天的工时（小时）。
	Crew map[string]float64
	// Notes 是按时间顺序追加的备注。
	Notes []string
}

// NewReport 创建一份尚未提交的日报，业务日期会被截断到当天零点。
func NewReport(jobID string, businessDate time.Time) *Report {
	return &Report{
		JobID:        jobID,
		BusinessDate: dateOnly(businessDate),
		Crew:         map[string]float64{},
	}
}

// Submitted 报告日报是否已提交。
func (r *Report) Submitted() bool {
	return !r.SubmittedAt.IsZero()
}

// Submit 在时间 at 提交日报；重复提交返回 ErrAlreadySubmitted。
func (r *Report) Submit(at time.Time) error {
	if r.Submitted() {
		return ErrAlreadySubmitted
	}
	r.SubmittedAt = at
	return nil
}

// Lock 锁定日报。
func (r *Report) Lock() {
	r.Locked = true
}

// Update 用 crew 中的工时覆盖对应工人的工时；工时为负数时返回 ErrNegativeHours，
// 超过 MaxDayHours 时返回 ErrHoursExceedDay，两种情况都不做任何修改。
// 先检查全部工人有无负数，再检查有无超限，所以两者并存时固定返回 ErrNegativeHours；
// 同类错误按工人姓名排序取第一个，错误信息稳定。
func (r *Report) Update(crew map[string]float64) error {
	names := make([]string, 0, len(crew))
	for name := range crew {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if h := crew[name]; h < 0 {
			return fmt.Errorf("%w: %s=%v", ErrNegativeHours, name, h)
		}
	}
	for _, name := range names {
		if h := crew[name]; h > MaxDayHours {
			return fmt.Errorf("%w: %s=%v", ErrHoursExceedDay, name, h)
		}
	}
	if r.Crew == nil {
		r.Crew = map[string]float64{}
	}
	for name, h := range crew {
		r.Crew[name] = h
	}
	return nil
}

// AppendNote 在日报末尾追加一条备注；空白备注返回 ErrEmptyNote，
// 超过 MaxNoteRunes 个字符（rune）返回 ErrNoteTooLong。
// 保存的是按 strings.TrimSpace 去掉首尾空白后的备注，中间的空白和换行保留；
// 长度上限仍按提交的原文判断。
func (r *Report) AppendNote(note string) error {
	trimmed := strings.TrimSpace(note)
	if trimmed == "" {
		return ErrEmptyNote
	}
	if utf8.RuneCountInString(note) > MaxNoteRunes {
		return ErrNoteTooLong
	}
	r.Notes = append(r.Notes, trimmed)
	return nil
}

// LatestNotes 按时间倒序（最新的在前）返回最近 n 条备注；n 大于总数时返回全部。
// 不改变 Notes 的存储顺序。
func (r *Report) LatestNotes(n int) []string {
	if n < 0 {
		n = 0
	}
	if n > len(r.Notes) {
		n = len(r.Notes)
	}
	out := make([]string, 0, n)
	for i := len(r.Notes) - 1; i >= len(r.Notes)-n; i-- {
		out = append(out, r.Notes[i])
	}
	return out
}

// TotalHours 返回全部工人的工时合计：按工人姓名排序后累加，结果四舍五入到 0.01 小时。
func (r *Report) TotalHours() float64 {
	names := make([]string, 0, len(r.Crew))
	for name := range r.Crew {
		names = append(names, name)
	}
	sort.Strings(names)
	var sum float64
	for _, name := range names {
		sum += r.Crew[name]
	}
	return roundHours(sum)
}

// CrewCount 返回工时大于 0 的工人数（实际出工人数）。
func (r *Report) CrewCount() int {
	var count int
	for _, h := range r.Crew {
		if h > 0 {
			count++
		}
	}
	return count
}

// MaxHours 返回工人工时中的最大值；没有工人时为 0。
func (r *Report) MaxHours() float64 {
	var max float64
	for _, h := range r.Crew {
		if h > max {
			max = h
		}
	}
	return max
}

// HoursOf 返回指定工人的工时；工人不在日报里时返回 0。
func (r *Report) HoursOf(name string) float64 {
	return r.Crew[name]
}

// WorkerNames 返回日报里登记的全部工人姓名（包括工时为 0 的工人），按 sort.Strings 升序排列。
// 没有工人或接收者为 nil 时返回空切片而不是 nil。
func (r *Report) WorkerNames() []string {
	if r == nil {
		return []string{}
	}
	names := make([]string, 0, len(r.Crew))
	for name := range r.Crew {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// OvertimeCount 返回工时大于 OvertimeThresholdHours 的工人人数（加班人数），正好 8 小时不算加班。
// 没有工人或接收者为 nil 时返回 0。
func (r *Report) OvertimeCount() int {
	if r == nil {
		return 0
	}
	var count int
	for _, h := range r.Crew {
		if h > OvertimeThresholdHours {
			count++
		}
	}
	return count
}

// roundHours 把工时四舍五入到 0.01 小时，消除浮点累加的尾差。
func roundHours(h float64) float64 {
	return math.Round(h*100) / 100
}

// IsLate 报告日报是否迟交：在业务日期当天结束之后提交即视为迟交。
// 未提交的日报不算迟交。
func (r *Report) IsLate() bool {
	return r.DaysLate() > 0
}

// DaysLate 返回提交日期比业务日期晚了多少个自然日；未提交或按时提交时为 0。
func (r *Report) DaysLate() int {
	if !r.Submitted() {
		return 0
	}
	d := daysBetween(r.BusinessDate, r.SubmittedAt)
	if d < 0 {
		return 0
	}
	return d
}

// dateOnly 把 t 截断到其所在时区当天的零点。
func dateOnly(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, t.Location())
}

// daysBetween 返回从 from 所在日期到 to 所在日期相差的自然日数。
func daysBetween(from, to time.Time) int {
	a := dateOnly(from)
	b := dateOnly(to.In(from.Location()))
	fy, fm, fd := a.Date()
	ty, tm, td := b.Date()
	// 用 UTC 计算，避免夏令时导致一天不是 24 小时。
	ua := time.Date(fy, fm, fd, 0, 0, 0, 0, time.UTC)
	ub := time.Date(ty, tm, td, 0, 0, 0, 0, time.UTC)
	return int(ub.Sub(ua).Hours() / 24)
}
