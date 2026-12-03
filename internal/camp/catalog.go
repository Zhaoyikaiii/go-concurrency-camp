package camp

import (
	"fmt"
	"strings"

	"concurrency.camp/internal/i18n"
)

type Lesson struct {
	ID, Title, Goal, Contract, Dir string
	Hints                          []string
	Kind                           string
	Tier                           int
	provider                       ExerciseProvider
	brief                          string
}
type Catalog struct {
	Root     string
	Language string
	Lessons  []Lesson
	registry Registry
}

// Reload rediscovers the same packs in the selected language.
func (c Catalog) Reload(language string) (Catalog, error) {
	if c.registry.providers == nil {
		return shippedRegistry.load(c.Root, language)
	}
	return c.registry.load(c.Root, language)
}

func (c Catalog) Find(id string) (Lesson, error) {
	id = strings.ToUpper(id)
	for _, l := range c.Lessons {
		if l.ID == id {
			return l, nil
		}
	}
	return Lesson{}, fmt.Errorf(i18n.Text("catalog.lesson.unknown"), id)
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
