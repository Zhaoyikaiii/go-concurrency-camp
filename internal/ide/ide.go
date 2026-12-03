// Package ide connects the trainer to file editors and optional agent panels.
package ide

import (
	"context"
	"io"
	"strconv"
)

type Location struct {
	Path         string
	Line, Column int
}

func (loc Location) Suffix() string {
	if loc.Line <= 0 {
		return ""
	}
	s := ":" + strconv.Itoa(loc.Line)
	if loc.Column > 0 {
		s += ":" + strconv.Itoa(loc.Column)
	}
	return s
}

type Draft struct {
	LessonID, Title, Question string
	Materials                 [3]Material // brief, working answer, acceptance criteria
}

type Material struct {
	Name, Text string
}

type FileOpener interface {
	OpenFile(context.Context, Location) (Command, error)
}

// OpenDraft hands a draft to the editor. Success reports dispatch, not a thread ID.
type DraftOpener interface {
	Name() string
	OpenDraft(context.Context, Draft) error
}

type Services struct {
	Editor       FileOpener
	MentorEditor FileOpener  // Opens the exercise in the mentor's IDE.
	Agent        DraftOpener // Optional ability to open a native chat draft.
	EditorName   string      // Mentor destination; empty for a system fallback.
	Source       string      // Setting name or localized integrated terminal label.
	Choices      []Option    // Available destinations when the learner needs to choose.
}

// Command lets the terminal UI lend its input and output to an editor.
type Command interface {
	Run() error
	SetStdin(io.Reader)
	SetStdout(io.Writer)
	SetStderr(io.Writer)
}
