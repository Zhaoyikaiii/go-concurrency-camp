package camp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"concurrency.camp/internal/i18n"
)

var goLessonID = regexp.MustCompile(`^L[1-9][0-9]*-[0-9]{2,}$`)

func (goProvider) MatchesRoot(dir string) bool {
	_, modErr := os.Stat(filepath.Join(dir, "practice", "go.mod"))
	info, docsErr := os.Stat(filepath.Join(dir, "exercises"))
	return modErr == nil && docsErr == nil && info.IsDir()
}

func (goProvider) Discover(root, language string) ([]Lesson, error) {
	paths, err := filepath.Glob(filepath.Join(root, "practice", "l*-*", "README.md"))
	if err != nil {
		return nil, err
	}
	lessons := make([]Lesson, 0, len(paths))
	for _, path := range paths {
		path = i18n.DocIn(language, path)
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
	l := Lesson{ID: strings.ToUpper(filepath.Base(filepath.Dir(p))), Dir: filepath.Dir(p), brief: filepath.Base(p)}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	heading := strings.Fields(lines[0])
	if !goLessonID.MatchString(l.ID) || len(heading) < 2 || heading[0] != "#" || heading[1] != l.ID {
		return Lesson{}, fmt.Errorf(i18n.Text("catalog.brief.invalidID"), p)
	}
	level, _, _ := strings.Cut(l.ID[1:], "-")
	var err error
	l.Tier, err = strconv.Atoi(level)
	if err != nil {
		return Lesson{}, fmt.Errorf(i18n.Text("catalog.brief.level"), p)
	}
	l.Title = strings.Join(heading[2:], " ")
	readGoSections(&l, lines[1:])
	if l.Title == "" || l.Goal == "" || l.Contract == "" || len(l.Hints) != 3 {
		return Lesson{}, fmt.Errorf(i18n.Text("catalog.brief.incomplete"), p)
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
		case "Local task", "本地任务":
			l.Contract = strings.TrimSpace(l.Contract + " " + line)
		case "Hints", "分步提示":
			if _, v, ok := strings.Cut(line, ". "); ok {
				l.Hints = append(l.Hints, v)
			}
		}
	}
}
