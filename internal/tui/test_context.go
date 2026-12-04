package tui

import (
	"fmt"
	"strings"
	"time"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
)

func (m *ui) testContext() string {
	lesson, result := m.lesson, m.last
	var report strings.Builder
	fmt.Fprintf(&report, "%s  %s\n%s · %s", lesson.ID, lesson.Title, testMode(result.Race), outcome(result.State).label)
	if !result.At.IsZero() {
		fmt.Fprintf(&report, " · %s", result.At.Local().Format(time.RFC3339))
	}
	if result.State == "changed" {
		fmt.Fprintf(&report, "\n%s", i18n.Text("test.changedNotice"))
	}
	for _, c := range result.Cases {
		fmt.Fprintf(&report, "\n%s  %s", outcome(c.State).label, c.Name)
	}
	report.WriteByte('\n')
	failure := m.failure
	for _, file := range lessonFiles(*lesson) {
		loc := m.lessonLocation(file.name)
		if loc.Path == failure.Path {
			loc, failure = failure, ide.Location{}
		}
		fmt.Fprintf(&report, "\n%s  %s", file.label, displayLocation(loc, m.catalog.Root))
	}
	if failure.Path != "" {
		fmt.Fprintf(&report, "\n%s", displayLocation(failure, m.catalog.Root))
	}
	if result.Output != "" {
		fmt.Fprintf(&report, "\n\n%s\n%s", i18n.Text("test.log.title"), result.Output)
	}
	return camp.Plain(report.String())
}
