package media

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractNamedTracks(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Fatal("ffmpeg не найден")
	}
	dir := t.TempDir()
	source := writeAudio(t, dir, "sample.mkv", []string{"Microphone", "Desktop", "Mixed"})
	dest := filepath.Join(dir, "out")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Extract(context.Background(), source, dest); err != nil {
		t.Fatal(err)
	}
	doc := readManifest(t, dest)
	if doc.Mode != "split" || doc.SourceCopied {
		t.Fatalf("mode=%s copied=%v", doc.Mode, doc.SourceCopied)
	}
	if _, ok := doc.Tracks["Mixed"]; ok || len(doc.Tracks) != 2 {
		t.Fatalf("лишние дорожки: %+v", doc.Tracks)
	}
	for _, name := range []string{"Microphone", "Desktop"} {
		track, ok := doc.Tracks[name]
		if !ok || track.Name != name || track.StartTime == "" {
			t.Fatalf("%s: %+v", name, track)
		}
		info, err := os.Stat(track.Wav)
		if err != nil || info.Size() == 0 {
			t.Fatalf("wav %s: %v", track.Wav, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dest, "mixed.wav")); !os.IsNotExist(err) {
		t.Fatal("третья дорожка извлечена")
	}
}

func TestExtractSingleUnnamedTrack(t *testing.T) {
	dir := t.TempDir()
	source := writeAudio(t, dir, "one.mkv", []string{""})
	dest := filepath.Join(dir, "out")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Extract(context.Background(), source, dest); err != nil {
		t.Fatal(err)
	}
	doc := readManifest(t, dest)
	if doc.Mode != "single" {
		t.Fatalf("mode=%s", doc.Mode)
	}
	track, ok := doc.Tracks["Single"]
	if !ok || !strings.HasSuffix(track.Wav, "single.wav") {
		t.Fatalf("Single: %+v", track)
	}
	if _, err := os.Stat(filepath.Join(dest, "microphone.wav")); !os.IsNotExist(err) {
		t.Fatal("microphone.wav создан")
	}
	info, err := os.Stat(track.Wav)
	if err != nil || info.Size() == 0 {
		t.Fatal(err)
	}
}

func TestExtractRejectsAmbiguousAudio(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out")
	if err := os.Mkdir(dest, 0o755); err != nil {
		t.Fatal(err)
	}
	two := writeAudio(t, dir, "two.mkv", []string{"", ""})
	err := Extract(context.Background(), two, dest)
	if err == nil || !containsAll(err.Error(), "0:", "1:", "без имени") {
		t.Fatalf("две дорожки: %v", err)
	}
	if matches, _ := filepath.Glob(filepath.Join(dest, "*.wav")); len(matches) != 0 {
		t.Fatalf("wav до ошибки: %v", matches)
	}
	silent := writeVideo(t, dir, "silent.mkv")
	err = Extract(context.Background(), silent, dest)
	if err == nil || !containsAll(err.Error(), "аудиодорожек нет") {
		t.Fatalf("без аудио: %v", err)
	}
}

func writeAudio(t *testing.T, dir, name string, trackNames []string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	args := []string{"-y", "-hide_banner", "-loglevel", "error"}
	for range trackNames {
		args = append(args, "-f", "lavfi", "-i", "anullsrc=channel_layout=stereo:sample_rate=48000")
	}
	args = append(args, "-t", "0.2")
	for i := range trackNames {
		args = append(args, "-map", fmt.Sprintf("%d:a", i))
	}
	args = append(args, "-c:a", "pcm_s16le")
	for i, trackName := range trackNames {
		if trackName == "" {
			continue
		}
		args = append(args, fmt.Sprintf("-metadata:s:%d", i), "name="+trackName)
	}
	args = append(args, path)
	cmd := exec.Command("ffmpeg", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("синтетический контейнер: %v %s", err, out)
	}
	return path
}

func writeVideo(t *testing.T, dir, name string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	cmd := exec.Command("ffmpeg",
		"-y", "-hide_banner", "-loglevel", "error",
		"-f", "lavfi", "-i", "color=c=black:s=16x16:r=1",
		"-t", "0.2", "-c:v", "mpeg4", path,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("видео без аудио: %v %s", err, out)
	}
	return path
}

func readManifest(t *testing.T, dest string) struct {
	SourceCopied bool   `json:"source_copied"`
	Mode         string `json:"mode"`
	Tracks       map[string]struct {
		Name      string `json:"name"`
		StartTime string `json:"start_time"`
		Wav       string `json:"wav"`
	} `json:"tracks"`
} {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(dest, "tracks.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		SourceCopied bool   `json:"source_copied"`
		Mode         string `json:"mode"`
		Tracks       map[string]struct {
			Name      string `json:"name"`
			StartTime string `json:"start_time"`
			Wav       string `json:"wav"`
		} `json:"tracks"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func containsAll(text string, parts ...string) bool {
	for _, part := range parts {
		if !strings.Contains(text, part) {
			return false
		}
	}
	return true
}
