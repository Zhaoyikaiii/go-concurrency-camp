package ide

import (
	"fmt"
	"net/url"
	"strings"
	"unicode/utf8"
)

const agentURLPrefix = "zed://agent?prompt="

func draftURL(d Draft) string {
	var prompt strings.Builder
	fmt.Fprintf(&prompt, "我在练习 %s「%s」。请根据下方摘录，用中文给我一个可以验证的提示。由我修改答案，请不要编辑文件或运行命令。\n\n我的问题：%s",
		promptExcerpt(d.LessonID, 80), promptExcerpt(d.Title, 180), promptExcerpt(d.Question, 1200))
	// Percent encoding can triple the UTF-8 byte count. Keep the URI below
	// the 16,000-character limit supported by the Windows SSH bridge.
	budgets := [3]int{950, 1400, 950}
	for i, m := range d.Materials {
		fmt.Fprintf(&prompt, "\n\n%s\n%s", promptExcerpt(m.Name, 80), promptExcerpt(m.Text, budgets[i]))
	}
	return agentURLPrefix + url.QueryEscape(prompt.String())
}

func promptExcerpt(s string, maxBytes int) string {
	if len(s) <= maxBytes {
		return strings.ToValidUTF8(s, "?")
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(s[end]) {
		end--
	}
	return strings.ToValidUTF8(s[:end], "?") + "\n…"
}
