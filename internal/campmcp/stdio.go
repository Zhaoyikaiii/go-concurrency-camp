package campmcp

import (
	"context"
	"io"

	"concurrency.camp/internal/camp"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type output struct{ io.Writer }

func (output) Close() error { return nil }

func Run(ctx context.Context, catalog camp.Catalog, in io.Reader, out io.Writer) error {
	reader, ok := in.(io.ReadCloser)
	if !ok {
		reader = io.NopCloser(in)
	}
	return NewServer(catalog).Run(ctx, &mcp.IOTransport{Reader: reader, Writer: output{out}, MaxLineLength: 1 << 20})
}
