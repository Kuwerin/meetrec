package summary

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const Prompt = `Ты разбираешь транскрипт рабочей встречи.
Ответь одним JSON-объектом со полями:
summary (строка на русском),
speakers (массив строк: метка и имя),
decisions (массив строк),
agreements (массив строк),
open_questions (массив строк),
tasks (массив строк),
me_tasks (массив строк, только задачи участника ME).
Бери только то, что прямо сказано в транскрипте.
Не добавляй факты, ответственных и сроки. Имя спикера, услышанное в обращении, — единственное исключение.
Не заменяй и не расшифровывай технические термины: оставляй их как в транскрипте, даже если слово похоже на оговорку.
Не превращай описание текущего действия в задачу. Задача — только явное поручение или договорённость что-то сделать.
Если ответственный или срок не названы, напиши «не указано».
Если раздел пуст, верни пустой массив.
SPEAKER_01, SPEAKER_02 и дальше — собеседники. ME — пользователь. UNKNOWN — спикер не определён.
Имя ставь только если человека окликнули по имени и следующая реплика другой метки явно отвечает на этот оклик. Тогда запиши в speakers «метка — Имя» для ответившей метки и дальше называй её этим именем. Одной метке — одно имя. Имя бери только из этого обращения. Если ответа следующей репликой нет, имя не ставь. Не выдумывай имена и не принимай технический термин за имя. Если имени не слышно, оставь метку и напиши «имя не слышно». UNKNOWN не переименовывай, даже если эта метка ответила.`

type Body struct {
	Summary       string   `json:"summary"`
	Speakers      []string `json:"speakers"`
	Decisions     []string `json:"decisions"`
	Agreements    []string `json:"agreements"`
	OpenQuestions []string `json:"open_questions"`
	Tasks         []string `json:"tasks"`
	MeTasks       []string `json:"me_tasks"`
}

type Document struct {
	RequestedModel string          `json:"requested_model"`
	Model          string          `json:"model"`
	Summary        Body            `json:"summary"`
	Usage          json.RawMessage `json:"usage,omitempty"`
}

type Client struct {
	BaseURL string
	Model   string
	APIKey  string
	HTTP    *http.Client
}

func (c Client) Summarize(ctx context.Context, transcript string) (Document, error) {
	payload := map[string]any{
		"model":       c.Model,
		"temperature": 0,
		"response_format": map[string]string{
			"type": "json_object",
		},
		"messages": []map[string]string{
			{"role": "system", "content": Prompt},
			{"role": "user", "content": transcript},
		},
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return Document{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return Document{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 120 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return Document{}, fmt.Errorf("deepseek: %w", err)
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Document{}, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		detail := string(respBody)
		if c.APIKey != "" {
			detail = strings.ReplaceAll(detail, c.APIKey, "[redacted]")
		}
		if len(detail) > 500 {
			detail = detail[:500]
		}
		return Document{}, fmt.Errorf("deepseek: HTTP %d: %s", resp.StatusCode, detail)
	}
	var parsed struct {
		Model   string          `json:"model"`
		Usage   json.RawMessage `json:"usage"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return Document{}, fmt.Errorf("deepseek: ответ не разобран")
	}
	if len(parsed.Choices) == 0 {
		return Document{}, fmt.Errorf("deepseek: пустой ответ")
	}
	var body Body
	if err := json.Unmarshal([]byte(parsed.Choices[0].Message.Content), &body); err != nil {
		return Document{}, fmt.Errorf("deepseek: summary не json")
	}
	model := parsed.Model
	if model == "" {
		model = c.Model
	}
	return Document{RequestedModel: c.Model, Model: model, Summary: body, Usage: parsed.Usage}, nil
}

func Write(dir string, doc Document) error {
	var b strings.Builder
	b.WriteString("# Summary\n\n")
	b.WriteString(doc.Summary.Summary)
	b.WriteString("\n\n## Спикеры\n\n")
	writeList(&b, doc.Summary.Speakers)
	b.WriteString("\n## Решения\n\n")
	writeList(&b, doc.Summary.Decisions)
	b.WriteString("\n## Договорённости\n\n")
	writeList(&b, doc.Summary.Agreements)
	b.WriteString("\n## Открытые вопросы\n\n")
	writeList(&b, doc.Summary.OpenQuestions)
	b.WriteString("\n## Задачи\n\n")
	writeList(&b, doc.Summary.Tasks)
	b.WriteString("\n## Задачи ME\n\n")
	writeList(&b, doc.Summary.MeTasks)
	return os.WriteFile(filepath.Join(dir, "summary.md"), []byte(b.String()), 0o644)
}

func writeList(b *strings.Builder, items []string) {
	if len(items) == 0 {
		b.WriteString("нет\n")
		return
	}
	for _, item := range items {
		b.WriteString("- ")
		b.WriteString(item)
		b.WriteByte('\n')
	}
}
