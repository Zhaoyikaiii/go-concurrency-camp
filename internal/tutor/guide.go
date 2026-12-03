package tutor

import (
	"context"
	"encoding/json"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (t Client) Guide(ctx context.Context, root string, l camp.Lesson, r camp.Result, level int, question string, history []Message) (string, error) {
	materials, err := readMaterials(ctx, root, l)
	if err != nil {
		return "", err
	}
	code, err := readExcerpt(root, materials.answerPath)
	if err != nil {
		return "", err
	}
	level = min(max(1, level), len(l.Hints))
	var hint string
	if level > 0 {
		hint = l.Hints[level-1]
	}
	return t.guide(ctx, i18n.Current(), history, map[string]any{
		i18n.Text("tutor.field.lessonID"):  l.ID,
		i18n.Text("tutor.field.task"):      clipped(string(materials.brief), 12000),
		i18n.Text("tutor.field.hintLevel"): level,
		i18n.Text("tutor.field.hint"):      hint,
		i18n.Text("tutor.field.answer"):    code,
		i18n.Text("tutor.field.tests"):     clipped(string(materials.tests), 12000),
		i18n.Text("tutor.field.status"):    camp.Label(r),
		i18n.Text("tutor.field.output"):    outputExcerpt(r.Output),
		i18n.Text("tutor.field.question"):  clipped(question, 1200),
	})
}

func (t Client) guide(ctx context.Context, language string, history []Message, material any) (string, error) {
	payload, err := json.Marshal(material)
	if err != nil {
		return "", err
	}
	return t.complete(ctx, lessonMessages(language, history, string(payload)))
}

func lessonMessages(language string, history []Message, payload string) []Message {
	instruction := i18n.TextIn(language, "tutor.guide.system")
	messages := []Message{{"system", instruction}}
	for _, m := range history[max(0, len(history)-6):] {
		if m.Role == "user" || m.Role == "assistant" {
			messages = append(messages, Message{m.Role, clipped(m.Content, 2000)})
		}
	}
	return append(messages, Message{"user", payload})
}
