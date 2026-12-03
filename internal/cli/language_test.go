package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func setupLanguageCLI(t *testing.T) (string, camp.Registry) {
	t.Helper()
	root := t.TempDir()
	defaults := t.TempDir()
	t.Cleanup(func() { i18n.Load(defaults) })
	dir := filepath.Join(root, "practice", "l1-01")
	for _, folder := range []string{dir, filepath.Join(root, "exercises")} {
		if err := os.MkdirAll(folder, 0755); err != nil {
			t.Fatal(err)
		}
	}
	for path, data := range map[string]string{
		filepath.Join(root, "practice", "go.mod"): "module example.org/practice\n",
		filepath.Join(dir, "README.md"):           "# L1-01 Channels\nRead a value.\n## Local task\nReceive.\n## Hints\n1. One\n2. Two\n3. Three\n",
		filepath.Join(dir, "README.zh-CN.md"):     "# L1-01　通道\n读取数据。\n## 本地任务\n接收。\n## 分步提示\n1. 一\n2. 二\n3. 三\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(dir)
	registry, err := camp.NewRegistry(camp.GoExercises())
	if err != nil {
		t.Fatal(err)
	}
	return root, registry
}

func TestConfiguredLanguageAcrossCommands(t *testing.T) {
	_, registry := setupLanguageCLI(t)
	for _, tc := range []struct {
		args, want string
		code       int
	}{
		{"config language", "en", 0}, {"--help", "Go Concurrency Camp", 0},
		{"list Channels", "L1-01  Channels", 0}, {"config language zh", "zh-CN", 0},
		{"config language", "zh-CN", 0}, {"help", "Go 并发训练营", 0},
		{"list 通道", "L1-01  通道", 0}, {"show L9-99", "未知题号", 2},
		{"config language en", "en", 0}, {"list", "L1-01  Channels", 0},
	} {
		var output bytes.Buffer
		code := Main(t.Context(), registry, strings.Fields(tc.args), strings.NewReader(""), &output, &output)
		if code != tc.code || !strings.Contains(output.String(), tc.want) {
			t.Fatalf("%s: got %d %q, want %d %q", tc.args, code, output.String(), tc.code, tc.want)
		}
	}
}

func TestHelpWithSavedLanguage(t *testing.T) {
	root, registry := setupLanguageCLI(t)
	if err := i18n.Set(root, "zh-CN"); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".camp", "language")
	for _, tc := range []struct{ saved, title string }{
		{"en\n", "Go Concurrency Camp"},
		{"zh-CN\n", "Go 并发训练营"},
		{"unrecognized-test-value\n", "Go Concurrency Camp"},
	} {
		if err := os.WriteFile(path, []byte(tc.saved), 0600); err != nil {
			t.Fatal(err)
		}
		for _, arg := range []string{"help", "--help", "-h"} {
			var stdout, stderr bytes.Buffer
			code := Main(t.Context(), registry, []string{arg}, nil, &stdout, &stderr)
			if code != 0 || stderr.Len() != 0 || !strings.HasPrefix(stdout.String(), tc.title) ||
				!strings.Contains(stdout.String(), "config language [en|zh-CN]") {
				t.Fatalf("%s with %q: exit %d, stdout %q, stderr %q", arg, tc.saved, code, &stdout, &stderr)
			}
		}
		data, err := os.ReadFile(path)
		if err != nil || string(data) != tc.saved {
			t.Fatalf("help changed %q: got %q, %v", tc.saved, data, err)
		}
	}

	var stdout, stderr bytes.Buffer
	if code := Main(t.Context(), registry, []string{"list"}, nil, &stdout, &stderr); code == 0 || stderr.String() != i18n.Text("config.language.invalid")+"\n" {
		t.Fatalf("list with invalid preference: exit %d, stderr %q", code, &stderr)
	}
	if code := Main(t.Context(), registry, []string{"config", "language", "en"}, nil, &stdout, &stderr); code != 0 {
		t.Fatalf("repair failed: exit %d, stderr %q", code, &stderr)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "en\n" {
		t.Fatalf("repaired preference: got %q, %v", data, err)
	}
}
