// L4-09 把取消传到请求的最深处
package exercise

import (
	"context"
	"net/http"
)

func Handler(store func(context.Context) (string, error)) http.Handler {
	panic("TODO: Handler")
}
