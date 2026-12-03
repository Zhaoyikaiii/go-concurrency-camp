package tui

import (
	"fmt"

	"concurrency.camp/internal/camp"
)

func testMode(race bool) string {
	if race {
		return "竞态检测"
	}
	return "普通测试"
}

func (m *ui) testContent() []string {
	if a := m.activity; a != nil {
		title := testMode(a.race) + "运行中"
		if m.message == "正在取消" {
			title = "正在取消" + testMode(a.race)
		}
		return []string{
			m.paint(accent, a.spinner()+" "+title),
			m.paint(muted, fmt.Sprintf("已用时 %d 秒", int(a.elapsed.Seconds()))),
		}
	}
	r := m.last
	title := m.badge(r.State) + "  " + m.paint(heading, testMode(r.Race))
	if !r.At.IsZero() {
		title += m.paint(muted, "  ·  "+r.At.Local().Format("01-02 15:04:05"))
	}
	lines := []string{title}
	if r.State == "blocked" {
		return append(lines, m.wrap(r.Output)...)
	}
	if r.At.IsZero() {
		help := "按 t 开始普通测试。"
		if m.lesson.SupportsRace() {
			help += "按 r 开始竞态检测。"
		}
		return append(lines, m.wrap(help)...)
	}
	if r.State == "changed" {
		lines = append(lines, m.wrap("答案已修改，以下是上次验题的结果。")...)
	}
	lines = append(lines, m.caseLines(r.Cases)...)
	if r.Output != "" {
		lines = append(lines, "", m.paint(heading, "测试日志"))
		lines = append(lines, m.wrap(r.Output)...)
	}
	return lines
}

func (m *ui) caseLines(cases []camp.Case) []string {
	if len(cases) == 0 {
		return nil
	}
	passed := 0
	for _, c := range cases {
		if c.State == "pass" {
			passed++
		}
	}
	lines := []string{"", m.paint(heading, fmt.Sprintf("用例  %d/%d 通过", passed, len(cases)))}
	for _, c := range cases {
		i := outcome(c.State)
		row := m.wrap(i.symbol + " " + i.label + "  " + lineText(c.Name))
		for _, s := range row {
			lines = append(lines, m.paint(i.style, s))
		}
	}
	return lines
}
