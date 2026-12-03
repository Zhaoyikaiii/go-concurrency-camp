package tutor

import (
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

type Client struct {
	baseURL, model, key string
	httpClient          *http.Client
}

func configuredModel() string { return strings.TrimSpace(os.Getenv("CAMP_AI_MODEL")) }

// Enabled reports whether the learner selected the API tutor.
func Enabled() bool { return configuredModel() != "" }

func FromEnv() (Client, error) {
	base := os.Getenv("CAMP_AI_BASE_URL")
	if base == "" {
		base = "https://api.openai.com/v1"
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return Client{}, errors.New("CAMP_AI_BASE_URL 需要完整的 API 基地址，如 http://localhost:11434/v1")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	local := strings.EqualFold(host, "localhost") || ip != nil && ip.IsLoopback()
	if u.Scheme != "https" && !(u.Scheme == "http" && local) {
		return Client{}, errors.New("远程 AI 服务请使用 HTTPS；本机可使用 HTTP")
	}
	model := configuredModel()
	if model == "" {
		return Client{}, errors.New("尚未配置 AI。设置 CAMP_AI_MODEL 后重试，离线分步提示可直接使用")
	}
	key := os.Getenv("CAMP_AI_KEY")
	if strings.EqualFold(u.Host, "api.openai.com") {
		if key == "" {
			key = os.Getenv("OPENAI_API_KEY")
		}
		if key == "" {
			return Client{}, errors.New("请设置 OPENAI_API_KEY 或 CAMP_AI_KEY")
		}
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return Client{baseURL: strings.TrimRight(base, "/"), model: model, key: key, httpClient: client}, nil
}
