package tutor

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/ide"
)

// OpenDraft gives the IDE a private copy that remains available for follow-up
// questions after the launcher exits.
func OpenDraft(ctx context.Context, opener ide.DraftOpener, root string, l camp.Lesson, question string) error {
	materials, err := readMaterials(ctx, root, l)
	if err != nil {
		return err
	}
	source, err := os.ReadFile(materials.answerPath)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "camp-study-"+l.ID+"-")
	if err != nil {
		return err
	}
	draft := ide.Draft{
		LessonID: l.ID, Title: l.Title, Question: question,
		Materials: [3]string{l.BriefFile(), l.AnswerFile(), l.TestFile()},
	}
	files := [3][]byte{materials.brief, source, materials.tests}
	if err = writeMaterials(dir, draft.Materials, files); err == nil {
		err = opener.OpenDraft(ctx, dir, draft)
	}
	if err != nil {
		return errors.Join(err, os.RemoveAll(dir))
	}
	return nil
}

func writeMaterials(dir string, names [3]string, contents [3][]byte) error {
	for i, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), contents[i], 0600); err != nil {
			return fmt.Errorf("准备辅导资料 %s：%w", name, err)
		}
	}
	return nil
}
