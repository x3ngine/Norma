package mcp

import (
	"context"
	"errors"
	"os/exec"
	"testing"

	"github.com/x3ngine/Norma/tool"
)

func TestStdioCommandStarter(t *testing.T) {
	denied := errors.New("launch rejected")
	ctx := tool.WithCommandStarter(t.Context(), func(_ context.Context, cmd *exec.Cmd) error {
		if cmd.Stdin == nil || cmd.Stdout == nil || cmd.Process != nil {
			t.Fatal("unexpected command state")
		}
		return denied
	})
	if _, err := NewStdioClient(ctx, "test", "unused", nil); !errors.Is(err, denied) {
		t.Fatalf("got %v", err)
	}
}
