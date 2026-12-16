package cli

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"meetrec/internal/summary"
)

const planted = "УНИКАЛЬНАЯРЕПЛИКА"

func TestDoctorHidesSecretsAndFailsWithoutFFmpeg(t *testing.T) {
	dir := t.TempDir()
	secret := "doctor-secret-value"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("DEEPSEEK_API_KEY="+secret+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("HF_TOKEN", "")
	deps := Deps{
		WorkDir:  dir,
		LookPath: func(name string) (string, error) { return "", os.ErrNotExist },
		MLCheck:  func(context.Context) error { return nil },
	}
	var stdout bytes.Buffer
	code := doctor(context.Background(), &stdout, deps)
	if code == 0 {
		t.Fatal("ожидался ненулевой код")
	}
	text := stdout.String()
	if strings.Contains(text, secret) {
		t.Fatalf("секрет в выводе: %s", text)
	}
	if !strings.Contains(text, "ffmpeg: недоступен") || !strings.Contains(text, "DEEPSEEK_API_KEY: задан") {
		t.Fatalf("вывод doctor: %s", text)
	}
}

func TestProcessNoSummaryAndSummaryFailure(t *testing.T) {
	dir := writeWorkdir(t)
	source := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(source, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	var transcribeCalls int
	var summaryCalls int
	var stdout, stderr bytes.Buffer
	deps := fakeDeps(t, dir, &transcribeCalls, &summaryCalls, &stdout)
	deps.Summarize = func(context.Context, string, string, string, string) (summary.Document, error) {
		summaryCalls++
		return summary.Document{}, os.ErrClosed
	}
	code := Run(context.Background(), []string{"process", source, "--no-summary"}, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("no-summary: %d %s", code, stderr.String())
	}
	if summaryCalls != 0 {
		t.Fatal("summary вызван при --no-summary")
	}
	if !strings.Contains(stdout.String(), "recording_id=") {
		t.Fatal("нет recording_id")
	}
	if strings.Contains(stderr.String(), planted) {
		t.Fatalf("реплика в логе: %s", stderr.String())
	}
	id := strings.TrimPrefix(strings.TrimSpace(stdout.String()), "recording_id=")
	assertNames(t, filepath.Join(dir, "data", "recordings", id), "transcript.md")

	stdout.Reset()
	stderr.Reset()
	transcribeCalls = 0
	code = Run(context.Background(), []string{"process", source}, &stdout, &stderr, deps)
	if code == 0 {
		t.Fatal("ошибка summary должна дать ненулевой код")
	}
	if transcribeCalls != 1 {
		t.Fatalf("транскрибация вызвана %d раз", transcribeCalls)
	}
	if summaryCalls != 1 {
		t.Fatalf("summary вызван %d раз", summaryCalls)
	}
	if strings.Contains(stderr.String(), planted) {
		t.Fatal("реплика в логе после ошибки summary")
	}
	recDir := filepath.Join(dir, "data", "recordings", id)
	if _, err := os.Stat(filepath.Join(recDir, "transcript.md")); err != nil {
		// the second process creates another id; find a transcript
		matches, _ := filepath.Glob(filepath.Join(dir, "data", "recordings", "*", "transcript.md"))
		if len(matches) == 0 {
			t.Fatal(err)
		}
	}
}

func TestSummarizeSkipsML(t *testing.T) {
	dir := writeWorkdir(t)
	rec := filepath.Join(dir, "data", "recordings", "rec1")
	if err := os.MkdirAll(rec, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(rec, "transcript.md"), []byte("[00:00:01] ME: бака\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	var mlCalls int
	var httpCalls int
	deps := Deps{
		WorkDir: dir,
		Transcribe: func(context.Context, string) error {
			mlCalls++
			return nil
		},
		Diarize: func(context.Context, string) error {
			mlCalls++
			return nil
		},
		Merge: func(context.Context, string) error {
			mlCalls++
			return nil
		},
		Summarize: func(context.Context, string, string, string, string) (summary.Document, error) {
			httpCalls++
			return summary.Document{Summary: summary.Body{Summary: "Кратко"}}, nil
		},
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"summarize", "rec1"}, &stdout, &stderr, deps)
	if code != 0 {
		t.Fatalf("summarize: %d %s", code, stderr.String())
	}
	if mlCalls != 0 || httpCalls != 1 {
		t.Fatalf("ml=%d http=%d", mlCalls, httpCalls)
	}
	assertNames(t, rec, "summary.md", "transcript.md")
	stdout.Reset()
	stderr.Reset()
	httpCalls = 0
	code = Run(context.Background(), []string{"summarize", "missing"}, &stdout, &stderr, deps)
	if code == 0 || httpCalls != 0 || mlCalls != 0 {
		t.Fatalf("missing code=%d http=%d ml=%d", code, httpCalls, mlCalls)
	}
}

func TestExtractErrorIsPrinted(t *testing.T) {
	dir := writeWorkdir(t)
	source := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(source, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	reason := "аудиодорожки: 0:без имени, 1:без имени"
	deps := fakeDeps(t, dir, new(int), new(int), &bytes.Buffer{})
	deps.Extract = func(context.Context, string, string) error {
		return fmt.Errorf("%s", reason)
	}
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"process", source, "--no-summary"}, &stdout, &stderr, deps)
	if code == 0 {
		t.Fatal("ожидался ненулевой код")
	}
	text := stderr.String()
	if !strings.Contains(text, reason) {
		t.Fatalf("нет списка дорожек: %s", text)
	}
	if strings.Contains(text, planted) || strings.Contains(text, "secret-key-value") {
		t.Fatalf("лишнее в логе: %s", text)
	}
}

func TestStageErrorsArePrinted(t *testing.T) {
	secret := "deepseek-secret-value"
	hf := "hf-token-secret-value"
	dir := writeWorkdir(t)
	t.Setenv("DEEPSEEK_API_KEY", secret)
	t.Setenv("HF_TOKEN", hf)
	source := filepath.Join(dir, "clip.mp4")
	if err := os.WriteFile(source, []byte("video"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, stage := range []string{"transcribe", "diarize", "merge", "summary"} {
		t.Run(stage, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			deps := fakeDeps(t, dir, new(int), new(int), &stdout)
			boom := fmt.Errorf("этап-сломался %s %s %s", stage, secret, hf)
			switch stage {
			case "transcribe":
				deps.Transcribe = func(context.Context, string) error { return boom }
			case "diarize":
				deps.Diarize = func(context.Context, string) error { return boom }
			case "merge":
				deps.Merge = func(context.Context, string) error { return boom }
			case "summary":
				deps.Summarize = func(context.Context, string, string, string, string) (summary.Document, error) {
					return summary.Document{}, boom
				}
			}
			code := Run(context.Background(), []string{"process", source}, &stdout, &stderr, deps)
			if code == 0 {
				t.Fatal("ожидался ненулевой код")
			}
			text := stderr.String()
			if !strings.Contains(text, "stage="+stage+" status=error") || !strings.Contains(text, "этап-сломался "+stage) {
				t.Fatalf("нет текста ошибки: %s", text)
			}
			if strings.Contains(text, secret) || strings.Contains(text, hf) || strings.Contains(text, planted) {
				t.Fatalf("секрет или реплика в логе: %s", text)
			}
		})
	}
}

func TestReadmeTrackModes(t *testing.T) {
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	for _, part := range []string{
		"Если аудиодорожка одна, метки `ME` нет",
		"Если в файле есть дорожки `Microphone` и `Desktop`",
		"Несколько дорожек без пары `Microphone` и `Desktop` дают ошибку",
		"Расширение файла роли не играет",
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("README без %q", part)
		}
	}
}

func TestFindRootFromNestedAppDir(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "poc"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "poc", "pyproject.toml"), []byte("[project]\nname = \"x\"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "dist", "MeetRec.app", "Contents", "Resources")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := walkForRoot(nested); got != root {
		t.Fatalf("корень: %s", got)
	}
	if got := findRoot(filepath.Join(root, "missing")); got != root {
		t.Fatalf("findRoot: %s", got)
	}
}

func TestReadmeWindowInstall(t *testing.T) {
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(readme)
	for _, part := range []string{
		"Hugging Face token",
		"OpenAI-compatible API key",
		"make app",
		"dist/MeetRec.app",
		"Программы",
	} {
		if !strings.Contains(text, part) {
			t.Fatalf("README без %q", part)
		}
	}
	if strings.Contains(text, "go build -o bin/meetrec") {
		t.Fatal("установка всё ещё требует отдельную сборку CLI")
	}
}

func TestUsageInReadme(t *testing.T) {
	root := repoRoot(t)
	readme, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(strings.TrimSpace(usage), "\n") {
		if !strings.Contains(string(readme), line) {
			t.Fatalf("README не содержит %q", line)
		}
	}
}

func writeWorkdir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	body := "data_dir: " + filepath.Join(dir, "data") + "\ndeepseek:\n  model: test-model\n  base_url: https://example.test\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("HF_TOKEN", "")
	return dir
}

