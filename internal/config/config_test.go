package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadRedactsSecrets(t *testing.T) {
	dir := t.TempDir()
	secret := "super-secret-value-should-not-leak"
	hf := "hf-secret-value-should-not-leak"
	body := "data_dir: " + filepath.Join(dir, "data") + "\n" +
		"deepseek:\n  model: test-model\n  base_url: https://example.test/v1\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	env := "DEEPSEEK_API_KEY=" + secret + "\nHF_TOKEN=" + hf + "\n"
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("HF_TOKEN", "")

	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.DeepSeekAPIKey() != secret || cfg.HFToken() != hf {
		t.Fatal("ключи не прочитаны")
	}
	text := cfg.String()
	if strings.Contains(text, secret) || strings.Contains(text, hf) {
		t.Fatalf("вывод загрузчика содержит секрет: %s", text)
	}
	if !strings.Contains(text, "DEEPSEEK_API_KEY=задан") || !strings.Contains(text, "HF_TOKEN=задан") {
		t.Fatalf("статус ключей: %s", text)
	}
	if cfg.Model != "test-model" || cfg.BaseURL != "https://example.test/v1" {
		t.Fatalf("config: %#v", cfg)
	}
}

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("DEEPSEEK_API_KEY", "")
	t.Setenv("HF_TOKEN", "")
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Model != defaultModel || cfg.BaseURL != defaultBaseURL {
		t.Fatalf("defaults: %#v", cfg)
	}
	if !strings.Contains(cfg.String(), "не задан") {
		t.Fatalf("пустые ключи: %s", cfg.String())
	}
}
