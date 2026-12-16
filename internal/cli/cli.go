package cli

import (
	"context"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"meetrec/internal/config"
	"meetrec/internal/media"
	"meetrec/internal/ml"
	"meetrec/internal/proc"
	"meetrec/internal/store"
	"meetrec/internal/summary"
)

const usage = `meetrec doctor
meetrec process recording.mp4
meetrec process recording.mp4 --no-summary
meetrec summarize <recording-id>
`

type Deps struct {
	WorkDir    string
	Root       string
	LookPath   func(string) (string, error)
	MLCheck    func(ctx context.Context) error
	Extract    func(ctx context.Context, source, dest string) error
	Transcribe func(ctx context.Context, fixtures string) error
	Diarize    func(ctx context.Context, fixtures string) error
	Merge      func(ctx context.Context, fixtures string) error
	Summarize  func(ctx context.Context, model, baseURL, apiKey, transcript string) (summary.Document, error)
}

func RealDeps() Deps {
	cwd, _ := os.Getwd()
	root := findRoot(cwd)
	runner := ml.Runner{Root: root}
	return Deps{
		WorkDir:  cwd,
		Root:     root,
		LookPath: exec.LookPath,
		MLCheck: func(ctx context.Context) error {
			cmd := proc.Command(ctx, "uv", "run", "--project", filepath.Join(root, "poc"), "python", "-c", "import mlx_whisper, pyannote.audio")
			cmd.Stdout = io.Discard
			cmd.Stderr = io.Discard
			return cmd.Run()
		},
		Extract:    media.Extract,
		Transcribe: runner.Transcribe,
		Diarize:    runner.Diarize,
		Merge:      runner.Merge,
		Summarize: func(ctx context.Context, model, baseURL, apiKey, transcript string) (summary.Document, error) {
			return (summary.Client{BaseURL: baseURL, Model: model, APIKey: apiKey}).Summarize(ctx, transcript)
		},
	}
}

func Run(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) int {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		fmt.Fprint(stdout, usage)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	switch args[0] {
	case "doctor":
		return doctor(ctx, stdout, deps)
	case "process":
		return process(ctx, args[1:], stdout, stderr, deps)
	case "summarize":
		if len(args) != 2 {
			fmt.Fprint(stdout, usage)
			return 2
		}
		return summarize(ctx, args[1], stdout, stderr, deps)
	default:
		fmt.Fprint(stdout, usage)
		return 2
	}
}

func doctor(ctx context.Context, stdout io.Writer, deps Deps) int {
	cfg, err := config.Load(deps.WorkDir)
	if err != nil {
		fmt.Fprintf(stdout, "config: ошибка чтения\n")
		return 1
	}
	code := 0
	for _, tool := range []string{"ffmpeg", "ffprobe"} {
		if _, err := deps.LookPath(tool); err != nil {
			fmt.Fprintf(stdout, "%s: недоступен\n", tool)
			code = 1
			continue
		}
		fmt.Fprintf(stdout, "%s: доступен\n", tool)
	}
	if err := deps.MLCheck(ctx); err != nil {
		fmt.Fprintf(stdout, "ml: недоступен\n")
		code = 1
	} else {
		fmt.Fprintf(stdout, "ml: доступен\n")
	}
	fmt.Fprintf(stdout, "DEEPSEEK_API_KEY: %s\n", mark(cfg.DeepSeekAPIKey()))
	fmt.Fprintf(stdout, "HF_TOKEN: %s\n", mark(cfg.HFToken()))
	return code
}

func mark(value string) string {
	if strings.TrimSpace(value) == "" {
		return "не задан"
	}
	return "задан"
}

