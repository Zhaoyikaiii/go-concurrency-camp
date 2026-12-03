package tui

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
	"concurrency.camp/internal/ide"
)

type lessonLink struct{ key, label, name string }

func lessonFiles(l camp.Lesson) [3]lessonLink {
	return [3]lessonLink{{"o", i18n.Text("lesson.file.brief"), l.BriefFile()}, {"e", i18n.Text("lesson.file.answer"), l.AnswerFile()}, {"v", i18n.Text("lesson.file.tests"), l.TestFile()}}
}

// Integrated terminals resolve path links from the shell's working directory.
// Plain paths work in a remote IDE workspace as well as in a local one.
func displayLocation(loc ide.Location, cwd string) string {
	path, err := filepath.Rel(cwd, loc.Path)
	if err != nil {
		path = loc.Path
	} else if filepath.IsLocal(path) {
		path = "." + string(filepath.Separator) + path
	}
	return path + loc.Suffix()
}

// Test diagnostics may contain relative or absolute file:line[:column] positions.
var diagnosticPosition = regexp.MustCompile(`(?m)^[\t ]*([^\r\n]+?):([1-9][0-9]*)(?::([1-9][0-9]*))?(?:[\t :]|$)`)

func firstLessonLocation(l camp.Lesson, output string) ide.Location {
	for _, m := range diagnosticPosition.FindAllStringSubmatch(camp.Plain(output), -1) {
		path := filepath.Clean(m[1])
		if !filepath.IsAbs(path) {
			path = filepath.Join(l.Dir, path)
		}
		relative, err := filepath.Rel(l.Dir, path)
		if err != nil || !filepath.IsLocal(relative) || strings.ContainsRune(relative, filepath.Separator) {
			continue
		}
		line, err := strconv.Atoi(m[2])
		if err != nil {
			continue
		}
		column, err := strconv.Atoi(m[3])
		if m[3] != "" && err != nil {
			continue
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return ide.Location{Path: path, Line: line, Column: column}
		}
	}
	return ide.Location{}
}
