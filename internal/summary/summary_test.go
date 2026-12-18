package summary

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSummarizeSendsConfiguredModel(t *testing.T) {
	var got struct {
		Model    string `json:"model"`
		Messages []struct {
			Content string `json:"content"`
		} `json:"messages"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Error(err)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"model": "deepseek-flash",
			"choices": []any{map[string]any{"message": map[string]string{
				"content": `{"summary":"Кратко","speakers":["SPEAKER_01 — имя не слышно"],"decisions":[],"agreements":[],"open_questions":[],"tasks":["бака"],"me_tasks":[]}`,
			}}},
		})
	}))
	defer srv.Close()
	doc, err := (Client{BaseURL: srv.URL, Model: "custom-model", APIKey: "test-key"}).Summarize(context.Background(), "[00:00:01] ME: бака")
	if err != nil {
		t.Fatal(err)
	}
	if got.Model != "custom-model" {
		t.Fatalf("model: %s", got.Model)
	}
	prompt := got.Messages[0].Content
	if !strings.Contains(prompt, "Не заменяй") || !strings.Contains(prompt, "текущего действия") {
		t.Fatal("промпт без ограничений терминов и задач")
	}
	if !strings.Contains(prompt, "следующая реплика другой метки") || !strings.Contains(prompt, "Не выдумывай имена") {
		t.Fatal("промпт не требует ответа следующей репликой")
	}
	dir := t.TempDir()
	if err := Write(dir, doc); err != nil {
		t.Fatal(err)
	}
	md, err := os.ReadFile(filepath.Join(dir, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(md), "Кратко") || !strings.Contains(string(md), "## Задачи ME") || !strings.Contains(string(md), "SPEAKER_01 — имя не слышно") {
		t.Fatalf("summary.md: %s", md)
	}
	if _, err := os.Stat(filepath.Join(dir, "summary.json")); !os.IsNotExist(err) {
		t.Fatal("summary.json не должен записываться")
	}
}

func TestSummarizeHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope secret-key", http.StatusBadGateway)
	}))
	defer srv.Close()
	_, err := (Client{BaseURL: srv.URL, Model: "m", APIKey: "secret-key"}).Summarize(context.Background(), "текст")
	if err == nil {
		t.Fatal("ожидалась ошибка")
	}
	if strings.Contains(err.Error(), "secret-key") {
		t.Fatalf("ошибка содержит ключ: %v", err)
	}
}
