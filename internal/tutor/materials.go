package tutor

import (
	"context"

	"concurrency.camp/internal/camp"
)

type lessonMaterials struct {
	brief, tests []byte
	answerPath   string
}

func readMaterials(ctx context.Context, root string, l camp.Lesson) (lessonMaterials, error) {
	materials, err := readReferences(l)
	if err == nil {
		materials.answerPath, err = camp.EnsureAnswer(ctx, root, l)
	}
	return materials, err
}

func readReferences(l camp.Lesson) (lessonMaterials, error) {
	brief, err := l.VerifyReference(l.BriefFile())
	if err != nil {
		return lessonMaterials{}, err
	}
	tests, err := l.VerifyReference(l.TestFile())
	if err != nil {
		return lessonMaterials{}, err
	}
	return lessonMaterials{brief: brief, tests: tests}, nil
}
