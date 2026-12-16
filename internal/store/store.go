package store

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

type Recording struct {
	ID     string
	Dir    string
	Source string
}

// Create makes a new recording directory and writes source.path.
// The source file itself is not copied.
func Create(dataDir, sourcePath string) (Recording, error) {
	abs, err := filepath.Abs(sourcePath)
	if err != nil {
		return Recording{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Recording{}, fmt.Errorf("исходный файл: %w", err)
	}
	if info.IsDir() {
		return Recording{}, fmt.Errorf("исходный файл является каталогом")
	}
	base := slug(strings.TrimSuffix(filepath.Base(abs), filepath.Ext(abs)))
	stamp := time.Now().UTC().Format("20060102T150405Z")
	root := filepath.Join(dataDir, "recordings")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return Recording{}, err
	}
	var dir, id string
	for n := 1; n < 1000; n++ {
		id = stamp + "-" + base
		if n > 1 {
			id = fmt.Sprintf("%s-%d", id, n)
		}
		dir = filepath.Join(root, id)
		err := os.Mkdir(dir, 0o755)
		if os.IsExist(err) {
			continue
		}
		if err != nil {
			return Recording{}, err
		}
		break
	}
	if err := os.WriteFile(filepath.Join(dir, "source.path"), []byte(abs+"\n"), 0o644); err != nil {
		return Recording{}, err
	}
	return Recording{ID: id, Dir: dir, Source: abs}, nil
}

// Prune deletes every file in dir except markdown.
func Prune(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() && strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}
		if err := os.RemoveAll(filepath.Join(dir, name)); err != nil {
			return err
		}
	}
	return nil
}

func Open(dataDir, id string) (Recording, error) {
	if id == "" || strings.Contains(id, "/") || strings.Contains(id, "..") {
		return Recording{}, fmt.Errorf("некорректный идентификатор записи")
	}
	dir := filepath.Join(dataDir, "recordings", id)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return Recording{}, fmt.Errorf("запись не найдена: %s", id)
	}
	raw, err := os.ReadFile(filepath.Join(dir, "source.path"))
	if err != nil && !os.IsNotExist(err) {
		return Recording{}, err
	}
	return Recording{ID: id, Dir: dir, Source: strings.TrimSpace(string(raw))}, nil
}

func slug(name string) string {
	var b strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash && b.Len() > 0 {
			b.WriteByte('-')
			lastDash = true
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "recording"
	}
	if len(out) > 40 {
		out = strings.Trim(out[:40], "-")
	}
	return out
}
