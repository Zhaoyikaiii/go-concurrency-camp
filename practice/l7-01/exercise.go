// L7-01 半关闭的回声连接
package exercise

import "io"

type HalfConn interface {
	io.Reader
	io.Writer
	CloseWrite() error
}

func EchoSession(conn HalfConn, input io.Reader, output io.Writer) error {
	panic("TODO: EchoSession")
}
