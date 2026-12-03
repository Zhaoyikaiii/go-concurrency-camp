package ide

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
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
		t.Setenv("TERM_PROGRAM", tc.terminal)
		t.Setenv("SSH_CONNECTION", tc.ssh)
		command := tc.editor
		if command == "" {
			command = terminalEditor(findGoLandParent)
		}
		if got := useZedSSH(command); got != tc.want {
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
}

func TestRelayDiscoveryTracksConnection(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("TERM_PROGRAM", "zed")
	t.Setenv("SSH_CONNECTION", "connected")
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
	t.Setenv("PATH", t.TempDir())
	if err := os.Mkdir(".camp", 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("unix", filepath.Join(".camp", "zed-open.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if d := Discover(t.Context(), ".", ""); d.terminal != "zed-ssh" || d.Resolve("").Agent == nil {
		t.Fatalf("connected relay: %+v", d)
	}
	listener.Close()
	d := Discover(t.Context(), ".", "")
	if _, found := d.Find("zed-ssh"); found {
		t.Fatal("disconnected relay still offered")
	}
}

func TestSendZedAgentDraft(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir(".camp", 0700); err != nil {
		t.Fatal(err)
	}
	sock := filepath.Join(".camp", "zed-open.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Net: "unix", Name: sock})
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	d := Draft{LessonID: "L1-01", Question: "请提示我 & test?\n"}
	for _, ack := range []string{forwardedReceipt, ""} {
		if err := listener.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() { done <- (remoteZed{"."}).OpenDraft(t.Context(), d) }()
		conn, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		line, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil || line != "CAMP_AGENT "+draftURL(d)+"\n" {
			conn.Close()
			t.Fatalf("wrong Agent request %q: %v", line, err)
		}
		if ack != "" {
			if _, err := io.WriteString(conn, ack); err != nil {
				conn.Close()
				t.Fatal(err)
			}
		}
		conn.Close()
		err = <-done
		if (ack == "") != (err != nil) {
			t.Fatalf("relay receipt %q returned %v", ack, err)
		}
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
