// L3-23 只保留最近 N 项的环形缓冲
package exercise

type Ring struct{}

func NewRing(n int) *Ring {
	panic("TODO: NewRing")
}

func (r *Ring) Write(v int) {
	panic("TODO: Write")
}

func (r *Ring) Read() (int, bool) {
	panic("TODO: Read")
}

func (r *Ring) Close() {
	panic("TODO: Close")
}
