// L5-07 等待组与满队列互等
package exercise

// 待诊断片段。设 n=2、capacity=1。写下第一个不能继续的发送和接收。
//
//	for id := range n {
//	    wg.Go(func() { results <- id })
//	}
//	wg.Wait()
//	close(results)
//	for id := range results { collect(id) }

func CollectWorkers(n, capacity int) []int {
	panic("TODO: CollectWorkers")
}
