package tutor

import (
	"io"
	"os"
	"unicode/utf8"
)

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
