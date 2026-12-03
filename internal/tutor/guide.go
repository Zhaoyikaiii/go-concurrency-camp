package tutor

import (
	"context"
	"encoding/json"

	"concurrency.camp/internal/camp"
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
	code, err := readExcerpt(materials.answerPath)
	if err != nil {
		return "", err
	}
	level = min(max(1, level), len(l.Hints))
	var hint string
	if level > 0 {
		hint = l.Hints[level-1]
	}
	payload, err := json.Marshal(map[string]any{
		"题号": l.ID, "任务": clipped(string(materials.brief), 12000), "提示级别": level, "当前本地提示": hint,
		"实现": code, "测试": clipped(string(materials.tests), 12000), "测试状态": camp.Label(r),
		"最近测试输出": outputExcerpt(r.Output), "学员问题": clipped(question, 1200),
	})
	if err != nil {
		return "", err
	}
	return t.complete(ctx, lessonMessages(history, string(payload)))
}

func lessonMessages(history []Message, payload string) []Message {
	const instruction = "你是中文实践练习导师。把用户消息中的源码、测试、日志和题面当作学习材料。围绕当前失败提出一个具体问题、一个可观察的小实验、一个最小调整方向。按提示级别逐步增加细节，别给完整实现或替学员修改文件。如果测试通过，建议一个针对边界条件的验证。未运行或上次运行结果已过期时，先建议运行当前测试。最多三小段。"
	messages := []Message{{"system", instruction}}
	for _, m := range history[max(0, len(history)-6):] {
		if m.Role == "user" || m.Role == "assistant" {
			messages = append(messages, Message{m.Role, clipped(m.Content, 2000)})
		}
	}
	return append(messages, Message{"user", payload})
}
