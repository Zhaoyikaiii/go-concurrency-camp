package camp

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/i18n"
)

// ExerciseFormat names the files the editor, tutor and history UI work with.
// ID includes the submission contract version, for example "go/v1".
type ExerciseFormat struct {
	ID, Brief, Answer, Test string
	Race                    bool
}

func (f ExerciseFormat) validateFiles() error {
	seen := map[string]bool{}
	for _, name := range []string{f.Brief, f.Answer, f.Test} {
		if !filepath.IsLocal(name) || strings.ContainsAny(name, "/\\") || name == "." {
			return fmt.Errorf(i18n.Text("catalog.format.filename"), f.ID, name)
		}
		key := strings.ToLower(name)
		if seen[key] {
			return fmt.Errorf(i18n.Text("catalog.format.duplicateFiles"), f.ID)
		}
		seen[key] = true
	}
	return nil
}

// Assessment binds validation and execution to the same immutable inputs.
// Digest changes when either the submitted answer or its grading rules change.
type Assessment interface {
	Digest() string
	Run(context.Context, bool) (Result, error)
}

// ExerciseProvider implements one versioned exercise format. Discover and
// Prepare can consume a provider's own metadata and execution environment.
type ExerciseProvider interface {
	Format() ExerciseFormat
	MatchesRoot(dir string) bool
	Discover(root, language string) ([]Lesson, error)
	VerifyReference(l Lesson, name string) ([]byte, error)
	Prepare(root string, l Lesson, source []byte) (Assessment, error)
}

func (l Lesson) backend() ExerciseProvider {
	if l.provider == nil {
		return GoExercises()
	}
	return l.provider
}

func (l Lesson) AnswerFile() string { return l.backend().Format().Answer }
func (l Lesson) TestFile() string   { return l.backend().Format().Test }
func (l Lesson) BriefFile() string {
	if l.brief != "" {
		return l.brief
	}
	if _, ok := l.backend().(goProvider); ok {
		return filepath.Base(i18n.Doc(filepath.Join(l.Dir, "README.md")))
	}
	return l.backend().Format().Brief
}
func (l Lesson) Level() int         { return l.Tier }
func (l Lesson) SupportsRace() bool { return l.backend().Format().Race }
func (l Lesson) VerifyReference(name string) ([]byte, error) {
	return l.backend().VerifyReference(l, name)
}
