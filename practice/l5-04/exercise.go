// L5-04 读锁重入时遇到写者
package exercise

// 待诊断片段。试着让 callback 调用 Write。执行 callback 时还持有什么？
//
//	mu.RLock()
//	defer mu.RUnlock()
//	callback(value)

type ReadState struct{}

func (s *ReadState) Read(callback func(int)) {
	panic("TODO: Read")
}

func (s *ReadState) Write(n int) {
	panic("TODO: Write")
}
