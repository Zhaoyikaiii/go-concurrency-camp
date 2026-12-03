// L7-12 获取有序新闻并缓存
package exercise

import "time"

type News struct{}

func (s *News) Top(ids []int, n int, now time.Time, ttl time.Duration, fetch func(int) string) []string {
	panic("TODO: Top")
}
