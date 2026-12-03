package camp

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Line and column are one-based. A zero value means no position was requested.
type fileLocation struct {
	path         string
	line, column int
}

var lessonFiles = [...]struct{ key, label, name string }{
	{"o", "题面", "README.md"},
	{"e", "实现", "exercise.go"},
	{"v", "测试", "exercise_test.go"},
}

func (loc fileLocation) suffix() string {
	if loc.line == 0 {
		return ""
	}
	s := ":" + strconv.Itoa(loc.line)
	if loc.column > 0 {
		s += ":" + strconv.Itoa(loc.column)
	}
	return s
}

// Integrated terminals resolve path links from the shell's working directory.
// Plain paths work in a remote IDE workspace as well as in a local one.
func (loc fileLocation) display(cwd string) string {
	path, err := filepath.Rel(cwd, loc.path)
	if err != nil {
		path = loc.path
	} else if filepath.IsLocal(path) {
		path = "." + string(filepath.Separator) + path
	}
	return path + loc.suffix()
}

// Go prints package-relative locations for compiler errors and assertions,
// and absolute locations in stack traces and race reports.
var goPosition = regexp.MustCompile(`(?m)^[\t ]*([^\r\n]+?\.go):([1-9][0-9]*)(?::([1-9][0-9]*))?(?:[\t :]|$)`)

func firstLessonLocation(l Lesson, output string) fileLocation {
	for _, m := range goPosition.FindAllStringSubmatch(plain(output), -1) {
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
			return fileLocation{path: path, line: line, column: column}
		}
	}
	return fileLocation{}
}
