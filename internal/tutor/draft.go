package tutor

import (
	"context"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
)

// PrepareDraft takes a snapshot of the working answer and verified lesson materials.
func PrepareDraft(ctx context.Context, root string, l camp.Lesson, question string) (ide.Draft, error) {
	materials, err := readMaterials(ctx, root, l)
	if err != nil {
		return ide.Draft{}, err
	}
	answer, err := readExcerpt(root, materials.answerPath)
	if err != nil {
		return ide.Draft{}, err
	}
	return ide.Draft{
		LessonID: l.ID, Title: l.Title, Question: question,
		Materials: [3]ide.Material{
			{Name: l.BriefFile(), Text: string(materials.brief)},
			{Name: l.AnswerFile(), Text: answer},
			{Name: l.TestFile(), Text: string(materials.tests)},
		},
	}, nil
}
