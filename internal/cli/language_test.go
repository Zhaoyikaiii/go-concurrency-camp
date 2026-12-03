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

func TestConfiguredLanguageAcrossCommands(t *testing.T) {
	root := t.TempDir()
	defer i18n.Load(t.TempDir())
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
