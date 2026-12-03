package clipboard

import (
	"io"
	"os"

	"github.com/charmbracelet/x/ansi"
)

// Remote reports whether this process is running under SSH.
func Remote() bool {
	return os.Getenv("SSH_CONNECTION") != "" || os.Getenv("SSH_CLIENT") != "" || os.Getenv("SSH_TTY") != ""
}

// WriteTerminal requests a copy from the outer terminal using OSC 52.
// A successful write acknowledges delivery of the request to the terminal stream.
func WriteTerminal(out io.Writer, text string) error {
	seq := ansi.SetSystemClipboard(text)
	switch {
	case os.Getenv("TMUX") != "":
		seq = ansi.TmuxPassthrough(seq)
	case os.Getenv("STY") != "":
		seq = ansi.ScreenPassthrough(seq, 768)
	}
	n, err := io.WriteString(out, seq)
	if err == nil && n < len(seq) {
		return io.ErrShortWrite
	}
	return err
}
