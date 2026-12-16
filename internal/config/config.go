package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	defaultModel   = "deepseek-chat"
	defaultBaseURL = "https://api.deepseek.com"
)

type fileConfig struct {
	DataDir  string `yaml:"data_dir"`
	DeepSeek struct {
		Model   string `yaml:"model"`
		BaseURL string `yaml:"base_url"`
	} `yaml:"deepseek"`
}

// Config is the runtime configuration. Secret fields stay unexported so the
// default string form cannot print them.
type Config struct {
	DataDir        string
	Model          string
	BaseURL        string
	deepseekAPIKey string
	hfToken        string
}

func (c Config) DeepSeekAPIKey() string { return c.deepseekAPIKey }

func (c Config) HFToken() string { return c.hfToken }

func (c Config) String() string {
	return fmt.Sprintf(
		"data_dir=%s deepseek.model=%s deepseek.base_url=%s DEEPSEEK_API_KEY=%s HF_TOKEN=%s",
		c.DataDir, c.Model, c.BaseURL, presence(c.deepseekAPIKey), presence(c.hfToken),
	)
}

func presence(value string) string {
	if strings.TrimSpace(value) == "" {
		return "не задан"
	}
	return "задан"
}

// Load reads config.yaml and .env from dir. Existing process environment
// wins over .env. Secret values are not included in errors.
func Load(dir string) (Config, error) {
	env := map[string]string{}
	if err := readEnvFile(filepath.Join(dir, ".env"), env); err != nil {
		return Config{}, err
	}

	fc := fileConfig{}
	path := filepath.Join(dir, "config.yaml")
	if _, err := os.Stat(path); err == nil {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			return Config{}, fmt.Errorf("config.yaml: %w", readErr)
		}
		if yamlErr := yaml.Unmarshal(raw, &fc); yamlErr != nil {
			return Config{}, fmt.Errorf("config.yaml: не разобран")
		}
	} else if !os.IsNotExist(err) {
		return Config{}, fmt.Errorf("config.yaml: %w", err)
	}

	cfg := Config{
		DataDir:        strings.TrimSpace(fc.DataDir),
		Model:          strings.TrimSpace(fc.DeepSeek.Model),
		BaseURL:        strings.TrimRight(strings.TrimSpace(fc.DeepSeek.BaseURL), "/"),
		deepseekAPIKey: firstNonEmpty(os.Getenv("DEEPSEEK_API_KEY"), env["DEEPSEEK_API_KEY"]),
		hfToken:        firstNonEmpty(os.Getenv("HF_TOKEN"), env["HF_TOKEN"]),
	}
	if cfg.DataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, fmt.Errorf("домашний каталог: %w", err)
		}
		cfg.DataDir = filepath.Join(home, ".meetrec")
	}
	if cfg.Model == "" {
		cfg.Model = defaultModel
	}
	if cfg.BaseURL == "" {
		cfg.BaseURL = defaultBaseURL
	}
	return cfg, nil
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func readEnvFile(path string, into map[string]string) error {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf(".env: %w", err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") || !strings.Contains(line, "=") {
			continue
		}
		key, value, _ := strings.Cut(line, "=")
		key = strings.TrimSpace(key)
		key = strings.TrimPrefix(key, "export ")
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 {
			if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
				value = value[1 : len(value)-1]
			}
		}
		if key == "" {
			return fmt.Errorf(".env: пустой ключ на строке %d", lineNo)
		}
		into[key] = value
	}
	if err := scanner.Err(); err != nil {
		return fmt.Errorf(".env: %w", err)
	}
	return nil
}
