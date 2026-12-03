package ide

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUseZedSSH(t *testing.T) {
	for _, name := range []string{"VISUAL", "EDITOR", "ZED_TERM", "SSH_CLIENT", "SSH_TTY"} {
		t.Setenv(name, "")
	}
	for _, tc := range []struct {
		editor, terminal, ssh string
		want                  bool
	}{
		{"zed-ssh", "", "", true},
		{"zed", "", "", false},
		{"zed", "", "connected", true},
		{"", "zed", "connected", true},
		{"code", "zed", "connected", false},
	} {
		t.Setenv("CAMP_EDITOR", tc.editor)
		t.Setenv("TERM_PROGRAM", tc.terminal)
		t.Setenv("SSH_CONNECTION", tc.ssh)
		if got := useZedSSH(); got != tc.want {
			t.Errorf("editor %q, terminal %q, SSH %q: got %t, want %t", tc.editor, tc.terminal, tc.ssh, got, tc.want)
		}
	}
}

func TestSendZedOpen(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	if err := os.Mkdir(".camp", 0700); err != nil {
		t.Fatal(err)
	}
	z := remoteZed{"."}
	ctx := context.Background()
	loc := Location{Path: filepath.Join(dir, "练习 #%.go"), Line: 7, Column: 2}
	cmd, err := z.OpenFile(ctx, loc)
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Run(); err == nil {
		t.Fatal("expected an error without a connected helper")
	}
	listener, err := net.Listen("unix", filepath.Join(".camp", "zed-open.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	base := url.URL{Path: filepath.ToSlash(dir)}
	want := "CAMP_OPEN /" + strings.TrimPrefix(base.EscapedPath(), "/") + "/%E7%BB%83%E4%B9%A0%20%23%25.go:7:2\n"
	if got := readRelayLine(t, listener); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	for _, name := range []string{"README.md", "exercise.go", "exercise_test.go", "other.txt"} {
		if err := os.WriteFile(name, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	d := Draft{LessonID: "L1-01", Question: "请提示我 & test?\n", Materials: [3]string{"README.md", "exercise.go", "exercise_test.go"}}
	if err := z.OpenDraft(ctx, dir, d); err != nil {
		t.Fatal(err)
	}
	packet, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(readRelayLine(t, listener), "CAMP_STUDY ")))
	var got studyPacket
	if err != nil || json.Unmarshal(packet, &got) != nil || got.Folder != filepath.Base(dir) || got.URI != draftURL(got.Folder, d) || len(got.Files) != 3 || string(got.Files["README.md"]) != "README.md" {
		t.Fatalf("unexpected study packet: %v", got)
	}
}

func readRelayLine(t *testing.T, listener net.Listener) string {
	t.Helper()
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
