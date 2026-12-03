// L6-13 空锅只叫一次厨师
package exercise

type Pot struct{}

func NewPot(size int, refill func()) *Pot {
	panic("TODO: NewPot")
}

func (p *Pot) Take() {
	panic("TODO: Take")
}
