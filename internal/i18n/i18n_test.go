package i18n

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestRepositoryLanguage(t *testing.T) {
	root, other := t.TempDir(), t.TempDir()
	defer Load(other)
	if err := Load(root); err != nil || Current() != "en" {
		t.Fatalf("first run: %s, %v", Current(), err)
	}
	if err := Set(root, "zh"); err != nil {
		t.Fatal(err)
	}
	if err := Load(other); err != nil || Current() != "en" {
		t.Fatalf("other repository: %s, %v", Current(), err)
	}
	if err := Load(root); err != nil || Current() != "zh-CN" {
		t.Fatalf("saved language: %s, %v", Current(), err)
	}
	if err := Set(root, "unknown"); err == nil {
		t.Fatal("accepted unknown language")
	}
	if err := Load(root); err != nil || Text("history.kind.restore") != "恢复" {
		t.Fatalf("lost saved choice: %v", err)
	}
	brief := filepath.Join(root, "README.md")
	if Doc(brief) != brief {
		t.Fatal("missing translation must fall back to the original brief")
	}
	translation := filepath.Join(root, "README.zh-CN.md")
	if err := os.WriteFile(translation, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if got := Doc(brief); got != translation {
		t.Fatalf("wrong translated brief: %s", got)
	}
	if err := Set(root, "en"); err != nil || Doc(brief) != brief {
		t.Fatalf("switch back to English: %v", err)
	}
}

func TestPreferenceReadsOnlyShortRegularFiles(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".camp")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "language")
	for _, input := range []string{"fixture-value", "en" + strings.Repeat(" ", 64)} {
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Preference(root); err == nil || err.Error() != Text("config.language.invalid") {
			t.Fatalf("expected the fixed configuration error, got %v", err)
		}
	}
	if err := os.Rename(path, filepath.Join(dir, "other")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", path); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := Preference(root); err == nil || err.Error() != Text("config.language.invalid") {
		t.Fatalf("expected an invalid language file, got %v", err)
	}
}

func TestMessageCatalog(t *testing.T) {
	keyPattern := regexp.MustCompile(`^[a-z][a-zA-Z0-9]*(\.[a-z][a-zA-Z0-9]*)+$`)
	verb := regexp.MustCompile(`%[-+# 0-9.]*[a-zA-Z%]`)
	for key, msg := range messages {
		if !keyPattern.MatchString(key) || msg.en == "" || msg.zh == "" {
			t.Errorf("incomplete translation at %q", key)
		}
		if !slices.Equal(verb.FindAllString(msg.en, -1), verb.FindAllString(msg.zh, -1)) {
			t.Errorf("format verbs differ for %q", key)
		}
	}
}
