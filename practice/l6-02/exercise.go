// L6-02 可尝试获取的读写锁
package exercise

type TryRW struct{}

func (l *TryRW) TryRead() bool {
	panic("TODO: TryRead")
}

func (l *TryRW) TryWrite() bool {
	panic("TODO: TryWrite")
}

func (l *TryRW) EndRead() {
	panic("TODO: EndRead")
}

func (l *TryRW) EndWrite() {
	panic("TODO: EndWrite")
}
