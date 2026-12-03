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
	brief, err := l.VerifyReference(l.BriefFile())
	if err != nil {
		return lessonMaterials{}, err
	}
	tests, err := l.VerifyReference(l.TestFile())
	if err != nil {
		return lessonMaterials{}, err
	}
	answer, err := camp.EnsureAnswer(ctx, root, l)
	return lessonMaterials{brief: brief, tests: tests, answerPath: answer}, err
}
