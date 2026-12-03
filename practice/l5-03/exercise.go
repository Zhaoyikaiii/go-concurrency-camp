// L5-03 在调用链里重复加锁
package exercise

// 待诊断片段。逐步跟踪这条调用链，找出第二次 Lock 时谁持有 mu。
//
//	outer := func() { mu.Lock(); defer mu.Unlock(); inner() }
//	inner 里面再次调用 mu.Lock()

type Chain struct{}

func (c *Chain) Run(record func(string)) {
	panic("TODO: Run")
}
