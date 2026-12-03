// L2-13 唤醒所有等待者
package exercise

type Config struct{}

func NewConfig() *Config {
	panic("TODO: NewConfig")
}

func (c *Config) Publish(value string) {
	panic("TODO: Publish")
}

func (c *Config) Wait() string {
	panic("TODO: Wait")
}
