package camp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var goLessonID = regexp.MustCompile(`^L[1-9][0-9]*-[0-9]{2,}$`)

func (goProvider) MatchesRoot(dir string) bool {
	_, modErr := os.Stat(filepath.Join(dir, "practice", "go.mod"))
	info, docsErr := os.Stat(filepath.Join(dir, "exercises"))
	return modErr == nil && docsErr == nil && info.IsDir()
}

func (goProvider) Discover(root string) ([]Lesson, error) {
	paths, err := filepath.Glob(filepath.Join(root, "practice", "l*-*", "README.md"))
	if err != nil {
		return nil, err
	}
	lessons := make([]Lesson, 0, len(paths))
	for _, path := range paths {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		lesson, err := parseGoLesson(path, data)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, lesson)
	}
	return lessons, nil
}

func parseGoLesson(p string, data []byte) (Lesson, error) {
	l := Lesson{ID: strings.ToUpper(filepath.Base(filepath.Dir(p))), Dir: filepath.Dir(p)}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	prefix := "# " + l.ID + "　"
	if !goLessonID.MatchString(l.ID) || !strings.HasPrefix(lines[0], prefix) {
		return Lesson{}, fmt.Errorf("题面编号错误 %s", p)
	}
	level, _, _ := strings.Cut(l.ID[1:], "-")
	var err error
	l.Tier, err = strconv.Atoi(level)
	if err != nil {
		return Lesson{}, fmt.Errorf("题目等级超出范围 %s", p)
	}
	l.Title = strings.TrimSpace(strings.TrimPrefix(lines[0], prefix))
	readGoSections(&l, lines[1:])
	if l.Title == "" || l.Goal == "" || l.Contract == "" || len(l.Hints) != 3 {
		return Lesson{}, fmt.Errorf("题面缺少标题、目标、任务或三级提示 %s", p)
	}
	return l, nil
}

func readGoSections(l *Lesson, lines []string) {
	section := ""
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimPrefix(line, "## ")
			continue
		}
		if line == "" {
			continue
		}
		switch section {
		case "":
			l.Goal = strings.TrimSpace(l.Goal + " " + line)
		case "本地任务":
			l.Contract = strings.TrimSpace(l.Contract + " " + line)
		case "分步提示":
			if _, v, ok := strings.Cut(line, ". "); ok {
				l.Hints = append(l.Hints, v)
			}
		}
	}
}
