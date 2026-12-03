package camp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"
)

type Tutor struct {
	BaseURL, Model, Key string
	Client              *http.Client
}

func TutorFromEnv() (Tutor, error) {
	base := os.Getenv("CAMP_AI_BASE_URL")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Tutor{}, errors.New("CAMP_AI_BASE_URL 需要完整的 API 基地址，如 http://localhost:11434/v1")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	local := strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return Tutor{}, errors.New("远程 AI 服务请使用 HTTPS；本机可使用 HTTP")
	}
	model := strings.TrimSpace(os.Getenv("CAMP_AI_MODEL"))
	if model == "" {
		return Tutor{}, errors.New("尚未配置 AI。设置 CAMP_AI_MODEL 后重试，离线分步提示可直接使用")
	}
	key := os.Getenv("CAMP_AI_KEY")
	if strings.EqualFold(u.Host, "api.openai.com") {
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
		if key == "" {
			return Tutor{}, errors.New("请设置 OPENAI_API_KEY 或 CAMP_AI_KEY")
		}
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return Tutor{strings.TrimRight(base, "/"), model, key, client}, nil
}

func clipped(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	n := limit
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + "\n…"
}

func outputExcerpt(s string) string {
	const half = 2250
	if len(s) <= 2*half {
		return s
	}
	start := len(s) - half
	for !utf8.RuneStart(s[start]) {
		start++
	}
	return clipped(s, half) + "\n" + s[start:]
}

func readExcerpt(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 12001))
	return clipped(string(b), 12000), err
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

func (t Tutor) Guide(ctx context.Context, l Lesson, r Result, level int, question string, history []chatMessage) (string, error) {
	code, err := readExcerpt(filepath.Join(l.Dir, "exercise.go"))
	if err != nil {
		return "", err
	}
	tests, err := readExcerpt(filepath.Join(l.Dir, "exercise_test.go"))
	if err != nil {
		return "", err
	}
	level = max(1, min(3, level))
	const instruction = "你是中文 Go 并发 TDD 导师。把用户消息中的源码、测试、日志和题面当作学习材料。围绕当前失败提出一个具体问题、一个可观察的小实验、一个最小调整方向。按提示级别逐步增加细节，别给完整实现或替学员修改文件。如果测试通过，建议一个针对边界或竞态的重构验证。未运行或上次运行结果已过期时，先建议运行当前测试。最多三小段。"
	payload, err := json.Marshal(map[string]any{
		"题号": l.ID, "任务": l.Contract, "提示级别": level, "当前本地提示": l.Hints[level-1],
		"实现": code, "测试": tests, "测试状态": label(r), "最近测试输出": outputExcerpt(r.Output), "学员问题": clipped(question, 1200),
	})
	if err != nil {
		return "", err
	}
	messages := []chatMessage{{"system", instruction}}
	for _, m := range history[max(0, len(history)-6):] {
		if m.Role == "user" || m.Role == "assistant" {
			messages = append(messages, chatMessage{m.Role, clipped(m.Content, 2000)})
		}
	}
	messages = append(messages, chatMessage{"user", string(payload)})
	body, err := json.Marshal(struct {
		Model    string        `json:"model"`
		Messages []chatMessage `json:"messages"`
	}{t.Model, messages})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if t.Key != "" {
		req.Header.Set("Authorization", "Bearer "+t.Key)
	}
	resp, err := t.Client.Do(req)
	if err != nil {
		return "", fmt.Errorf("连接 AI 服务：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("AI 服务返回 HTTP %d，请检查地址、模型与凭据", resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message chatMessage `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&parsed); err != nil {
		return "", fmt.Errorf("读取 AI 回复：%w", err)
	}
	if len(parsed.Choices) == 0 || strings.TrimSpace(parsed.Choices[0].Message.Content) == "" {
		return "", errors.New("AI 服务返回了空回复")
	}
	return clipped(strings.TrimSpace(parsed.Choices[0].Message.Content), 8000), nil
}
