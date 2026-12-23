package tool

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestCommandStarterScopedToContext(t *testing.T) {
	denied := errors.New("launch rejected")
	ctx := WithCommandStarter(t.Context(), func(_ context.Context, cmd *exec.Cmd) error {
		if cmd.Process != nil {
			t.Fatal("process started before callback")
		}
		return denied
	})
	if err := StartCommand(ctx, exec.Command(os.Args[0], "-test.run=^$")); !errors.Is(err, denied) {
		t.Fatalf("got %v", err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	if err := StartCommand(t.Context(), cmd); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
}

func TestCommandStarterToolPaths(t *testing.T) {
	t.Setenv("AGENT_CORE_DISABLE_BACKGROUND_TASKS", "")
	t.Setenv("AGENT_CORE_DISABLE_INTERACTIVE_SHELL", "")
	mgr := newTestManager(t)
	tc := &ToolContext{Tasks: mgr, WorkingDir: t.TempDir()}
	managed := []struct {
		name  string
		tool  CoreTool
		input string
		tc    *ToolContext
	}{
		{"sync", NewBash(), `{"command":"echo hi"}`, nil},
		{"foreground", NewBash(), `{"command":"echo hi"}`, tc},
		{"background", NewBash(), `{"command":"echo hi","run_in_background":true}`, tc},
		{"monitor", NewMonitor(), `{"command":"echo hi"}`, tc},
		{"pty", NewShellOpen(), `{"command":"echo hi"}`, tc},
	}
	for _, test := range managed {
		t.Run(test.name, func(t *testing.T) {
			if test.name == "pty" && !ptySupported() {
				t.Skip("PTY unavailable")
			}
			calls := 0
			ctx := WithCommandStarter(t.Context(), func(_ context.Context, cmd *exec.Cmd) error {
				calls++
				if cmd.Stdout == nil || cmd.Stderr == nil {
					t.Fatal("incomplete command")
				}
				return errors.New("launch rejected")
			})
			res, err := test.tool.Call(ctx, json.RawMessage(test.input), test.tc)
			if calls != 1 || err != nil || !res.IsError || !strings.Contains(res.Flatten(), "launch rejected") {
				t.Fatalf("starter calls=%d, result=%s, err=%v", calls, res.Flatten(), err)
			}
		})
	}
	if got := mgr.List(); len(got) > 0 {
		t.Fatalf("rejected commands registered: %v", got)
	}
}

func TestCommandStarterRipgrep(t *testing.T) {
	calls := 0
	ctx := WithCommandStarter(t.Context(), func(_ context.Context, cmd *exec.Cmd) error {
		calls++
		return errors.New("launch rejected")
	})
	if _, ok := runWithRipgrep(ctx, "unused", ripgrepReq{root: t.TempDir()}, nil); ok || calls != 1 {
		t.Fatalf("ripgrep fallback ok=%v, starter calls=%d", ok, calls)
	}
}

func TestCommandStarterStartsOnce(t *testing.T) {
	calls := 0
	ctx := WithCommandStarter(t.Context(), func(_ context.Context, cmd *exec.Cmd) error {
		calls++
		return cmd.Start()
	})
	result, err := NewBash().Call(ctx, []byte(`{"command":"echo supervised"}`), nil)
	if err != nil || result.IsError || strings.TrimSpace(result.Flatten()) != "supervised" || calls != 1 {
		t.Fatalf("starter calls=%d, output=%q, err=%v", calls, result.Flatten(), err)
	}
}
