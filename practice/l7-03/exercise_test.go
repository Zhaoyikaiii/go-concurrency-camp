package exercise

import (
	"strconv"
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestRosterAndDeparture(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var c Chat
		first, ok := c.Join("Bo")
		check.True(t, ok, "首次加入失败")
		check.Equal(t, first, []string{"Bo"})
		second, ok := c.Join("An")
		check.True(t, ok, "第二人加入失败")
		check.Equal(t, second, []string{"An", "Bo"})
		_, ok = c.Join("An")
		check.True(t, !ok, "重名应拒绝")
		line, ok := c.Say("Bo", "hi")
		check.True(t, ok, "在线成员发言失败")
		check.Equal(t, line, "Bo: hi")
		c.Leave("Bo")
		_, ok = c.Say("Bo", "hi")
		check.True(t, !ok, "离线成员仍可发言")
		check.Parallel(8, func(i int) {
			c.Join(strconv.Itoa(i))
			_ = c.Roster()
		})
		check.Equal(t, c.Roster(), []string{"0", "1", "2", "3", "4", "5", "6", "7", "An"})
	})
}
