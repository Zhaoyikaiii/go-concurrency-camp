// L5-10 两个工人领到同一编号
package exercise

// 待诊断片段。两个调用者分别执行下面的原子操作，返回值一定不同吗？
//
//	old := next.Load()
//	next.Store(old + 1)
//	return old + 1

type Allocator struct{}

func (a *Allocator) Next() int {
	panic("TODO: Next")
}
