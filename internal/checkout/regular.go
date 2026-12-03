// Package checkout opens files relative to the selected camp repository.
package checkout

import (
	"errors"
	"os"
)

var ErrNotRegular = errors.New("not a regular file")

// OpenState returns the checkout's private .camp directory.
func OpenState(path string, create bool) (*os.Root, error) {
	if create {
		if err := os.MkdirAll(path, 0700); err != nil {
			return nil, err
		}
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	if create {
		if err := root.Mkdir(".camp", 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return nil, err
		}
	}
	info, err := root.Lstat(".camp")
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, errors.New(".camp must be a directory inside the checkout")
	}
	return root.OpenRoot(".camp")
}

// OpenRegular binds the type check to the file actually opened, even if an
// editor replaces a path component between Lstat and OpenFile.
func OpenRegular(root *os.Root, name string) (*os.File, error) {
	before, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !before.Mode().IsRegular() {
		return nil, ErrNotRegular
	}
	file, err := root.OpenFile(name, readFlags, 0)
	if err != nil {
		return nil, err
	}
	opened, err := file.Stat()
	if err == nil && (!opened.Mode().IsRegular() || !os.SameFile(before, opened)) {
		err = ErrNotRegular
	}
	if err != nil {
		file.Close()
		return nil, err
	}
	return file, nil
}
