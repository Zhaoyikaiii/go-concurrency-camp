package camp

import (
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func useZedSSH() bool {
	switch strings.ToLower(preferredEditor()) {
	case "zed-ssh":
		return true
	case "zed":
		return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_CLIENT") != "" || os.Getenv("SSH_TTY") != ""
	}
	return false
}

func sendZedOpen(root string, loc fileLocation) error {
	path, err := filepath.Abs(loc.path)
	if err != nil {
		return err
	}
	path = filepath.ToSlash(path)
	if !strings.HasPrefix(path, "/") {
		path = "/" + path // Drive-letter paths in a URI.
	}
	target := url.URL{Path: path}
	deadline := time.Now().Add(time.Second)
	dialer := net.Dialer{Deadline: deadline}
	conn, err := dialer.Dial("unix", filepath.Join(root, ".camp", "zed-open.sock"))
	if err != nil {
		return fmt.Errorf("无法连接 Zed SSH 助手，请先按 README 在本机 PowerShell 启动连接：%w", err)
	}
	defer conn.Close()
	if err := conn.SetWriteDeadline(deadline); err != nil {
		return err
	}
	_, err = fmt.Fprintf(conn, "CAMP_OPEN %s%s\n", target.EscapedPath(), loc.suffix())
	return err
}
