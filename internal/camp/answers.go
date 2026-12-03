package camp

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"concurrency.camp/internal/checkout"
	"concurrency.camp/internal/history"
	"concurrency.camp/internal/i18n"
	"github.com/gofrs/flock"
)

func AnswerPath(root string, l Lesson) string {
	return filepath.Join(root, ".camp", "answers", strings.ToLower(l.ID), l.AnswerFile())
}

// OpenAnswerFile opens a regular answer inside the checkout, including when an
// editor replaces a file or a directory component while the answer is read.
func OpenAnswerFile(root, path string) (*os.File, error) {
	name, err := filepath.Rel(root, path)
	if err != nil {
		return nil, err
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return nil, err
	}
	defer dir.Close()
	file, err := checkout.OpenRegular(dir, name)
	if errors.Is(err, checkout.ErrNotRegular) {
		return nil, fmt.Errorf(i18n.Text("answer.file.invalid"), path)
	}
	return file, err
}

func readAnswerFile(root, path string) ([]byte, error) {
	file, err := OpenAnswerFile(root, path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}

// Editors write the working file. Camp serializes its own imports, checkpoints
// and restores, including those made by a second TUI or CLI process.
func lockAnswer(ctx context.Context, path string) (*flock.Flock, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, err
	}
	lock := flock.New(path + ".lock")
	ok, err := lock.TryLockContext(ctx, 25*time.Millisecond)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errors.New(i18n.Text("answer.busy"))
	}
	return lock, nil
}

func writeAnswerFile(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".answer-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

func EnsureAnswer(ctx context.Context, root string, l Lesson) (string, error) {
	path := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, path)
	if err != nil {
		return "", err
	}
	defer lock.Unlock()
	return path, materializeAnswer(ctx, root, l, path)
}

// Caller holds the lesson lock. Import the existing implementation on first use
// so learners who edited practice/ before upgrading keep their work.
func materializeAnswer(ctx context.Context, root string, l Lesson, path string) error {
	info, err := os.Lstat(path)
	if err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf(i18n.Text("answer.file.invalid"), path)
		}
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	last, ok, err := history.LatestSource(ctx, root, l.ID)
	if err != nil {
		return err
	}
	if ok {
		return writeAnswerFile(path, last.Source)
	}
	source, err := readAnswerFile(root, filepath.Join(l.Dir, l.AnswerFile()))
	if err != nil {
		return err
	}
	if _, err = history.Append(ctx, root, l.ID, "initial", source, nil); err != nil {
		return err
	}
	return writeAnswerFile(path, source)
}

func SaveAnswer(ctx context.Context, root string, l Lesson) (Revision, error) {
	path := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, path)
	if err != nil {
		return Revision{}, err
	}
	defer lock.Unlock()
	if err = materializeAnswer(ctx, root, l, path); err != nil {
		return Revision{}, err
	}
	source, err := readAnswerFile(root, path)
	if err != nil {
		return Revision{}, err
	}
	return history.Append(ctx, root, l.ID, "save", source, nil)
}
