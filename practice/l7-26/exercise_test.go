package exercise

import (
	"testing"
	"testing/synctest"

	"concurrency.camp/practice/internal/check"
)

func TestSnapshotAndReboot(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var l Log
		l.Append(Entry{1, "a"})
		l.Append(Entry{2, "b"})
		l.Append(Entry{3, "c"})
		check.True(t, l.Snapshot(2, "state-at-b"), "压缩合法索引失败")
		check.True(t, !l.Snapshot(1, "old") && !l.Snapshot(9, "future"), "旧索引或越界不应成功")
		img := l.Image()
		check.Equal(t, img, Image{2, 2, "state-at-b", []Entry{{3, "c"}}})
		restored := Restore(img)
		img.Tail[0].Value = "changed"
		restored.Append(Entry{3, "d"})
		check.Equal(t, restored.Image(), Image{2, 2, "state-at-b", []Entry{{3, "c"}, {3, "d"}}})
		check.Equal(t, l.Image().Tail, []Entry{{3, "c"}})
	})
}
