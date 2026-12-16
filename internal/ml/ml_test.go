package ml

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiarizeFallsBackToCPUWithoutNetworkURL(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "args.log")
	script := filepath.Join(t.TempDir(), "stub.sh")
	body := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> " + shellQuote(logPath) + "\ncase \"$*\" in\n  *--device\\ mps*) exit 1 ;;\n  *--device\\ cpu*) exit 0 ;;\nesac\nexit 0\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	runner := Runner{
		Root: t.TempDir(),
		Command: func(ctx context.Context, name string, args ...string) *exec.Cmd {
			all := append([]string{name}, args...)
			return exec.CommandContext(ctx, script, all...)
		},
	}
	if err := runner.Diarize(context.Background(), filepath.Join(t.TempDir(), "fix")); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	text := string(raw)
	if strings.Contains(text, "http://") || strings.Contains(text, "https://") {
		t.Fatalf("в команде есть URL: %s", text)
	}
	mps := strings.Index(text, "--device mps")
	cpu := strings.Index(text, "--device cpu")
	if mps < 0 || cpu < 0 || cpu < mps {
		t.Fatalf("порядок устройств: %s", text)
	}
	if strings.Count(text, "--device cpu") != 1 {
		t.Fatalf("cpu вызван не один раз: %s", text)
	}
}

func TestDiarizeSkipsCPUWhenMPSSucceeds(t *testing.T) {
	var calls []string
	runner := Runner{
		Root: t.TempDir(),
		Command: func(ctx context.Context, name string, args ...string) *exec.Cmd {
			calls = append(calls, strings.Join(args, " "))
			return exec.CommandContext(ctx, "true")
		},
	}
	if err := runner.Diarize(context.Background(), "fix"); err != nil {
		t.Fatal(err)
	}
	if len(calls) != 1 || !strings.Contains(calls[0], "--device mps") {
		t.Fatalf("вызовы: %v", calls)
	}
}

func shellQuote(path string) string {
	return "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
}
