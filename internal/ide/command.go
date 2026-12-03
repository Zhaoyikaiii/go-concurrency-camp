package ide

import (
	"io"
	"os/exec"
)

type terminalCommand struct{ *exec.Cmd }

func (c terminalCommand) SetStdin(r io.Reader)  { c.Stdin = r }
func (c terminalCommand) SetStdout(w io.Writer) { c.Stdout = w }
func (c terminalCommand) SetStderr(w io.Writer) { c.Stderr = w }

type backgroundCommand func() error

func (c backgroundCommand) Run() error        { return c() }
func (backgroundCommand) SetStdin(io.Reader)  {}
func (backgroundCommand) SetStdout(io.Writer) {}
func (backgroundCommand) SetStderr(io.Writer) {}
