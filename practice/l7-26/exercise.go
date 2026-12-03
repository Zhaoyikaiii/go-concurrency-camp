// L7-26 Raft 的重启与快照
package exercise

type Entry struct {
	Term  int
	Value string
}

type Image struct {
	Index, Term int
	State       string
	Tail        []Entry
}

type Log struct{}

func (l *Log) Append(e Entry) {
	panic("TODO: Append")
}

func (l *Log) Snapshot(index int, state string) bool {
	panic("TODO: Snapshot")
}

func (l *Log) Image() Image {
	panic("TODO: Image")
}

func Restore(image Image) *Log {
	panic("TODO: Restore")
}
