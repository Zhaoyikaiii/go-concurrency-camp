// L1-05 关闭之后还能读到什么
package exercise

type Reading struct {
	Value int
	OK    bool
}

func ReadTwo(in <-chan int) [2]Reading {
	panic("TODO: ReadTwo")
}
