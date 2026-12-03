package camp

import (
	"fmt"
	"strings"
)

type Lesson struct {
	ID, Title, Goal, Contract, Dir string
	Hints                          []string
	Kind                           string
	Tier                           int
	provider                       ExerciseProvider
}
type Catalog struct {
	Root    string
	Lessons []Lesson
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
