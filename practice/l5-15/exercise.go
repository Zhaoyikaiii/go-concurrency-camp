// L5-15 识别被遗弃的发送者
package exercise

// 待诊断片段。调用方只读取一个结果就返回，其余已算完的 worker 会停在哪里？
//
//	results := make(chan int)
//	for _, work := range tasks { go func() { results <- work() }() }
//	return <-results

func FirstResult(tasks ...func() int) int {
	panic("TODO: FirstResult")
}
