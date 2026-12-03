package camp

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"concurrency.camp/internal/i18n"
)

type Registry struct {
	providers []ExerciseProvider
}

// NewRegistry composes the exercise packs supported by this application.
func NewRegistry(providers ...ExerciseProvider) (Registry, error) {
	seen := map[string]bool{}
	for _, provider := range providers {
		if provider == nil {
			return Registry{}, errors.New(i18n.Text("catalog.pack.nil"))
		}
		format := provider.Format()
		if format.ID == "" || seen[format.ID] {
			return Registry{}, fmt.Errorf(i18n.Text("catalog.format.invalid"), format.ID)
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
			return "", errors.New(i18n.Text("catalog.root.missing"))
		}
	}
}

func (registry Registry) Load(root string) (Catalog, error) {
	return registry.load(root, i18n.Current())
}

func (registry Registry) load(root, language string) (Catalog, error) {
	c := Catalog{Root: root, Language: language, registry: registry}
	seen := map[string]bool{}
	for _, provider := range registry.providers {
		if !provider.MatchesRoot(root) {
			continue
		}
		lessons, err := provider.Discover(root, language)
		if err != nil {
			return c, err
		}
		for _, l := range lessons {
			l.ID = strings.ToUpper(l.ID)
			if !lessonIDPattern.MatchString(l.ID) || !filepath.IsLocal(l.ID) || seen[l.ID] {
				return c, fmt.Errorf(i18n.Text("catalog.id.invalid"), l.ID)
			}
			seen[l.ID] = true
			l.Kind = provider.Format().ID
			l.provider = provider
			c.Lessons = append(c.Lessons, l)
		}
	}
	if len(c.Lessons) == 0 {
		return c, errors.New(i18n.Text("catalog.empty"))
	}
	return c, nil
}

func FindRoot(start string) (string, error) { return shippedRegistry.FindRoot(start) }
func Load(root string) (Catalog, error)     { return shippedRegistry.Load(root) }
