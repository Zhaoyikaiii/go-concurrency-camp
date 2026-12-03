// L2-19 卡车还有多少货位
package exercise

type Tracker struct{}

func NewTracker(capacity map[string]int) *Tracker {
	panic("TODO: NewTracker")
}

func (t *Tracker) Load(id string, n int) bool {
	panic("TODO: Load")
}

func (t *Tracker) Free(id string) (int, bool) {
	panic("TODO: Free")
}

func (t *Tracker) Close() {
	panic("TODO: Close")
}
