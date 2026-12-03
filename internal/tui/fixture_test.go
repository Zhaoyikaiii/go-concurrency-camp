package tui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"concurrency.camp/internal/camp"
)

func fixture(t *testing.T) (camp.Catalog, camp.Lesson) {
	t.Helper()
	root := t.TempDir()
	practice := filepath.Join(root, "practice")
	shipped := filepath.Join("..", "..", "practice")
	module, err := os.ReadFile(filepath.Join(shipped, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(practice, "go.mod"), string(module))
	if err := os.CopyFS(filepath.Join(practice, "internal"), os.DirFS(filepath.Join(shipped, "internal"))); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "exercises"), 0755); err != nil {
		t.Fatal(err)
	}
	l := copyLesson(t, root, "l1-01")
	return camp.Catalog{Root: root, Lessons: []camp.Lesson{l}}, l
}

func copyLesson(t *testing.T, root, id string) camp.Lesson {
	t.Helper()
	dir := filepath.Join(root, "practice", id)
	for _, name := range []string{"README.md", "README.zh-CN.md", "exercise_test.go"} {
		data, err := os.ReadFile(filepath.Join("..", "..", "practice", id, name))
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, filepath.Join(dir, name), string(data))
	}
	writeFile(t, filepath.Join(dir, "exercise.go"), "package exercise\n// answer for "+id+"\n")
	c, err := camp.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	l, err := c.Find(id)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func writeFile(t *testing.T, path, value string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0644); err != nil {
		t.Fatal(err)
	}
}

func writeLegacyResult(t *testing.T, root string, l camp.Lesson, r camp.Result) {
	t.Helper()
	name := l.ID
	if r.Race {
		name += ".race"
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, ".camp", name+".json"), string(data))
}
