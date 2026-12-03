package ide

import (
	"context"
	"errors"
	"maps"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"concurrency.camp/internal/i18n"
)

// Option IDs identify editors across launches. Executables and arguments come
// from this discovery pass, even when an ID was previously saved to SQLite.
type Option struct {
	ID, Name string
	target   Services
}

type Inventory struct {
	Options     []Option
	terminal    string
	environment string
}

func (d Inventory) Find(id string) (Option, bool) {
	for _, opt := range d.Options {
		if opt.ID == id {
			return opt, true
		}
	}
	return Option{}, false
}

func (d *Inventory) add(opt Option) {
	if _, found := d.Find(opt.ID); !found {
		d.Options = append(d.Options, opt)
	}
}

func registeredOption(id, name string, opener FileOpener, aliases ...string) Option {
	key := "app/" + id
	for _, alias := range aliases {
		if p := fileLaunchers[commandName(alias)]; p.id != "" {
			key = p.id
			break
		}
	}
	target := Services{Editor: opener, MentorEditor: opener, EditorName: name, Source: i18n.Text("ide.source.installed")}
	return Option{key, name, target}
}

func Discover(ctx context.Context, root, sourceFile string) Inventory {
	var d Inventory
	relay := relayAvailable(ctx, root)
	addTarget := func(target Services) string {
		var id string
		label := target.EditorName
		switch editor := target.Editor.(type) {
		case remoteZed:
			if !relay {
				return ""
			}
			id = "zed-ssh"
		case localEditor:
			if _, err := editor.executable(); err != nil {
				return ""
			}
			id = editor.launcher.id
			if id == "" || len(editor.options) > 0 {
				id = target.Source + "/" + commandName(editor.name)
				label += " (" + target.Source + ")"
			}
		default:
			return ""
		}
		d.add(Option{id, label, target})
		return id
	}

	host := terminalEditor(findGoLandParent)
	if host != "" {
		d.terminal = addTarget(commandTarget(root, []string{host}, i18n.Text("ide.source.terminal")))
	}
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			d.environment = addTarget(configuredTarget(root, editorSetting{value, key}))
			if d.environment != "" {
				break
			}
		}
	}
	source := i18n.Text("ide.source.installed")
	for _, name := range slices.Sorted(maps.Keys(fileLaunchers)) {
		provider := fileLaunchers[name]
		if _, found := d.Find(provider.id); provider.label != "" && !found {
			addTarget(commandTarget(root, []string{name}, source))
		}
	}
	if relay {
		addTarget(commandTarget(root, []string{"zed-ssh"}, source))
	}
	system, active := systemEditors(ctx, sourceFile)
	for _, option := range system {
		d.add(option)
	}
	// The system can register an editor even when its CLI is absent.
	if d.terminal == "" && !useZedSSH(host) {
		d.terminal = fileLaunchers[commandName(host)].id
		if d.terminal == "" {
			d.terminal = active
		}
	}
	slices.SortFunc(d.Options, func(a, b Option) int { return strings.Compare(a.ID, b.ID) })
	return d
}

func relayAvailable(ctx context.Context, root string) bool {
	socket := filepath.Join(root, ".camp", "zed-open.sock")
	info, err := os.Lstat(socket)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		return false
	}
	dialer := net.Dialer{Timeout: 200 * time.Millisecond}
	conn, err := dialer.DialContext(ctx, "unix", socket)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

func (d Inventory) Resolve(saved string) Services {
	if opt, ok := d.Find(saved); ok {
		target := opt.target
		target.Source = i18n.Text("ide.source.saved")
		return target
	}
	if opt, ok := d.Find(d.terminal); ok {
		target := opt.target
		target.Source = i18n.Text("ide.source.terminal")
		return target
	}
	if opt, ok := d.Find(d.environment); ok {
		return opt.target
	}
	switch len(d.Options) {
	case 0:
		name := "vi"
		if runtime.GOOS == "windows" {
			name = "notepad"
		}
		if _, err := exec.LookPath(name); err != nil {
			return Services{Editor: invalidEditor{errors.New(i18n.Text("config.editor.none"))}}
		}
		return configuredTarget("", editorSetting{command: name})
	case 1:
		return d.Options[0].target
	default:
		return Services{Choices: d.Options}
	}
}
