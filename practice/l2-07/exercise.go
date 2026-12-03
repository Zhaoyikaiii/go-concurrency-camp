// L2-07 并发读写的 I/O 用量表
package exercise

import "io"

type Meter struct{}

func NewMeter(w io.Writer) *Meter {
	panic("TODO: NewMeter")
}

func (m *Meter) Write(p []byte) (int, error) {
	panic("TODO: Write")
}

func (m *Meter) Stats() (bytesWritten, calls int) {
	panic("TODO: Stats")
}
