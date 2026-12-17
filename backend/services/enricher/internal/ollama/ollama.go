package ollama

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"StackStats/services/enricher/internal/topic"
)

type Client struct {
	base  string
	model string
	http  *http.Client
}

func New(base, model string) *Client {
	base = strings.TrimRight(base, "/")
	return &Client{
		base:  base,
		model: model,
		http:  &http.Client{Timeout: 3 * time.Minute},
	}
}

const labelPrompt = `Classify this programming question as one JSON object.
topic is one to three words.
intent is exactly one of these words: bug, how-to, comparison, concept, design. Write that one word, not the list.
tone is exactly one of these words: neutral, frustrated, confused, urgent. It describes the wording, not the person.
has_error is true only when the text contains a concrete error message or stack trace.`

var labelSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"topic":     map[string]any{"type": "string"},
		"intent":    map[string]any{"type": "string", "enum": []string{"bug", "how-to", "comparison", "concept", "design"}},
		"tone":      map[string]any{"type": "string", "enum": []string{"neutral", "frustrated", "confused", "urgent"}},
		"has_error": map[string]any{"type": "boolean"},
	},
	"required": []string{"topic", "intent", "tone", "has_error"},
}

func (c *Client) Label(ctx context.Context, text string) (topic.Fields, error) {
	content, err := c.chat(ctx, []map[string]string{
		{"role": "system", "content": labelPrompt},
		{"role": "user", "content": text},
	})
	if err != nil {
		return topic.Fields{}, err
	}
	fields, parseErr := topic.Parse(content)
	if parseErr == nil {
		return fields, nil
	}
	content, err = c.chat(ctx, []map[string]string{
		{"role": "system", "content": labelPrompt},
		{"role": "user", "content": text},
		{"role": "assistant", "content": content},
		{"role": "user", "content": "Reply again with one JSON object. intent and tone must each be a single allowed word."},
	})
	if err != nil {
		return topic.Fields{}, parseErr
	}
	return topic.Parse(content)
}

func (c *Client) chat(ctx context.Context, messages []map[string]string) (string, error) {
	body, err := json.Marshal(map[string]any{
		"model":    c.model,
		"stream":   false,
		"format":   labelSchema,
		"messages": messages,
		"options":  map[string]any{"temperature": 0},
	})
	if err != nil {
		return "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ollama status %d", resp.StatusCode)
	}
	var parsed struct {
		Message struct {
			Content string `json:"content"`
		} `json:"message"`
		Error string `json:"error"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return "", err
	}
	if parsed.Error != "" {
		return "", fmt.Errorf("ollama: %s", parsed.Error)
	}
	return parsed.Message.Content, nil
}
