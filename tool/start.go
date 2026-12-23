package tool

import (
	"context"
	"os/exec"
)

type startKey struct{}

// WithCommandStarter lets a host supervise commands launched by tools and
// stdio MCP clients under ctx. The callback receives the fully configured
// command and must either start it exactly once or return an error without
// leaving a running process. The caller remains responsible for Wait.
// The context passed to the starter describes the invocation. A background
// command can outlive it and is still owned by its session manager.
func WithCommandStarter(ctx context.Context, start func(context.Context, *exec.Cmd) error) context.Context {
	return context.WithValue(ctx, startKey{}, start)
}

// StartCommand calls the starter attached by WithCommandStarter, falling
// back to cmd.Start when no starter is configured.
func StartCommand(ctx context.Context, cmd *exec.Cmd) error {
	if start, ok := ctx.Value(startKey{}).(func(context.Context, *exec.Cmd) error); ok && start != nil {
		return start(ctx, cmd)
	}
	return cmd.Start()
}
