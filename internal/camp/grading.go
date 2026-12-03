package camp

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"concurrency.camp/internal/i18n"
)

// The published test suite is pinned in the runner, independent of a user's
// working tree. Hashes are SHA-256 of the shipped files with LF line endings.
//
//go:embed grading.sha256
var gradingChecksums string

type gradingManifest map[string]string

var shippedGrading = parseHashes(gradingChecksums)

func parseHashes(checksums string) gradingManifest {
	files := gradingManifest{}
	for line := range strings.Lines(checksums) {
		hash, name, ok := strings.Cut(strings.TrimSpace(line), "  ")
		if !ok || len(hash) != 64 {
			panic("invalid embedded grading manifest")
		}
		files[name] = hash
	}
	return files
}

func (p goProvider) gradingFiles() gradingManifest {
	if p.manifest != nil {
		return p.manifest
	}
	return shippedGrading
}

func gradingHash(data []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))))
}

func (files gradingManifest) verified(practice, name string) ([]byte, error) {
	expected, ok := files[name]
	if !ok {
		return nil, fmt.Errorf(i18n.Text("grading.file.unregistered"), name)
	}
	data, err := os.ReadFile(filepath.Join(practice, filepath.FromSlash(name)))
	if err != nil {
		return nil, fmt.Errorf(i18n.Text("grading.file.read"), name, err)
	}
	if gradingHash(data) != expected {
		return nil, fmt.Errorf(i18n.Text("grading.file.modified"), name)
	}
	return data, nil
}

// Only the bytes verified here are later written to the private Go module.
func (p goProvider) gradingInputs(root string, l Lesson) (map[string][]byte, error) {
	practice, lesson := filepath.Dir(l.Dir), filepath.Base(l.Dir)
	manifest := p.gradingFiles()
	for _, name := range []string{"go.mod", path.Join(lesson, l.BriefFile()), path.Join(lesson, l.TestFile())} {
		if _, ok := manifest[name]; !ok {
			return nil, fmt.Errorf(i18n.Text("grading.file.missing"), l.ID, name)
		}
	}
	files := make(map[string][]byte)
	for name := range manifest {
		if name != "go.mod" && !strings.HasPrefix(name, "internal/") && path.Dir(name) != lesson {
			continue
		}
		data, err := manifest.verified(practice, name)
		if err != nil {
			return nil, err
		}
		files[name] = data
	}
	draft := filepath.Dir(AnswerPath(root, l))
	for _, dir := range []string{l.Dir, draft, filepath.Join(practice, "internal", "check")} {
		if err := checkGradingDirectory(practice, dir, dir == l.Dir || dir == draft, files); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// Report unexpected Go files even though none would be copied.
func checkGradingDirectory(practice, dir string, allowAnswer bool, files map[string][]byte) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil // verified() already reported any missing required file.
	}
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(name), ".go") || allowAnswer && name == "exercise.go" {
			continue
		}
		p := filepath.Join(dir, name)
		rel, err := filepath.Rel(practice, p)
		if err != nil || files[filepath.ToSlash(rel)] == nil {
			return fmt.Errorf(i18n.Text("grading.file.unexpected"), p)
		}
	}
	return nil
}

func gradingDigest(files map[string][]byte, answer []byte) string {
	hashes := make(gradingManifest, len(files))
	for name, data := range files {
		hashes[name] = gradingHash(data)
	}
	return hashes.digest(answer)
}

func (hashes gradingManifest) digest(answer []byte) string {
	names := make([]string, 0, len(hashes))
	for name := range hashes {
		names = append(names, name)
	}
	slices.Sort(names)
	h := sha256.New()
	for _, name := range names {
		fmt.Fprintf(h, "%s %s\n", name, hashes[name])
	}
	h.Write(answer)
	return fmt.Sprintf("%s:%x", goFormatID, h.Sum(nil))
}

func writeGradingModule(dir, lesson string, files map[string][]byte, answer []byte) error {
	for name, data := range files {
		target := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0600); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(dir, lesson, "exercise.go"), answer, 0600)
}
