//go:build !unix

package checkout

import "os"

const readFlags = os.O_RDONLY