func fakeDeps(t *testing.T, dir string, transcribeCalls, summaryCalls *int, stdout *bytes.Buffer) Deps {
	t.Helper()
	return Deps{
		WorkDir: dir,
		Extract: func(_ context.Context, _, dest string) error {
			return os.WriteFile(filepath.Join(dest, "microphone.wav"), []byte("wav"), 0o644)
		},
		Transcribe: func(ctx context.Context, fixtures string) error {
			if !strings.Contains(stdout.String(), "recording_id=") {
				t.Fatal("id не напечатан до транскрибации")
			}
			*transcribeCalls++
			return nil
		},
		Diarize: func(context.Context, string) error { return nil },
		Merge: func(_ context.Context, fixtures string) error {
			if err := os.WriteFile(filepath.Join(fixtures, "transcript.json"), []byte("{}\n"), 0o644); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(fixtures, "transcript.md"), []byte("[00:00:01] ME: "+planted+"\n"), 0o644)
		},
		Summarize: func(context.Context, string, string, string, string) (summary.Document, error) {
			*summaryCalls++
			return summary.Document{}, nil
		},
	}
}

func assertNames(t *testing.T, dir string, want ...string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != len(want) {
		t.Fatalf("файлы в %s: %d, ожидалось %d", dir, len(entries), len(want))
	}
	for i, name := range want {
		if entries[i].Name() != name {
			t.Fatalf("файл %d: %s, ожидалось %s", i, entries[i].Name(), name)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "poc", "pyproject.toml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("корень репозитория не найден")
		}
		dir = parent
	}
}
