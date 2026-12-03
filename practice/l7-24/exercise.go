// L7-24 版本化键值存储与分布式锁
package exercise

type KV struct{}

func (s *KV) Get(key string) (string, int) {
	panic("TODO: Get")
}

func (s *KV) Put(key, value string, expected int) bool {
	panic("TODO: Put")
}
