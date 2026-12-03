// L6-07 不会无限插队的互斥门
package exercise

type TicketGate struct{}

func NewGate() *TicketGate {
	panic("TODO: NewGate")
}

func (g *TicketGate) Take() int {
	panic("TODO: Take")
}

func (g *TicketGate) Enter(ticket int, f func()) {
	panic("TODO: Enter")
}
