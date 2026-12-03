// L3-14 带错误的数据流
package exercise

type Result struct {
	Value int
	Err   error
}

func Reduce(in <-chan Result) (sum, failures int) {
	panic("TODO: Reduce")
}
