package clipboard

import (
	"bytes"
	"encoding/base64"
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

func TestPowerShellReceivesMultilineUTF8(t *testing.T) {
	bin, err := exec.LookPath("powershell.exe")
	if err != nil {
		t.Skip("Windows PowerShell is unavailable")
	}
	// Substitute only the clipboard sink to avoid touching the real clipboard.
	const capture = "function Set-Clipboard([string]$Value) { [Console]::Write([Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($Value))) }; "
	args := commands("windows")[0]
	args[len(args)-1] = capture + windowsCopy
	cmd := exec.CommandContext(t.Context(), bin, args[1:]...)
	want := "导师：'先想想' $x & 100% 👋\n第二行\r\n最后一行"
	cmd.Stdin = strings.NewReader(want)
	got, err := cmd.CombinedOutput()
	if err != nil || string(got) != base64.StdEncoding.EncodeToString([]byte(want)) {
		t.Fatalf("PowerShell input changed: %q (%v)", got, err)
	}
}

func TestLinuxClipboardClients(t *testing.T) {
	for _, key := range []string{"DISPLAY", "WAYLAND_DISPLAY", "WSL_DISTRO_NAME", "WSL_INTEROP"} {
		t.Setenv(key, "")
	}
	if cmds := commands("linux"); len(cmds) != 0 {
		t.Fatalf("headless session has candidates: %v", cmds)
	}
	t.Setenv("DISPLAY", ":0")
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	t.Setenv("WSL_INTEROP", "/run/WSL/interop")
	var names []string
	for _, c := range commands("linux") {
		names = append(names, c[0])
	}
	if want := []string{"powershell.exe", "wl-copy", "xclip", "xsel"}; !reflect.DeepEqual(names, want) {
		t.Fatal(names)
	}
}

func TestSSHClipboardUsesClientTerminal(t *testing.T) {
	t.Setenv("SSH_TTY", "/dev/pts/1")
	t.Setenv("TMUX", "")
	t.Setenv("STY", "")
	if err := Write(t.Context(), "text"); err == nil {
		t.Fatal("wrote to SSH host clipboard")
	}
	const prompt = "导师\n\x1b]终端"
	encoded := base64.StdEncoding.EncodeToString([]byte(prompt))
	for _, tc := range []struct{ tmux, want string }{
		{"", "\x1b]52;c;" + encoded + "\x07"},
		{"/tmp/tmux", "\x1bPtmux;\x1b\x1b]52;c;" + encoded + "\x07\x1b\\"},
	} {
		t.Setenv("TMUX", tc.tmux)
		var out bytes.Buffer
		if err := WriteTerminal(&out, prompt); err != nil || out.String() != tc.want {
			t.Fatalf("terminal copy %q, %v", out.String(), err)
		}
	}
}
