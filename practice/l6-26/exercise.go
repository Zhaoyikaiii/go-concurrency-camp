// L6-26 按阶段颁证
package exercise

type Ceremony struct{}

func NewCeremony() *Ceremony {
	panic("TODO: NewCeremony")
}

func (c *Ceremony) Enter(id int) bool {
	panic("TODO: Enter")
}

func (c *Ceremony) CheckIn(id int) bool {
	panic("TODO: CheckIn")
}

func (c *Ceremony) JudgeIn() bool {
	panic("TODO: JudgeIn")
}

func (c *Ceremony) Confirm() bool {
	panic("TODO: Confirm")
}

func (c *Ceremony) JudgeOut() {
	panic("TODO: JudgeOut")
}

func (c *Ceremony) Leave(id int) bool {
	panic("TODO: Leave")
}
