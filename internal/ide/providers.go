package ide

import "strconv"

var vscode = launcher{
	label: "VS Code",
	candidates: func(name string) []string {
		if name == "vscode" {
			return []string{"code"}
		}
		return []string{name}
	},
	locationArgs: func(loc Location) []string { return []string{"--goto", loc.Path + loc.Suffix()} },
	agent:        func(editor localEditor) DraftOpener { return vscodeAgent{editor} },
}

var goland = launcher{
	label: "GoLand",
	candidates: func(name string) []string {
		if name == "goland" {
			return []string{name, "goland.sh", "goland64.exe"}
		}
		return []string{name}
	},
	locationArgs: func(loc Location) []string {
		args := []string{"--line", strconv.Itoa(loc.Line)}
		if loc.Column > 0 {
			args = append(args, "--column", strconv.Itoa(loc.Column))
		}
		return append(args, loc.Path)
	},
}

var vim = launcher{
	locationArgs: func(loc Location) []string { return []string{"+" + strconv.Itoa(loc.Line), loc.Path} },
}

// Aliases are resolved once when constructing the editor, never in the UI.
var fileLaunchers = map[string]launcher{
	"zed": zedLauncher, "zed-preview": zedLauncher, "zeditor": zedLauncher,
	"goland": goland, "goland64": goland,
	"vscode": vscode, "code": vscode, "code-insiders": vscode, "code - insiders": vscode,
	"vi": vim, "vim": vim, "nvim": vim,
}

func Configured(root string) Services {
	file, mentor := editorSettings()
	services := configuredTarget(root, mentor)
	if services.EditorName != "" {
		services.MentorEditor = services.Editor
	}
	if file != mentor {
		services.Editor = configuredTarget(root, file).Editor
	}
	return services
}

func configuredTarget(root string, setting editorSetting) Services {
	if useZedSSH(setting.command) {
		z := remoteZed{root: root}
		return Services{Editor: z, Agent: z, EditorName: "Zed", Source: setting.source}
	}
	words, err := editorWords(setting.command)
	if err != nil {
		return Services{Editor: invalidEditor{err}, Source: setting.source}
	}
	name := commandName(words[0])
	editor := localEditor{words[0], words[1:], fileLaunchers[name]}
	services := Services{Editor: editor, Source: setting.source}
	if setting.source != "" {
		services.EditorName = editor.launcher.label
		if services.EditorName == "" {
			services.EditorName = name
		}
	}
	if editor.launcher.agent != nil {
		services.Agent = editor.launcher.agent(editor)
	}
	return services
}
