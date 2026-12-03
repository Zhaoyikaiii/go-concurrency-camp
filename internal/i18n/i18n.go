// Package i18n holds the language of the current camp session.
package i18n

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

var chinese atomic.Bool

func localized(en, zh string) string {
	if chinese.Load() {
		return zh
	}
	return en
}

// Text looks up a dot-separated message key in the active language.
func Text(key string) string {
	message, ok := messages[key]
	if !ok {
		return key
	}
	return localized(message.en, message.zh)
}

func Current() string { return localized("en", "zh-CN") }

func normalize(language string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(language)) {
	case "en":
		return "en", nil
	case "zh-cn", "zh":
		return "zh-CN", nil
	default:
		return "", fmt.Errorf(Text("config.language.invalid"), language)
	}
}

// Load selects the repository's saved language, or English on first use.
func Load(root string) error {
	data, err := os.ReadFile(filepath.Join(root, ".camp", "language"))
	if errors.Is(err, os.ErrNotExist) {
		chinese.Store(false)
		return nil
	}
	if err != nil {
		return err
	}
	language, err := normalize(string(data))
	if err == nil {
		chinese.Store(language == "zh-CN")
	}
	return err
}

// Set persists the choice before updating the active session.
func Set(root, language string) error {
	language, err := normalize(language)
	if err != nil {
		return err
	}
	dir := filepath.Join(root, ".camp")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "language-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.WriteString(language + "\n")
	if err := errors.Join(writeErr, tmp.Close()); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), filepath.Join(dir, "language")); err != nil {
		return err
	}
	chinese.Store(language == "zh-CN")
	return nil
}

// Doc selects the Chinese sibling of an English Markdown file when available.
func Doc(path string) string {
	if chinese.Load() && filepath.Ext(path) == ".md" {
		sibling := strings.TrimSuffix(path, ".md") + ".zh-CN.md"
		if _, err := os.Stat(sibling); !errors.Is(err, os.ErrNotExist) {
			return sibling
		}
	}
	return path
}
