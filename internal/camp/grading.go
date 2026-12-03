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
)

// The published test suite is pinned in the runner, independent of a user's
// working tree. Hashes are SHA-256 of the shipped files with LF line endings.
//
//go:embed grading.sha256
var gradingChecksums string

type gradingManifest map[string]string

var shippedGrading = func() gradingManifest {
	files := gradingManifest{}
	for line := range strings.Lines(gradingChecksums) {
		hash, name, ok := strings.Cut(strings.TrimSpace(line), "  ")
		if !ok || len(hash) != 64 {
			panic("invalid embedded grading manifest")
		}
		files[name] = hash
	}
	return files
}()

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
		return nil, fmt.Errorf("题库没有登记基准文件 %s", name)
	}
	data, err := os.ReadFile(filepath.Join(practice, filepath.FromSlash(name)))
	if err != nil {
		return nil, fmt.Errorf("读取验题基准 %s：%w", name, err)
	}
	if gradingHash(data) != expected {
		return nil, fmt.Errorf("验题基准 %s 已被修改，请恢复题库原件后再验题", name)
	}
	return data, nil
}

// Only the bytes verified here are later written to the private Go module.
func (p goProvider) gradingInputs(root string, l Lesson) (map[string][]byte, error) {
	practice, lesson := filepath.Dir(l.Dir), filepath.Base(l.Dir)
	manifest := p.gradingFiles()
	for _, name := range []string{"go.mod", path.Join(lesson, l.BriefFile()), path.Join(lesson, l.TestFile())} {
		if _, ok := manifest[name]; !ok {
			return nil, fmt.Errorf("题目 %s 缺少已登记的题库文件 %s", l.ID, name)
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
			return fmt.Errorf("发现额外文件 %s，验题只接受 exercise.go 中的答案", p)
		}
	}
	return nil
}

func gradingDigest(files map[string][]byte, answer []byte) string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	h := sha256.New()
	for _, name := range names {
		fmt.Fprintf(h, "%s %s\n", name, gradingHash(files[name]))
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
