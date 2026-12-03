package tui

import (
	"fmt"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func testMode(race bool) string {
	if race {
		return i18n.Text("test.mode.race")
	}
	return i18n.Text("test.mode.standard")
}

func (m *ui) testContent() []string {
	if a := m.activity; a != nil {
		title := fmt.Sprintf(i18n.Text("test.progress.running"), testMode(a.race))
		if m.message == i18n.Text("test.canceling") {
			title = fmt.Sprintf(i18n.Text("test.progress.canceling"), testMode(a.race))
		}
		return []string{
			m.paint(accent, a.spinner()+" "+title),
			m.paint(muted, fmt.Sprintf(i18n.Text("test.progress.elapsed"), int(a.elapsed.Seconds()))),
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
		help := i18n.Text("test.empty.standard")
		if m.lesson.SupportsRace() {
			help += i18n.Text("test.empty.race")
		}
		return append(lines, m.wrap(help)...)
	}
	if r.State == "changed" {
		lines = append(lines, m.wrap(i18n.Text("test.changedNotice"))...)
	}
	lines = append(lines, m.caseLines(r.Cases)...)
	if r.Output != "" {
		lines = append(lines, "", m.paint(heading, i18n.Text("test.log.title")))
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
	lines := []string{"", m.paint(heading, fmt.Sprintf(i18n.Text("test.cases.passed"), passed, len(cases)))}
	for _, c := range cases {
		i := outcome(c.State)
		row := m.wrap(i.symbol + " " + i.label + "  " + lineText(c.Name))
		for _, s := range row {
			lines = append(lines, m.paint(i.style, s))
		}
	}
	return lines
}
