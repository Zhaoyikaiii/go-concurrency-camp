package ide

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestVSCodeOnlyOpensSupportedDraft(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(t.TempDir(), "launcher.log")
	t.Setenv("CAMP_TEST_ZED_ARGS", log)
	d := Draft{Question: "试试 & + # %\n下一行"}
	for _, name := range []string{"code", "code-insiders"} {
		agent := vscodeAgent{localEditor{name: name, launcher: launcher{candidates: func(string) []string { return []string{bin} }}}}
		t.Setenv("CAMP_TEST_CODE_VERSION", "1.139.9")
		if err := agent.OpenDraft(t.Context(), d); err == nil || !strings.Contains(err.Error(), "1.140") {
			t.Fatalf("expected guidance for old VS Code, got %v", err)
		}
		if _, err := os.Stat(log); !os.IsNotExist(err) {
			t.Fatal("a URL was opened on an unsupported version")
		}
		t.Setenv("CAMP_TEST_CODE_VERSION", "1.140.0-insider\ncommit\nx64")
		if err := agent.OpenDraft(t.Context(), d); err != nil {
			t.Fatal(err)
		}
		b, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		flag, value, found := strings.Cut(strings.TrimSpace(string(b)), "\t")
		u, err := url.Parse(value)
		if !found || flag != "--open-url" || err != nil || u.Scheme != "vs"+name || u.Host != "agents" || u.Path != "/new" || u.Query().Get("prompt") != d.Prompt() || u.Query().Has("workspace") {
			t.Fatalf("unexpected draft routing: %q", b)
		}
		if err := os.Remove(log); err != nil {
			t.Fatal(err)
		}
	}
}

func TestWindowsVSCodeWrapper(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows launcher")
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	wrapper := filepath.Join(root, "bin", "code.cmd")
	body := `"%~dp0..\Code.exe" "%~dp0..\ed01234567\resources\app\out\cli.js" %*`
	if err := os.WriteFile(wrapper, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}
	cli, err := vscodeCommand(wrapper)
	if err != nil || cli.bin != filepath.Join(root, "Code.exe") || cli.script != filepath.Join(root, "ed01234567", "resources", "app", "out", "cli.js") {
		t.Fatalf("selected CLI %#v, err = %v", cli, err)
	}
}
