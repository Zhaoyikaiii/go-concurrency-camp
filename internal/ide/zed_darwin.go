package ide

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// Ask Launch Services for the registered Zed app and NSBundle for its CLI.
const bundledZedCLI = `ObjC.import("AppKit");
function run() {
	const app = $.NSWorkspace.sharedWorkspace.URLForApplicationToOpenURL($.NSURL.URLWithString("zed://"));
	if (app.isNil()) return "";
	const cli = $.NSBundle.bundleWithURL(app).URLForAuxiliaryExecutable("cli");
	return cli.isNil() ? "" : ObjC.unwrap(cli.path);
}`

func zedLauncherCandidates(name string) []string {
	names := []string{name}
	if !strings.EqualFold(name, "zed") {
		return names
	}
	if _, err := exec.LookPath(name); err == nil {
		return names
	}
	out, err := exec.Command("osascript", "-l", "JavaScript", "-e", bundledZedCLI).Output()
	if path := strings.TrimSuffix(string(out), "\n"); err == nil && filepath.IsAbs(path) {
		names = append(names, path)
	}
	return names
}
