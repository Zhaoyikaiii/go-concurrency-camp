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
	Materials                 [3]string // brief, working answer, acceptance criteria
}

type FileOpener interface {
	OpenFile(context.Context, Location) (Command, error)
}

// DraftOpener receives a study workspace containing copies of the materials.
type DraftOpener interface {
	Name() string
	OpenDraft(context.Context, string, Draft) error
}

type Services struct {
	Editor FileOpener
	Agent  DraftOpener
}

// Command lets the terminal UI lend its input and output to an editor.
type Command interface {
	Run() error
	SetStdin(io.Reader)
	SetStdout(io.Writer)
	SetStderr(io.Writer)
}
