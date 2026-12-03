package camp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"concurrency.camp/internal/history"
)

func legacyDigest(l Lesson, source []byte) (string, error) {
	files, err := filepath.Glob(filepath.Join(l.Dir, "*.go"))
	if err != nil {
		return "", err
	}
	h := sha256.New()
	foundAnswer := false
	for _, p := range files {
		name := filepath.Base(p)
		data := source
		if name == "exercise.go" {
			foundAnswer = true
		} else {
			data, err = os.ReadFile(p)
			if err != nil {
				return "", err
			}
		}
		fmt.Fprintf(h, "%s %d\n", name, len(data))
		h.Write(data)
	}
	if !foundAnswer {
		return "", fmt.Errorf("无法核对旧记录，缺少 %s", filepath.Join(l.Dir, "exercise.go"))
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func statePath(root string, l Lesson, race bool) string {
	suffix := ".json"
	if race {
		suffix = ".race.json"
	}
	return filepath.Join(root, ".camp", l.ID+suffix)
}

func legacyResult(root string, l Lesson, race bool) Result {
	if l.backend().Format().ID != goFormatID {
		return Result{State: "new"}
	}
	var r Result
	data, err := os.ReadFile(statePath(root, l, race))
	if err != nil || json.Unmarshal(data, &r) != nil {
		return Result{State: "new"}
	}
	return r
}

func visibleLegacyResult(ctx context.Context, root string, l Lesson, race bool) (Result, error) {
	r := legacyResult(root, l, race)
	if r.At.IsZero() || r.Race != race {
		return Result{State: "new"}, nil
	}
	deleted, err := history.LegacyDeleted(ctx, root, l.ID, race)
	if deleted || err != nil {
		return Result{State: "new"}, err
	}
	return r, nil
}

// Old progress files stored a digest, not an answer. Retain their logs even
// when neither the original lesson nor its draft still matches that digest.
func importLegacyResults(ctx context.Context, root, lessonID string) error {
	if !goLessonID.MatchString(lessonID) {
		return nil // JSON records were produced by the original Go bank only.
	}
	l := Lesson{ID: lessonID, Dir: filepath.Join(root, "practice", strings.ToLower(lessonID))}
	for _, race := range []bool{false, true} {
		r := legacyResult(root, l, race)
		if r.At.IsZero() || r.Race != race {
			continue
		}
		var source []byte
		for _, candidate := range []string{filepath.Join(l.Dir, "exercise.go"), AnswerPath(root, l)} {
			data, err := os.ReadFile(candidate)
			if err == nil {
				if digest, err := legacyDigest(l, data); err == nil && digest == r.Digest {
					source = data
					break
				}
			}
		}
		if err := history.ImportLegacy(ctx, root, l.ID, source, r); err != nil {
			return err
		}
	}
	return nil
}

// The original Go runner hashed the entire lesson directory. Keep compatibility
// with those unversioned SHA-256 records inside the legacy adapter.
func matchesRecordedDigest(l Lesson, source []byte, a Assessment, digest string) bool {
	if l.backend().Format().ID == goFormatID && len(digest) == sha256.Size*2 {
		if _, err := hex.DecodeString(digest); err == nil {
			legacy, err := legacyDigest(l, source)
			return err == nil && legacy == digest
		}
	}
	return a.Digest() == digest
}
