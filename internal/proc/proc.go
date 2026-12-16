package proc

import (
	"context"
	"fmt"
	"os/exec"
	"syscall"
	"time"
)

// Command starts a process in its own group so cancellation can signal the
// whole group, including grandchildren.
func Command(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}
		return syscall.Kill(-cmd.Process.Pid, syscall.SIGINT)
	}
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

func Run(ctx context.Context, name string, args ...string) ([]byte, []byte, error) {
	cmd := Command(ctx, name, args...)
	stdout, err := cmd.Output()
	var stderr []byte
	if exit, ok := err.(*exec.ExitError); ok {
		stderr = exit.Stderr
	}
	if err != nil {
		return stdout, stderr, fmt.Errorf("%s: %w", name, err)
	}
	return stdout, nil, nil
}
