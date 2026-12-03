//go:build unix

package checkout

import "syscall"

// Opening must not block if a FIFO replaces the file after Lstat.
const readFlags = syscall.O_RDONLY | syscall.O_NONBLOCK
