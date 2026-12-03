// L7-27 容错键值服务
package exercise

type Machine struct{}

func (m *Machine) Append(client string, seq int, suffix string) string {
	panic("TODO: Append")
}

func (m *Machine) Read() string {
	panic("TODO: Read")
}
