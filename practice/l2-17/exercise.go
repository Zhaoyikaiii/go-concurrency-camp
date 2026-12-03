// L2-17 尝试等任务组清空
package exercise

type Group struct{}

func (g *Group) Add(n int) {
	panic("TODO: Add")
}

func (g *Group) Done() {
	panic("TODO: Done")
}

func (g *Group) TryWait() bool {
	panic("TODO: TryWait")
}

func (g *Group) Wait() {
	panic("TODO: Wait")
}