func process(ctx context.Context, args []string, stdout, stderr io.Writer, deps Deps) int {
	noSummary := false
	var file string
	for _, arg := range args {
		switch arg {
		case "--no-summary":
			noSummary = true
		case "-h", "--help":
			fmt.Fprint(stdout, usage)
			return 0
		default:
			if strings.HasPrefix(arg, "-") || file != "" {
				fmt.Fprint(stdout, usage)
				return 2
			}
			file = arg
		}
	}
	if file == "" {
		fmt.Fprint(stdout, usage)
		return 2
	}
	info, err := os.Stat(file)
	if err != nil || info.IsDir() {
		fmt.Fprintf(stderr, "stage=check status=error\n")
		return 1
	}
	before, err := fileDigest(file)
	if err != nil {
		fmt.Fprintf(stderr, "stage=check status=error\n")
		return 1
	}
	cfg, err := config.Load(deps.WorkDir)
	if err != nil {
		fmt.Fprintf(stderr, "stage=config status=error\n")
		return 1
	}
	rec, err := store.Create(cfg.DataDir, file)
	if err != nil {
		fmt.Fprintf(stderr, "stage=store status=error\n")
		return 1
	}
	fmt.Fprintf(stdout, "recording_id=%s\n", rec.ID)
	logStage := func(name string) {
		fmt.Fprintf(stderr, "stage=%s dir=%s\n", name, rec.Dir)
	}
	logStage("extract")
	if err := deps.Extract(ctx, rec.Source, rec.Dir); err != nil {
		reportError(stderr, "extract", err, cfg)
		return 1
	}
	logStage("transcribe")
	if err := deps.Transcribe(ctx, rec.Dir); err != nil {
		reportError(stderr, "transcribe", err, cfg)
		return 1
	}
	logStage("diarize")
	if err := deps.Diarize(ctx, rec.Dir); err != nil {
		reportError(stderr, "diarize", err, cfg)
		return 1
	}
	logStage("merge")
	if err := deps.Merge(ctx, rec.Dir); err != nil {
		reportError(stderr, "merge", err, cfg)
		return 1
	}
	if err := store.Prune(rec.Dir); err != nil {
		reportError(stderr, "merge", err, cfg)
		return 1
	}
	after, err := fileDigest(file)
	if err != nil || after != before {
		fmt.Fprintf(stderr, "stage=check status=error\n")
		return 1
	}
	if noSummary {
		return 0
	}
	return writeSummary(ctx, cfg, rec, stdout, stderr, deps)
}

func summarize(ctx context.Context, id string, stdout, stderr io.Writer, deps Deps) int {
	cfg, err := config.Load(deps.WorkDir)
	if err != nil {
		fmt.Fprintf(stderr, "stage=config status=error\n")
		return 1
	}
	rec, err := store.Open(cfg.DataDir, id)
	if err != nil {
		fmt.Fprintf(stderr, "stage=summary status=error\n")
		return 1
	}
	return writeSummary(ctx, cfg, rec, stdout, stderr, deps)
}

func writeSummary(ctx context.Context, cfg config.Config, rec store.Recording, stdout, stderr io.Writer, deps Deps) int {
	transcript, err := os.ReadFile(filepath.Join(rec.Dir, "transcript.md"))
	if err != nil {
		reportError(stderr, "summary", err, cfg)
		return 1
	}
	fmt.Fprintf(stderr, "stage=summary dir=%s\n", rec.Dir)
	doc, err := deps.Summarize(ctx, cfg.Model, cfg.BaseURL, cfg.DeepSeekAPIKey(), string(transcript))
	if err != nil {
		reportError(stderr, "summary", err, cfg)
		return 1
	}
	if err := summary.Write(rec.Dir, doc); err != nil {
		reportError(stderr, "summary", err, cfg)
		return 1
	}
	if err := store.Prune(rec.Dir); err != nil {
		reportError(stderr, "summary", err, cfg)
		return 1
	}
	fmt.Fprintf(stdout, "summary=%s\n", filepath.Join(rec.Dir, "summary.md"))
	return 0
}

func reportError(stderr io.Writer, stage string, err error, cfg config.Config) {
	fmt.Fprintf(stderr, "stage=%s status=error %s\n", stage, redactSecrets(err.Error(), cfg.DeepSeekAPIKey(), cfg.HFToken()))
}

func redactSecrets(text string, secrets ...string) string {
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret == "" {
			continue
		}
		text = strings.ReplaceAll(text, secret, "скрыто")
	}
	return text
}

func fileDigest(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := fnv.New64a()
	n, err := io.Copy(hash, file)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d:%x", n, hash.Sum64()), nil
}

func findRoot(start string) string {
	if root := walkForRoot(start); root != "" {
		return root
	}
	if exe, err := os.Executable(); err == nil {
		if resolved, err := filepath.EvalSymlinks(exe); err == nil {
			exe = resolved
		}
		if root := walkForRoot(filepath.Dir(exe)); root != "" {
			return root
		}
	}
	return start
}

func walkForRoot(start string) string {
	dir := start
	for {
		if _, err := os.Stat(filepath.Join(dir, "poc", "pyproject.toml")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}
