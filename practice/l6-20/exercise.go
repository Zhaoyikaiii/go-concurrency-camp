// L6-20 分组共用容量有限的通道
package exercise

type Passage struct{}

func NewPassage(capacity int) *Passage {
	panic("TODO: NewPassage")
}

func (p *Passage) Use(group int, work func()) {
	panic("TODO: Use")
}
