// L5-09 只锁写入的 map
package exercise

// 待诊断片段。下面两个操作发生在不同的 goroutine 中。运行 -race 之前，先标出 map 的两个访问点。
//
//	mu.Lock(); seen[k] = true; mu.Unlock()
//	return len(seen)  // 读者

type Registry struct{}

func (r *Registry) Put(k int) {
	panic("TODO: Put")
}

func (r *Registry) Len() int {
	panic("TODO: Len")
}
