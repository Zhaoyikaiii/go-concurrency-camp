// L7-20 多个机器人共享一个房间
package exercise

type Point struct{ X, Y int }

type Room struct{}

func NewRoom(width, height int) *Room {
	panic("TODO: NewRoom")
}

func (r *Room) Add(name string, p Point) bool {
	panic("TODO: Add")
}

func (r *Room) Move(name string, delta Point) bool {
	panic("TODO: Move")
}

func (r *Room) Position(name string) (Point, bool) {
	panic("TODO: Position")
}
