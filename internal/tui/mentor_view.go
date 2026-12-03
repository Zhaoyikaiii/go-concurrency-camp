package tui

import (
	"strings"

	"concurrency.camp/internal/camp"
)

const mentorSetup = "未识别到 IDE。可按 c 复制，或设置 CAMP_EDITOR 后重新启动。"

func (m *ui) mentorView() ([]string, string) {
	lines := []string{camp.Plain(m.lesson.ID + "  " + m.lesson.Title + "  /  导师")}
	prompt := m.mentorPromptLines()
	start := min(m.mentor.scroll, max(0, len(prompt)-m.visible()))
	lines = append(lines, prompt[start:min(len(prompt), start+m.visible())]...)
	keys := []string{"c 复制提示词", "e 编辑问题"}
	if m.ide.Agent != nil || m.ide.MentorEditor != nil {
		keys = append([]string{"a 打开 IDE"}, keys...)
	}
	if m.apiTutor {
		keys = append(keys, "Enter 向 API 导师发送")
	}
	keys = append(keys, "↑↓ 滚动", "Esc 返回")
	return lines, strings.Join(keys, "  ")
}

func (m *ui) mentorTarget() string {
	target := m.ide.EditorName
	if target == "" && m.ide.Agent == nil {
		if m.ide.Source != "" {
			return m.ide.Source + " 中的编辑器命令无效。可按 c 复制，或修正命令后重新启动。"
		}
		return mentorSetup
	}
	if m.ide.Source != "" {
		target += "（" + m.ide.Source + "）"
	}
	if m.ide.Agent != nil {
		return target + "  ·  a 在 " + m.ide.Agent.Name() + " 打开草稿"
	}
	return target + "  ·  a 打开本题答案，可先按 c 复制，再粘贴到聊天面板"
}

func (m *ui) mentorPromptLines() []string {
	return m.wrap(m.mentorTarget() + "\n\n提示词\n" + m.mentor.draft.Prompt())
}
