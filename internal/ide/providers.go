package ide

import "strconv"

var vscode = launcher{
	candidates: func(name string) []string {
		if name == "vscode" {
			return []string{"code"}
		}
		return []string{name}
	},
	locationArgs: func(loc Location) []string { return []string{"--goto", loc.Path + loc.Suffix()} },
}

var goland = launcher{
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
	"vscode": vscode, "code": vscode, "code-insiders": vscode,
	"vi": vim, "vim": vim, "nvim": vim,
}

func Configured(root string) Services {
	if useZedSSH() {
		z := remoteZed{root: root}
		return Services{Editor: z, Agent: z}
	}
	var agent DraftOpener = localZed{localEditor{name: "zed", launcher: zedLauncher}}
	words, err := editorWords(preferredEditor())
	if err != nil {
		return Services{Editor: invalidEditor{err}, Agent: agent}
	}
	name := commandName(words[0])
	editor := localEditor{words[0], words[1:], fileLaunchers[name]}
	if editor.launcher.agent != nil {
		agent = editor.launcher.agent(editor)
	}
	return Services{Editor: editor, Agent: agent}
}
