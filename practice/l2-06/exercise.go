// L2-06 使用 sync.Map 的零值
package exercise

type Registry struct{}

func (r *Registry) Put(key string, v int) {
	panic("TODO: Put")
}

func (r *Registry) Get(key string) (int, bool) {
	panic("TODO: Get")
}

func (r *Registry) Delete(key string) {
	panic("TODO: Delete")
}
