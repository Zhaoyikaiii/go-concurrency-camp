// L5-08 切片并发 append 丢了什么
package exercise

// 待诊断片段。共享切片有空余容量时，两个同时执行下面操作的 worker 会修改什么？
//
//	items = append(items, id)

func AppendAll(n int) []int {
	panic("TODO: AppendAll")
}
