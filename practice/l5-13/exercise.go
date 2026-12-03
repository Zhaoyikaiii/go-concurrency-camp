// L5-13 意外共享的错误变量
package exercise

import "io"

// 待诊断片段。两个回调使用同一个外层 err。分别标记 err 的读者和写者。
//
//	var err error
//	for i, w := range writers {
//	    wg.Go(func() { _, err = w.Write(p); result[i] = err })
//	}

func WriteBoth(a, b io.Writer, p []byte) [2]error {
	panic("TODO: WriteBoth")
}
