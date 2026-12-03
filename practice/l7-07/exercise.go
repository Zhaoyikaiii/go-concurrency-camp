// L7-07 按根目录持续报告磁盘用量
package exercise

type Progress struct {
	Root  string
	Bytes int
}

func Usage(roots []string, scan func(string, func(int))) <-chan Progress {
	panic("TODO: Usage")
}
