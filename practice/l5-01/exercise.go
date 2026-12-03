// L5-01 循环变量属于哪一次迭代
package exercise

// 待诊断片段。如果把循环变量声明在外面，下面的 goroutine 会记录哪个 i？
//
//	var i int
//	for i = 0; i < n; i++ {
//	    go func() { <-start; record(i) }()
//	}
//	close(start)

func Capture(n int) []int {
	panic("TODO: Capture")
}
