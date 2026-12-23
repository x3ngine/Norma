//go:build !windows

package tool

import (
	"context"
	"os"
	"os/exec"
	"syscall"

	"github.com/creack/pty"
)

// startPTY launches cmd attached to a new pseudo-terminal of the given size and
// returns the master file (read output / write input). Unix implementation via
// creack/pty. ptySupported reports platform support.
func startPTY(ctx context.Context, cmd *exec.Cmd, rows, cols int) (*os.File, error) {
	// Retain the PTY session semantics while using the host starter.
	master, slave, err := pty.Open()
	if err != nil {
		return nil, err
	}
	defer slave.Close()
	if err = pty.Setsize(master, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)}); err == nil {
		cmd.Stdin, cmd.Stdout, cmd.Stderr = slave, slave, slave
		cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
		err = StartCommand(ctx, cmd)
	}
	if err != nil {
		master.Close()
		return nil, err
	}
	return master, nil
}

func ptySupported() bool { return true }
