package ide

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func useZedSSH(setting string) bool {
	switch strings.ToLower(setting) {
	case "zed-ssh":
		return true
	case "zed":
		return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_CLIENT") != "" || os.Getenv("SSH_TTY") != ""
	}
	return false
}

type remoteZed struct{ root string }

func (remoteZed) Name() string { return "Zed Agent" }

func (z remoteZed) OpenFile(ctx context.Context, loc Location) (Command, error) {
	path, err := filepath.Abs(loc.Path)
	if err != nil {
		return nil, err
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // Drive-letter paths in a URI.
	}
	target := url.URL{Path: path}
	request := "CAMP_OPEN " + target.EscapedPath() + loc.Suffix()
	return backgroundCommand(func() error { return z.send(ctx, request) }), nil
}

const agentRequest = "CAMP_AGENT "
const forwardedReceipt = "FORWARDED\n"
const maxRelayLine = 4 * 1024 * 1024

func (z remoteZed) OpenDraft(ctx context.Context, d Draft) error {
	return z.send(ctx, agentRequest+draftURL(d))
}

func (z remoteZed) send(ctx context.Context, request string) error {
	if len(request)+1 > maxRelayLine {
		return fmt.Errorf("Zed SSH 请求超过 4 MiB")
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "unix", filepath.Join(z.root, ".camp", "zed-open.sock"))
	if err != nil {
		return fmt.Errorf("无法连接 Zed SSH 助手，请先按 README 在本机 PowerShell 启动连接：%w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if err := conn.SetDeadline(time.Now().Add(3 * time.Second)); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(conn, request); err != nil {
		return err
	}
	if strings.HasPrefix(request, agentRequest) {
		return expectForwarded(conn)
	}
	return nil
}

// The relay can acknowledge writing to SSH stdout. Only Zed knows what
// window and thread received the request.
func expectForwarded(conn io.Reader) error {
	var ack [len(forwardedReceipt)]byte
	if _, err := io.ReadFull(conn, ack[:]); err != nil || string(ack[:]) != forwardedReceipt {
		return fmt.Errorf("未收到 Zed SSH 助手的转发回执，请更新两端的助手并重新连接")
	}
	return nil
}
