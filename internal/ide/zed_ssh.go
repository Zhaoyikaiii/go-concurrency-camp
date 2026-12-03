package ide

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"concurrency.camp/internal/i18n"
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
		return errors.New(i18n.Text("ide.zed.sshSize"))
	}
	dialer := net.Dialer{Timeout: 2 * time.Second}
	conn, err := dialer.DialContext(ctx, "unix", filepath.Join(z.root, ".camp", "zed-open.sock"))
	if err != nil {
		return fmt.Errorf(i18n.Text("ide.zed.sshUnavailable"), err)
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
		return errors.New(i18n.Text("ide.zed.sshUnconfirmed"))
	}
	return nil
}
