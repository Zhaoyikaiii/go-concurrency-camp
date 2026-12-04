package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	"concurrency.camp/internal/tutor"
	tea "github.com/charmbracelet/bubbletea"
)

type runDone struct {
	result camp.Result
	err    error
}
type replyDone struct {
	requestID        int
	question, answer string
	err              error
}
type editDone struct {
	id  string
	err error
}

type actionDone struct {
	status string
	err    error
}

type ui struct {
	ctx      context.Context
	catalog  camp.Catalog
	cwd      string
	ide      ide.Services
	mentor   *mentorPage
	link     *mentorLink
	copyText func(context.Context, string) (string, error)

	rows             []camp.Lesson
	lesson           *camp.Lesson
	lastLessonID     string
	index, scroll    int
	level, tab       int
	width, height    int
	color, apiTutor  bool
	query, input     string
	editing, message string
	busy             string
	cancel           context.CancelFunc
	activity         *testActivity

	hints    map[string]int
	history  map[string][]tutor.Message
	progress map[string][2]string
	results  [2]camp.Result
	last     camp.Result
	failure  ide.Location
	versions *answerHistory
	reader   *lessonReader
}

// Run opens the lesson catalog or starts at the selected lesson.
func Run(ctx context.Context, c camp.Catalog, cwd string, selected *camp.Lesson, in io.Reader, out io.Writer) error {
	m := newUI(ctx, c, cwd)
	m.copyText = clipboardWriter(out)
	disconnect, linkErr := m.connectMentor()
	if linkErr == nil {
		defer disconnect()
	}
	if selected != nil {
		m.open(*selected)
	}
	if linkErr != nil {
		m.message = linkErr.Error()
	}
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithAltScreen(), tea.WithInput(in), tea.WithOutput(out)).Run()
	if ctx.Err() != nil {
		return nil
	}
	return err
}

func newUI(ctx context.Context, c camp.Catalog, cwd string) *ui {
	_, noColor := os.LookupEnv("NO_COLOR")
	m := &ui{
		ctx: ctx, catalog: c, cwd: cwd, ide: ide.Configured(c.Root),
		copyText: clipboardWriter(nil),
		rows:     c.Lessons, width: 80, height: 24,
		apiTutor: tutor.Enabled(),
		color:    !noColor && os.Getenv("TERM") != "dumb",
		hints:    make(map[string]int), history: make(map[string][]tutor.Message),
		progress: make(map[string][2]string),
	}
	results, err := camp.ReadResultsForCatalog(ctx, c)
	if err != nil {
		m.message = err.Error()
	}
	for id, pair := range results {
		m.mark(id, pair[0], pair[1])
	}
	return m
}
func (m *ui) mark(id string, normal, race camp.Result) {
	m.progress[id] = [2]string{normal.State, race.State}
}
func (m *ui) Init() tea.Cmd {
	if m.lesson != nil {
		return tea.Batch(tea.EnableMouseCellMotion, m.pollMentor())
	}
	return m.pollMentor()
}

func (m *ui) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = max(12, v.Width), max(8, v.Height)
	case tea.MouseMsg:
		return m, m.mouse(v)
	case tea.KeyMsg:
		return m, m.key(v)
	case runDone:
		m.finishRun(v)
	case testTick:
		return m, m.advanceTest(v)
	case replyDone:
		m.receiveReply(v)
	case actionDone:
		m.busy, m.cancel = "", nil
		m.message = v.status
		if v.err != nil {
			m.message = v.err.Error()
		}
	case mentorInbox:
		m.receiveMentorInbox(v)
		return m, m.pollMentor()
	case editDone:
		return m, m.afterEditor(v)
	}
	return m, nil
}
func (m *ui) open(l camp.Lesson) {
	for i, row := range m.rows {
		if row.ID == l.ID {
			m.index = i
			break
		}
	}
	m.lesson = &l
	m.lastLessonID = l.ID
	m.mentor = nil
	m.versions, m.reader = nil, nil
	m.tab = 0
	m.scroll = 0
	m.message = ""
	m.refresh()
	m.publishQuestion(defaultQuestion())
}
func (m *ui) refresh() {
	m.results = [2]camp.Result{camp.ReadResult(m.catalog.Root, *m.lesson, false)}
	if m.lesson.SupportsRace() {
		m.results[1] = camp.ReadResult(m.catalog.Root, *m.lesson, true)
	}
	m.mark(m.lesson.ID, m.results[0], m.results[1])
	last := m.results[0]
	if m.results[1].At.After(last.At) {
		last = m.results[1]
	}
	m.selectResult(last)
}
func (m *ui) selectResult(r camp.Result) {
	m.last = r
	m.failure = ide.Location{}
	if r.State == "red" || r.State == "changed" {
		m.failure = firstLessonLocation(*m.lesson, r.Output)
		if m.failure.Path == filepath.Join(m.lesson.Dir, m.lesson.AnswerFile()) {
			m.failure.Path = camp.AnswerPath(m.catalog.Root, *m.lesson)
		}
	}
}
func (m *ui) filter() {
	m.rows = nil
	for _, l := range m.catalog.Filter(m.query) {
		if m.level == 0 || l.Level() == m.level {
			m.rows = append(m.rows, l)
		}
	}
	m.index = 0
}

// Reload through the original exercise registry so custom packs stay available.
func (m *ui) switchLanguage() {
	previous := i18n.Current()
	next := "zh-CN"
	if previous == "zh-CN" {
		next = "en"
	}
	if err := i18n.Set(m.catalog.Root, next); err != nil {
		m.message = err.Error()
		return
	}
	catalog, err := m.catalog.Reload(next)
	if err != nil {
		m.message = errors.Join(err, i18n.Set(m.catalog.Root, previous)).Error()
		return
	}

	var selectedID string
	if len(m.rows) > 0 {
		selectedID = m.rows[m.index].ID
	}
	m.catalog = catalog
	m.ide = ide.Configured(catalog.Root)
	m.filter()
	for i, l := range m.rows {
		if l.ID == selectedID {
			m.index = i
			break
		}
	}
	m.message = i18n.Text("config.language.switched")
}
