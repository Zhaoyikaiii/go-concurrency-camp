package tutor

import (
	"context"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
)

// Pass text snapshots so the agent can answer without opening a project or reading files.
func OpenDraft(ctx context.Context, opener ide.DraftOpener, root string, l camp.Lesson, question string) error {
	materials, err := readMaterials(ctx, root, l)
	if err != nil {
		return err
	}
	answer, err := readExcerpt(materials.answerPath)
	if err != nil {
		return err
	}
	return opener.OpenDraft(ctx, ide.Draft{
		LessonID: l.ID, Title: l.Title, Question: question,
		Materials: [3]ide.Material{
			{Name: l.BriefFile(), Text: string(materials.brief)},
			{Name: l.AnswerFile(), Text: answer},
			{Name: l.TestFile(), Text: string(materials.tests)},
		},
	})
}
