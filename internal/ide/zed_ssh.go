package ide

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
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

// Filenames come from the exercise definition; transport never sends the repository.
type studyPacket struct {
	Folder string            `json:"folder"`
	Files  map[string][]byte `json:"files"`
	URI    string            `json:"uri"`
}

const maxStudyFile = 512 * 1024
const maxRelayLine = 4 * 1024 * 1024

func (z remoteZed) OpenDraft(ctx context.Context, workspace string, d Draft) error {
	folder := filepath.Base(workspace)
	p := studyPacket{Folder: folder, Files: make(map[string][]byte), URI: draftURL(folder, d)}
	for _, name := range d.Materials {
		if !filepath.IsLocal(name) || filepath.Base(name) != name || strings.ContainsAny(name, "/\\:") {
			return fmt.Errorf("无效的学习材料文件名 %q", name)
		}
		if _, exists := p.Files[name]; exists {
			return fmt.Errorf("重复的学习材料文件名 %q", name)
		}
		b, err := readStudyFile(filepath.Join(workspace, name))
		if err != nil {
			return err
		}
		p.Files[name] = b
	}
	data, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return z.send(ctx, "CAMP_STUDY "+base64.StdEncoding.EncodeToString(data))
}

func readStudyFile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, maxStudyFile+1))
	if len(b) > maxStudyFile {
		return nil, fmt.Errorf("学习材料 %s 超过 512 KiB", filepath.Base(path))
	}
	return b, err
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
	if err := conn.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		return err
	}
	_, err = fmt.Fprintln(conn, request)
	return err
}
