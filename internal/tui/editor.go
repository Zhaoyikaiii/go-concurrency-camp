package tui

import (
	"path/filepath"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
	tea "github.com/charmbracelet/bubbletea"
)

type editorPicker struct {
	options []ide.Option
	index   int
	open    func() tea.Cmd
}

func (m *ui) editorFile() string {
	l := m.lesson
	if l == nil {
		if len(m.catalog.Lessons) == 0 {
			return ""
		}
		l = &m.catalog.Lessons[0]
	}
	return filepath.Join(l.Dir, l.AnswerFile())
}

func (m *ui) refreshEditor() bool {
	target, err := m.loadEditor(m.ctx, m.catalog.Root, m.editorFile())
	if err != nil {
		m.ide = ide.Services{}
		m.message = err.Error()
		return false
	}
	m.ide = target
	return true
}

func (m *ui) withEditor(open func() tea.Cmd) tea.Cmd {
	if !m.refreshEditor() {
		return nil
	}
	if len(m.ide.Choices) > 0 {
		m.picker = &editorPicker{options: m.ide.Choices, open: open}
		m.message = ""
		return nil
	}
	return open()
}

func (m *ui) chooseEditor() {
	options := ide.Discover(m.ctx, m.catalog.Root, m.editorFile()).Options
	if len(options) == 0 {
		m.message = i18n.Text("config.editor.none")
		return
	}
	m.picker = &editorPicker{options: options}
	m.message = ""
}

func (m *ui) editorKey(key string) tea.Cmd {
	p := m.picker
	switch key {
	case "esc", "b":
		m.picker, m.message = nil, ""
	case "up", "k", "down", "j", "home", "end", "pgup", "pgdown":
		p.index = moveInPanel(key, p.index, len(p.options)-1, m.visible())
	case "enter":
		d := ide.Discover(m.ctx, m.catalog.Root, m.editorFile())
		target, err := d.Save(m.ctx, m.catalog.Root, p.options[p.index].ID)
		if err != nil {
			m.message = err.Error()
			if len(d.Options) == 0 {
				m.picker = nil
			} else {
				p.options, p.index = d.Options, 0
			}
			return nil
		}
		m.ide, m.picker = target, nil
		m.message = i18n.Text("config.editor.saved") + camp.Plain(target.EditorName)
		if p.open != nil {
			return p.open()
		}
	}
	return nil
}

func (m *ui) editorView() ([]string, string) {
	p := m.picker
	lines := []string{m.paint(heading, i18n.Text("config.editor.choose")), m.rule()}
	start := max(0, p.index-m.visible()+1)
	for i := start; i < min(len(p.options), start+m.visible()); i++ {
		name := camp.Plain(p.options[i].Name)
		if i == p.index {
			name = m.paint(selected, "> "+name)
		} else {
			name = "  " + name
		}
		lines = append(lines, name)
	}
	return lines, i18n.Text("config.editor.keys")
}
