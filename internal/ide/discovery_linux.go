package ide

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
)

// GIO resolves MIME inheritance and desktop file locations. Its launcher
// interprets the desktop entry's Exec field using the desktop specification.
const desktopFileEditors = `import json, sys
from gi.repository import Gio
mime, _ = Gio.content_type_guess(sys.argv[1], None)
editors = []
for app in Gio.AppInfo.get_all_for_type(mime):
    if not isinstance(app, Gio.DesktopAppInfo) or not app.should_show():
        continue
    categories = set((app.get_categories() or "").split(";"))
    if categories.intersection(("IDE", "TextEditor")):
        editors.append([app.get_id(), app.get_display_name(), app.get_filename(), app.get_executable()])
print(json.dumps(editors))`

func systemEditors(ctx context.Context, file string) ([]Option, string) {
	if file == "" || (os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "") {
		return nil, ""
	}
	gio, err := exec.LookPath("gio")
	if err != nil {
		return nil, ""
	}
	output, err := exec.CommandContext(ctx, "python3", "-I", "-c", desktopFileEditors, file).Output()
	var apps [][4]string
	if err != nil || json.Unmarshal(output, &apps) != nil {
		return nil, ""
	}
	var options []Option
	for _, app := range apps {
		id, name, desktopFile, bin := app[0], app[1], app[2], app[3]
		if _, err := exec.LookPath(bin); err != nil || id == "" || desktopFile == "" {
			continue
		}
		editor := localEditor{name: gio, options: []string{"launch", desktopFile}}
		options = append(options, registeredOption(id, name, editor, bin, name))
	}
	return options, ""
}
