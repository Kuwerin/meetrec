package cli

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"meetrec/internal/ml"
	"meetrec/internal/summary"
)

func TestFixturesMergeAndMockSummary(t *testing.T) {
	root := repoRoot(t)
	dest := t.TempDir()
	for _, name := range []string{"transcription.json", "diarization_mps.json", "tracks.json"} {
		raw, err := os.ReadFile(filepath.Join(root, "testdata", "merge", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dest, name), raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := (ml.Runner{Root: root}).Merge(context.Background(), dest); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dest, "transcript.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(md)
	if !strings.Contains(text, "ME:") || !strings.Contains(text, "SPEAKER_") {
		t.Fatalf("транскрипт: %s", text)
	}
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		if !regexp.MustCompile(`^\[\d{2}:\d{2}:\d{2}\] `).MatchString(line) {
			t.Fatalf("строка без таймкода: %s", line)
		}
	}
	doc := summary.Document{Summary: summary.Body{Summary: "Краткое содержание проверки склейки."}}
	if err := summary.Write(dest, doc); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(dest, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "Краткое содержание") {
		t.Fatalf("summary.md: %s", out)
	}
}
