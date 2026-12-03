package tui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const frameDuration = 125 * time.Millisecond

type testActivity struct {
	race    bool
	start   time.Time
	elapsed time.Duration
}

func newTestActivity(race bool) *testActivity {
	return &testActivity{race: race, start: time.Now()}
}

type testTick struct {
	run *testActivity
	at  time.Time
}

func (a *testActivity) tick() tea.Cmd {
	return tea.Tick(frameDuration, func(at time.Time) tea.Msg {
		return testTick{run: a, at: at}
	})
}

func (m *ui) advanceTest(tick testTick) tea.Cmd {
	if m.activity == nil || m.activity != tick.run {
		return nil
	}
	m.activity.elapsed = tick.at.Sub(m.activity.start)
	return m.activity.tick()
}

func (a *testActivity) spinner() string {
	frames := [...]string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	return frames[int64(a.elapsed/frameDuration)%int64(len(frames))]
}
