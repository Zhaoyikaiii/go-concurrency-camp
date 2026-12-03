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

// The same registry supplies CLI discovery and the launch protocol for each alias.
var fileLaunchers = func() map[string]launcher {
	result := make(map[string]launcher)
	register := func(provider launcher, id string, aliases ...string) {
		provider.id = id
		result[id] = provider
		for _, alias := range aliases {
			result[alias] = provider
		}
	}
	register(zedLauncher, "zed", "zeditor")
	preview := zedLauncher
	preview.label = "Zed Preview"
	register(preview, "zed-preview")
	register(goland, "goland", "goland64")
	register(vscode, "code", "vscode")
	insiders := vscode
	insiders.label = "VS Code Insiders"
	register(insiders, "code-insiders", "code - insiders", "vscode-insiders")
	for _, name := range []string{"vi", "vim", "nvim"} {
		register(vim, name)
	}
	return result
}()

func configuredTarget(root string, setting editorSetting) Services {
	words, err := editorWords(setting.command)
	if err != nil {
		return Services{Editor: invalidEditor{err}, Source: setting.source}
	}
	return commandTarget(root, words, setting.source)
}

func commandTarget(root string, words []string, source string) Services {
	if len(words) == 1 && useZedSSH(words[0]) {
		z := remoteZed{root: root}
		return Services{Editor: z, MentorEditor: z, Agent: z, EditorName: "Zed", Source: source}
	}
	name := commandName(words[0])
	editor := localEditor{words[0], words[1:], fileLaunchers[name]}
	services := Services{Editor: editor, Source: source}
	if source != "" {
		services.MentorEditor = editor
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
