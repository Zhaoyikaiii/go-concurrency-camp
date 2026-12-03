package tutor

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"concurrency.camp/internal/camp"
	"concurrency.camp/internal/i18n"
)

func (t Client) complete(ctx context.Context, messages []Message) (string, error) {
	body, err := json.Marshal(struct {
		Model    string    `json:"model"`
		Messages []Message `json:"messages"`
	}{t.model, messages})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, t.baseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if t.key != "" {
		req.Header.Set("Authorization", "Bearer "+t.key)
	}
	resp, err := t.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf(i18n.Text("tutor.api.connect"), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf(i18n.Text("tutor.api.status"), resp.StatusCode)
	}
	var parsed struct {
		Choices []struct {
			Message Message `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 256*1024)).Decode(&parsed); err != nil {
		return "", fmt.Errorf(i18n.Text("tutor.api.read"), err)
	}
	var reply string
	if len(parsed.Choices) > 0 {
		reply = strings.TrimSpace(camp.Plain(parsed.Choices[0].Message.Content))
	}
	if reply == "" {
		return "", errors.New(i18n.Text("tutor.api.empty"))
	}
	return clipped(reply, MaxReplyBytes), nil
}
