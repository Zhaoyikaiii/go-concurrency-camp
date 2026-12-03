package camp

import (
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
	loc := fileLocation{path: filepath.Join(dir, "练习 #%.go"), line: 7, column: 2}
	if err := sendZedOpen(".", loc); err == nil {
		t.Fatal("expected an error without a connected helper")
	}
	listener, err := net.Listen("unix", filepath.Join(".camp", "zed-open.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if err := sendZedOpen(".", loc); err != nil {
		t.Fatal(err)
	}
	conn, err := listener.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	data, err := io.ReadAll(conn)
	if err != nil {
		t.Fatal(err)
	}
	base := url.URL{Path: filepath.ToSlash(dir)}
	want := "CAMP_OPEN /" + strings.TrimPrefix(base.EscapedPath(), "/") + "/%E7%BB%83%E4%B9%A0%20%23%25.go:7:2\n"
	if string(data) != want {
		t.Errorf("got %q, want %q", data, want)
	}
}
