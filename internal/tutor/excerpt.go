package tutor

import (
	"io"
	"unicode/utf8"

	"concurrency.camp/internal/camp"
)

const MaxReplyBytes = 8000

func clipped(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	const suffix = "\n…"
	if limit < len(suffix) {
		return ""
	}
	n := limit - len(suffix)
	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}
	return s[:n] + suffix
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

func readExcerpt(root, path string) (string, error) {
	f, err := camp.OpenAnswerFile(root, path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 12001))
	return clipped(string(b), 12000), err
}
