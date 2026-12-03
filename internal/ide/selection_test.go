package ide

import "testing"

func TestMentorDestination(t *testing.T) {
	for _, key := range []string{"CAMP_EDITOR", "VISUAL", "EDITOR", "TERM_PROGRAM", "ZED_TERM", "TERMINAL_EMULATOR", "__INTELLIJ_COMMAND_HISTFILE__", "VSCODE_GIT_ASKPASS_NODE"} {
		t.Setenv(key, "")
	}
	check := func(name, source string, draft bool) {
		t.Helper()
		s := Configured("")
		if s.Editor == nil || (s.MentorEditor != nil) != (name != "") || s.EditorName != name || s.Source != source || (s.Agent != nil) != draft {
			t.Fatalf("target = %q from %q, agent = %T", s.EditorName, s.Source, s.Agent)
		}
	}
	check("", "", false)
	t.Setenv("TERM_PROGRAM", "vscode")
	t.Setenv("EDITOR", "vim")
	check("VS Code", "integrated terminal", true)
	if got := Configured("").Editor.(localEditor).name; got != "vim" {
		t.Fatalf("file editor = %s", got)
	}
	t.Setenv("CAMP_EDITOR", "goland")
	check("GoLand", "CAMP_EDITOR", false)
	t.Setenv("CAMP_EDITOR", "zed-ssh")
	check("Zed", "CAMP_EDITOR", true)
}

func TestJetBrainsTerminalDetection(t *testing.T) {
	for _, key := range []string{"TERM_PROGRAM", "ZED_TERM", "TERMINAL_EMULATOR", "__INTELLIJ_COMMAND_HISTFILE__", "VSCODE_GIT_ASKPASS_NODE"} {
		t.Setenv(key, "")
	}
	unused := func() string { t.Fatal("probed a non-JetBrains terminal"); return "" }
	if got := terminalEditor(unused); got != "" {
		t.Fatal(got)
	}
	t.Setenv("TERM_PROGRAM", "vscode")
	if got := terminalEditor(unused); got != "code" {
		t.Fatal(got)
	}
	t.Setenv("TERM_PROGRAM", "")
	t.Setenv("TERMINAL_EMULATOR", "JetBrains-JediTerm")
	noParent := func() string { return "" }
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "/config/JetBrains/PyCharm2026.2/terminal/history/demo")
	if got := terminalEditor(noParent); got != "" {
		t.Fatalf("selected %q for PyCharm", got)
	}
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "/config/JetBrains/GoLand2026.2/terminal/history/demo")
	if got := terminalEditor(noParent); got != "goland" {
		t.Fatal(got)
	}
	path := "C:/Go tools/GoLand/bin/goland64.exe"
	t.Setenv("__INTELLIJ_COMMAND_HISTFILE__", "")
	if got := terminalEditor(func() string { return path }); got != path {
		t.Fatal(got)
	}
}
