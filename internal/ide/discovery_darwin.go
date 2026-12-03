package ide

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
)

// Launch Services filters applications by the editor role for this file's type.
const registeredFileEditors = `ObjC.import("CoreServices");
ObjC.import("AppKit");
function run(argv) {
	const url = $.NSURL.fileURLWithPath(argv[0]);
	const urls = ObjC.castRefToObject($.LSCopyApplicationURLsForURL(url, $.kLSRolesEditor));
	const result = [];
	if (!urls || urls.isNil()) return JSON.stringify(result);
	for (let i = 0; i < urls.count; i++) {
		const app = $.NSBundle.bundleWithURL(urls.objectAtIndex(i));
		if (app.isNil() || app.executablePath.isNil() ||
			!$.NSFileManager.defaultManager.isExecutableFileAtPath(app.executablePath)) continue;
		const info = ObjC.deepUnwrap(app.infoDictionary);
		const aliases = [info.CFBundleExecutable, info.CFBundleName];
		for (const type of info.CFBundleURLTypes || []) aliases.push(...(type.CFBundleURLSchemes || []));
		result.push({ id: info.CFBundleIdentifier, name: info.CFBundleDisplayName || info.CFBundleName, aliases });
	}
	return JSON.stringify(result);
}`

func systemEditors(ctx context.Context, sourceFile string) ([]Option, string) {
	if sourceFile == "" || useZedSSH("zed") {
		return nil, ""
	}
	opener, err := exec.LookPath("open")
	if err != nil {
		return nil, ""
	}
	out, err := exec.CommandContext(ctx, "osascript", "-l", "JavaScript", "-e", registeredFileEditors, sourceFile).Output()
	var apps []struct {
		ID, Name string
		Aliases  []string
	}
	if err != nil || json.Unmarshal(out, &apps) != nil {
		return nil, ""
	}
	var options []Option
	var active string
	for _, app := range apps {
		if app.ID == "" || app.Name == "" {
			continue
		}
		editor := localEditor{name: opener, options: []string{"-b", app.ID}}
		option := registeredOption(app.ID, app.Name, editor, app.Aliases...)
		options = append(options, option)
		if app.ID == os.Getenv("__CFBundleIdentifier") {
			active = option.ID
		}
	}
	return options, active
}
