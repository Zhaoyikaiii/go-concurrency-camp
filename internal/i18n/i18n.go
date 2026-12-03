// Package i18n holds the language of the current camp session.
package i18n

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"

	"concurrency.camp/internal/checkout"
)

var chinese atomic.Bool

// Text looks up a dot-separated message key in the active language.
func Text(key string) string {
	return text(key, chinese.Load())
}

// English looks up a message in the default language regardless of the active session.
func English(key string) string { return text(key, false) }

func TextIn(language, key string) string { return text(key, language == "zh-CN") }

func text(key string, useChinese bool) string {
	message, ok := messages[key]
	if !ok {
		return key
	}
	if useChinese {
		return message.zh
	}
	return message.en
}

func Current() string {
	if chinese.Load() {
		return "zh-CN"
	}
	return "en"
}

func normalize(language string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "en":
		return "en", nil
	case "zh-cn", "zh":
		return "zh-CN", nil
	default:
		return "", errors.New(Text("config.language.invalid"))
	}
}

// Load selects the repository's saved language, or English on first use.
func Load(root string) error {
	language, err := Preference(root)
	if err == nil {
		chinese.Store(language == "zh-CN")
	}
	return err
}

// Preference reads the checkout's default language without changing the caller's locale.
func Preference(root string) (string, error) {
	dir, err := checkout.OpenState(root, false)
	if errors.Is(err, os.ErrNotExist) {
		return "en", nil
	}
	if err != nil {
		return "", err
	}
	defer dir.Close()
	f, err := checkout.OpenRegular(dir, "language")
	if errors.Is(err, os.ErrNotExist) {
		return "en", nil
	}
	if err != nil {
		return "", errors.New(Text("config.language.invalid"))
	}
	defer f.Close()
	const maxBytes = 32
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > maxBytes {
		return "", errors.New(Text("config.language.invalid"))
	}
	return normalize(string(data))
}

// Set persists the choice before updating the active session.
func Set(root, language string) error {
	language, err := normalize(language)
	if err != nil {
		return err
	}
	dir, err := checkout.OpenState(root, true)
	if err != nil {
		return err
	}
	defer dir.Close()
	name := "language-" + rand.Text()
	tmp, err := dir.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer dir.Remove(name)
	_, writeErr := tmp.WriteString(language + "\n")
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	if err := dir.Rename(name, "language"); err != nil {
		return err
	}
	chinese.Store(language == "zh-CN")
	return nil
}

// Doc selects the Chinese sibling of an English Markdown file when available.
func Doc(path string) string {
	return DocIn(Current(), path)
}

func DocIn(language, path string) string {
	if language == "zh-CN" && filepath.Ext(path) == ".md" {
		sibling := strings.TrimSuffix(path, ".md") + ".zh-CN.md"
		if _, err := os.Stat(sibling); !errors.Is(err, os.ErrNotExist) {
			return sibling
		}
	}
	return path
}
