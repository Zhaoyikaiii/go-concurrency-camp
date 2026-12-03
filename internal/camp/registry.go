package camp

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

type Registry struct {
	providers []ExerciseProvider
}

// NewRegistry composes the exercise packs supported by this application.
func NewRegistry(providers ...ExerciseProvider) (Registry, error) {
	seen := map[string]bool{}
	for _, provider := range providers {
		if provider == nil {
			return Registry{}, fmt.Errorf("题包不能为空")
		}
		format := provider.Format()
		if format.ID == "" || seen[format.ID] {
			return Registry{}, fmt.Errorf("无效或重复的题型 %q", format.ID)
		}
		seen[format.ID] = true
		if err := format.validateFiles(); err != nil {
			return Registry{}, err
		}
	}
	return Registry{providers: append([]ExerciseProvider(nil), providers...)}, nil
}

var shippedRegistry = Registry{providers: []ExerciseProvider{GoExercises()}}
var lessonIDPattern = regexp.MustCompile(`^[A-Z0-9][A-Z0-9_-]*$`)

func (registry Registry) FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for ; ; dir = filepath.Dir(dir) {
		for _, p := range registry.providers {
			if p.MatchesRoot(dir) {
				return dir, nil
			}
		}
		if dir == filepath.Dir(dir) {
			return "", fmt.Errorf("请在练习题库目录中启动")
		}
	}
}

func (registry Registry) Load(root string) (Catalog, error) {
	c := Catalog{Root: root}
	seen := map[string]bool{}
	for _, provider := range registry.providers {
		if !provider.MatchesRoot(root) {
			continue
		}
		lessons, err := provider.Discover(root)
		if err != nil {
			return c, err
		}
		for _, l := range lessons {
			l.ID = strings.ToUpper(l.ID)
			if !lessonIDPattern.MatchString(l.ID) || !filepath.IsLocal(l.ID) || seen[l.ID] {
				return c, fmt.Errorf("无效或重复的题号 %q", l.ID)
			}
			seen[l.ID] = true
			l.Kind = provider.Format().ID
			l.provider = provider
			c.Lessons = append(c.Lessons, l)
		}
	}
	if len(c.Lessons) == 0 {
		return c, fmt.Errorf("未找到本地练习")
	}
	return c, nil
}

func FindRoot(start string) (string, error) { return shippedRegistry.FindRoot(start) }
func Load(root string) (Catalog, error)     { return shippedRegistry.Load(root) }
