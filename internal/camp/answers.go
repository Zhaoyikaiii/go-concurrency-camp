package camp

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"concurrency.camp/internal/history"
	"github.com/gofrs/flock"
)

func AnswerPath(root string, l Lesson) string {
	return filepath.Join(root, ".camp", "answers", strings.ToLower(l.ID), l.AnswerFile())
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
		return nil, fmt.Errorf("答案文件正在使用")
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
			return fmt.Errorf("答题工作文件必须是普通文件：%s", path)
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
	source, err := os.ReadFile(filepath.Join(l.Dir, l.AnswerFile()))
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
	source, err := os.ReadFile(path)
	if err != nil {
		return Revision{}, err
	}
	return history.Append(ctx, root, l.ID, "save", source, nil)
}

func RestoreAnswer(ctx context.Context, root string, l Lesson, id int) (Revision, error) {
	target, err := GetRevision(ctx, root, l.ID, id)
	if err != nil {
		return Revision{}, err
	}
	if target.Source == nil {
		return Revision{}, fmt.Errorf("记录 #%d 没有可恢复的答案源码", id)
	}
	path := AnswerPath(root, l)
	lock, err := lockAnswer(ctx, path)
	if err != nil {
		return Revision{}, err
	}
	defer lock.Unlock()
	if err = materializeAnswer(ctx, root, l, path); err != nil {
		return Revision{}, err
	}
	return restoreRevision(ctx, root, l, path, target.Source)
}

// Keep the working copy recoverable even if saving the restore event fails.
// The caller holds the lesson lock for both the file and database changes.
func restoreRevision(ctx context.Context, root string, l Lesson, path string, source []byte) (Revision, error) {
	current, err := os.ReadFile(path)
	if err != nil {
		return Revision{}, err
	}
	if bytes.Equal(current, source) {
		return history.Append(ctx, root, l.ID, "restore", source, nil)
	}
	if _, err = history.Append(ctx, root, l.ID, "before-restore", current, nil); err != nil {
		return Revision{}, err
	}
	if err = writeAnswerFile(path, source); err != nil {
		return Revision{}, err
	}
	restored, err := history.Append(ctx, root, l.ID, "restore", source, nil)
	if err != nil {
		return Revision{}, errors.Join(err, writeAnswerFile(path, current))
	}
	return restored, err
}
