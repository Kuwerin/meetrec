package ml

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"meetrec/internal/proc"
)

// Runner calls the Python scripts in ml/. Command, when set, replaces the
// process start so tests can substitute a stub.
type Runner struct {
	Root    string
	Command func(ctx context.Context, name string, args ...string) *exec.Cmd
	Stderr  io.Writer
}

func (r Runner) Transcribe(ctx context.Context, fixtures string) error {
	return r.run(ctx, r.scriptArgs("transcribe_probe.py", "--fixtures", fixtures))
}

func (r Runner) Diarize(ctx context.Context, fixtures string) error {
	mps := r.scriptArgs("diarize_probe.py", "--fixtures", fixtures, "--device", "mps")
	if err := r.run(ctx, mps); err != nil {
		if ctx.Err() != nil {
			return err
		}
		cpu := r.scriptArgs("diarize_probe.py", "--fixtures", fixtures, "--device", "cpu")
		return r.run(ctx, cpu)
	}
	return nil
}

func (r Runner) Merge(ctx context.Context, fixtures string) error {
	return r.run(ctx, r.scriptArgs("merge_probe.py", "--fixtures", fixtures))
}

func (r Runner) scriptArgs(script string, extra ...string) []string {
	args := []string{
		"uv", "run", "--project", filepath.Join(r.Root, "ml"),
		"python", filepath.Join(r.Root, "ml", script),
	}
	return append(args, extra...)
}

func (r Runner) run(ctx context.Context, args []string) error {
	joined := strings.Join(args, " ")
	if strings.Contains(joined, "https://") || strings.Contains(joined, "http://") {
		return fmt.Errorf("команда ML содержит сетевой URL")
	}
	var cmd *exec.Cmd
	if r.Command != nil {
		cmd = r.Command(ctx, args[0], args[1:]...)
	} else {
		cmd = proc.Command(ctx, args[0], args[1:]...)
	}
	var stderr bytes.Buffer
	cmd.Stdout = io.Discard
	cmd.Stderr = &stderr
	if r.Stderr != nil {
		cmd.Stderr = io.MultiWriter(&stderr, r.Stderr)
	}
	if err := cmd.Run(); err != nil {
		detail := firstLine(stderr.String())
		if detail == "" {
			return fmt.Errorf("%s: %w", filepath.Base(args[4]), err)
		}
		return fmt.Errorf("%s: %s", filepath.Base(args[4]), detail)
	}
	return nil
}

func firstLine(text string) string {
	text = strings.TrimSpace(text)
	if text == "" {
		return ""
	}
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = strings.TrimSpace(text[:i])
	}
	if len(text) > 300 {
		text = text[:300]
	}
	return text
}
