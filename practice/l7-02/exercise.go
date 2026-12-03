// L7-02 并发文件服务
package exercise

import "io/fs"

type Session struct{}

func NewSession(tree fs.FS) *Session {
	panic("TODO: NewSession")
}

func (s *Session) CD(subdir string) error {
	panic("TODO: CD")
}

func (s *Session) Get(name string) ([]byte, error) {
	panic("TODO: Get")
}

func (s *Session) Close() {
	panic("TODO: Close")
}
