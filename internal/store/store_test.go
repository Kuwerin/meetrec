package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateDistinctIDsLeaveSourceUntouched(t *testing.T) {
	data := t.TempDir()
	source := filepath.Join(t.TempDir(), "meeting name.mp4")
	payload := []byte("original-bytes")
	if err := os.WriteFile(source, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	first, err := Create(data, source)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Create(data, source)
	if err != nil {
		t.Fatal(err)
	}
	if first.ID == second.ID {
		t.Fatalf("идентификаторы совпали: %s", first.ID)
	}
	after, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("исходный файл изменён")
	}
	for _, rec := range []Recording{first, second} {
		raw, err := os.ReadFile(filepath.Join(rec.Dir, "source.path"))
		if err != nil {
			t.Fatal(err)
		}
		abs, _ := filepath.Abs(source)
		if string(raw) != abs+"\n" {
			t.Fatalf("source.path: %q", raw)
		}
		matches, _ := filepath.Glob(filepath.Join(rec.Dir, "*.mp4"))
		if len(matches) != 0 {
			t.Fatal("видео скопировано в каталог записи")
		}
	}
}

func TestPruneKeepsOnlyMarkdown(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"microphone.wav", "transcript.json", "source.path", "transcript.md", "summary.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Prune(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].Name() != "summary.md" || entries[1].Name() != "transcript.md" {
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("остались %v", names)
	}
}
