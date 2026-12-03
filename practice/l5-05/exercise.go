// L5-05 复制已经加锁的结构体
package exercise

// 待诊断片段。按值复制下列句柄后，两个调用者用什么来保护同一个整数？
//
//	type handle struct { mu sync.Mutex; value *int }
//	second := first

type CounterHandle struct{}

func NewHandle() CounterHandle {
	panic("TODO: NewHandle")
}

func (h CounterHandle) Inc() {
	panic("TODO: Inc")
}

func (h CounterHandle) Value() int {
	panic("TODO: Value")
}
