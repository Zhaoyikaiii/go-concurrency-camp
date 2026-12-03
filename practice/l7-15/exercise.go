// L7-15 同一个键只计算一次
package exercise

type Group struct{}

func (g *Group) Do(key string, compute func() (int, error)) (int, error) {
	panic("TODO: Do")
}
