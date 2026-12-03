package camp

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCatalogMatchesAllIndexedExercises(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, err := FindRoot(cwd)
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	files, err := filepath.Glob(filepath.Join(root, "exercises", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	heading := regexp.MustCompile("(?m)^### (L[1-9][0-9]*-[0-9]{2,})　([^\r\n]+)")
	expected := map[string]string{}
	for _, file := range files {
		b, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range heading.FindAllStringSubmatch(string(b), -1) {
			if _, exists := expected[m[1]]; exists {
				t.Errorf("duplicate %s", m[1])
			}
			expected[m[1]] = m[2]
			link := "../practice/" + strings.ToLower(m[1]) + "/README.md"
			if !strings.Contains(string(b), "("+link+")") {
				t.Errorf("%s has no local practice link", m[1])
			}
		}
	}
	if len(expected) == 0 || len(catalog.Lessons) != len(expected) {
		t.Fatalf("catalog %d, indexed %d", len(catalog.Lessons), len(expected))
	}
	for _, l := range catalog.Lessons {
		if expected[l.ID] != l.Title || l.Goal == "" || l.Contract == "" || len(l.Hints) != 3 {
			t.Errorf("incomplete or unmatched lesson %s", l.ID)
		}
		delete(expected, l.ID)
		for _, f := range []string{"exercise.go", "exercise_test.go"} {
			if _, err := os.Stat(filepath.Join(l.Dir, f)); err != nil {
				t.Error(err)
			}
		}
	}
	if len(expected) > 0 {
		t.Fatalf("missing %v", expected)
	}
}

func fixture(t *testing.T) (Catalog, Lesson) {
	t.Helper()
	t.Setenv("GOWORK", "off")
	t.Setenv("GOTOOLCHAIN", "local")
	root := t.TempDir()
	l := Lesson{ID: "L1-01", Tier: 1, Title: "测试练习", Goal: "实现加一", Contract: "返回下一个整数", Hints: []string{"先读断言", "传入一个数", "对照返回值"}, Dir: filepath.Join(root, "practice", "l1-01")}
	if err := os.MkdirAll(l.Dir, 0755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "practice", "go.mod"), "module example.test/exercises\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(l.Dir, "README.md"), "# "+l.ID+"　"+l.Title+"\n")
	writeFile(t, filepath.Join(l.Dir, "exercise.go"), "package exercise\nfunc Next(i int)int{return i}\n")
	writeFile(t, filepath.Join(l.Dir, "exercise_test.go"), "package exercise\nimport \"testing\"\nfunc TestNext(t *testing.T){if v:=Next(1);v!=2{t.Fatalf(\"got %d, want 2\",v)}}\n")
	l = trustFixtureTests(t, l)
	return Catalog{Root: root, Lessons: []Lesson{l}}, l
}

func trustFixtureTests(t *testing.T, l Lesson) Lesson {
	t.Helper()
	files := gradingManifest{}
	dir := filepath.Dir(l.Dir)
	folder := filepath.Base(l.Dir)
	for _, name := range []string{"go.mod", filepath.Join(folder, "README.md"), filepath.Join(folder, "exercise_test.go")} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		files[filepath.ToSlash(name)] = gradingHash(data)
	}
	l.provider = goProvider{manifest: files}
	return l
}
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineHintUsesEvidence(t *testing.T) {
	_, l := fixture(t)
	for _, tc := range []struct{ log, want string }{{"panic: TODO: Next", "待实现"}, {"WARNING: DATA RACE", "调用栈"}, {"panic: test timed out", "仍在等待"}, {"[build failed]", "编译错误"}, {"got 1, want 2", "期望与实际"}} {
		h := Hint(l, 2, Result{State: "red", Output: tc.log})
		if !strings.Contains(h, tc.want) || !strings.Contains(h, l.Hints[1]) {
			t.Errorf("hint for %q: %s", tc.log, h)
		}
	}
}
