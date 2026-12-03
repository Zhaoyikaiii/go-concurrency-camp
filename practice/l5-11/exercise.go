// L5-11 无缓冲握手保证了哪次写
package exercise

// 待诊断片段。一个 goroutine 执行第一行，另一个执行第二行。read 能看见哪次写？
//
//	ready <- struct{}{}; write()
//	<-ready; read()

func Publish(write, read func()) {
	panic("TODO: Publish")
}
