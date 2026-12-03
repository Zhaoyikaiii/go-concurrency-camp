// L6-06 由读者与写者共享资料室
package exercise

type Room struct{}

func (r *Room) Read(f func()) {
	panic("TODO: Read")
}

func (r *Room) Write(f func()) {
	panic("TODO: Write")
}
