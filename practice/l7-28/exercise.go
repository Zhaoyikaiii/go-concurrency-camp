// L7-28 并发迁移分片
package exercise

type Shard struct{}

func (s *Shard) Install(epoch int, values map[string]string) bool {
	panic("TODO: Install")
}

func (s *Shard) Put(epoch int, key, value string) bool {
	panic("TODO: Put")
}

func (s *Shard) Get(key string) (string, bool) {
	panic("TODO: Get")
}
