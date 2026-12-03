// L5-12 双重检查能否发布完整对象
package exercise

// 待诊断片段。首个调用者成功更新标记后暂时停住，另一个 Do 此时能观察到什么？
//
//	if started.CompareAndSwap(false, true) {
//	    initialize()
//	}

type Once struct{}

func (o *Once) Do(f func()) {
	panic("TODO: Do")
}
