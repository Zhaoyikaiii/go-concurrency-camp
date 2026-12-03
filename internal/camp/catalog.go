package camp

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type Lesson struct {
	ID, Title, Goal, Contract, Dir string
	Hints                          []string
}
type Catalog struct {
	Root    string
	Lessons []Lesson
}

var idPattern = regexp.MustCompile(`^L[1-7]-[0-9]{2}$`)

func FindRoot(start string) (string, error) {
	for dir := start; ; dir = filepath.Dir(dir) {
		if _, err := os.Stat(filepath.Join(dir, "practice", "go.mod")); err == nil {
			if _, err = os.Stat(filepath.Join(dir, "exercises")); err == nil {
				return dir, nil
			}
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("请在 go-concurrency-camp 仓库中启动")
		}
	}
}

func Load(root string) (Catalog, error) {
	c := Catalog{Root: root}
	paths, err := filepath.Glob(filepath.Join(root, "practice", "l*-*", "README.md"))
	if err != nil {
		return c, err
	}
	sort.Strings(paths)
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return c, err
		}
		l := Lesson{ID: strings.ToUpper(filepath.Base(filepath.Dir(p))), Dir: filepath.Dir(p)}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		prefix := "# " + l.ID + "　"
		if !idPattern.MatchString(l.ID) || !strings.HasPrefix(lines[0], prefix) {
			return c, fmt.Errorf("题面编号错误 %s", p)
		}
		l.Title = strings.TrimPrefix(lines[0], prefix)
		section := ""
		for _, line := range lines[1:] {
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
		if l.Title == "" || l.Contract == "" || len(l.Hints) != 3 {
			return c, fmt.Errorf("题面缺少任务或三级提示 %s", p)
		}
		c.Lessons = append(c.Lessons, l)
	}
	if len(c.Lessons) == 0 {
		return c, fmt.Errorf("未找到本地练习")
	}
	return c, nil
}

func (c Catalog) Find(id string) (Lesson, error) {
	id = strings.ToUpper(id)
	for _, l := range c.Lessons {
		if l.ID == id {
			return l, nil
		}
	}
	return Lesson{}, fmt.Errorf("未知题号 %q，示例 L1-02", id)
}

func (c Catalog) Filter(query string) []Lesson {
	query = strings.ToLower(strings.TrimSpace(query))
	var found []Lesson
	for _, l := range c.Lessons {
		s := strings.ToLower(l.ID + " " + l.Title + " " + l.Goal + " " + l.Contract)
		if strings.Contains(s, query) {
			found = append(found, l)
		}
	}
	return found
}

func Hint(l Lesson, level int, r Result) string {
	level = max(1, min(level, len(l.Hints)))
	prefix := ""
	if r.State == "red" {
		switch {
		case strings.Contains(r.Output, "DATA RACE"):
			prefix = "竞态报告中，两条调用栈访问的是哪个共享值？"
		case strings.Contains(r.Output, "test timed out") || strings.Contains(r.Output, "deadlock"):
			prefix = "先找仍在等待的 goroutine。它要等谁发送、关闭或解锁？"
		case strings.Contains(r.Output, "[build failed]") || strings.Contains(r.Output, "undefined:"):
			prefix = "先处理第一条编译错误，核对测试调用的参数和返回值。"
		case strings.Contains(r.Output, "TODO:"):
			prefix = "先读失败测试的输入与第一条断言，从它调用的待实现函数开始。"
		default:
			prefix = "比较失败断言的期望与实际值，找出最早出现差异的事件。"
		}
	}
	if prefix != "" {
		prefix += "\n"
	}
	return prefix + []string{"先想一想", "做个小实验", "调整方向"}[level-1] + " " + strconv.Itoa(level) + "/3　" + l.Hints[level-1]
}
