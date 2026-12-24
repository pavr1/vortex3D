package be

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Minimal client for the Claude Messages API using only net/http (no SDK, no new dependency).
// Format checked against the official docs on 2026-12-24: POST /v1/messages, headers x-api-key and
// anthropic-version, tools with input_schema, stop_reason "tool_use", tool_result blocks first in the
// following user message, assistant content sent back unchanged.

// Block is one content block. Blocks received from the model keep their raw JSON so that they can be sent
// back unchanged (required for tool_use and, if enabled, thinking blocks).
type Block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text,omitempty"`
	ID        string          `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Input     json.RawMessage `json:"input,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Content   string          `json:"content,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
	raw       json.RawMessage
}

func (b Block) MarshalJSON() ([]byte, error) {
	if len(b.raw) > 0 {
		return b.raw, nil
	}
	type plain Block
	return json.Marshal(plain(b))
}

func (b *Block) UnmarshalJSON(data []byte) error {
	type plain Block
	var p plain
	if err := json.Unmarshal(data, &p); err != nil {
		return err
	}
	*b = Block(p)
	b.raw = append(json.RawMessage(nil), data...)
	return nil
}

type Message struct {
	Role    string  `json:"role"`
	Content []Block `json:"content"`
}

// ToolDef is a tool as the API expects it.
type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"input_schema"`
}

type LLMRequest struct {
	Model       string
	System      string
	Messages    []Message
	Tools       []ToolDef
	MaxTokens   int
	NoMoreTools bool // tool_choice none: the model must answer with text
}

type Usage struct {
	InputTokens  int `json:"input_tokens"`
	OutputTokens int `json:"output_tokens"`
}

type LLMResponse struct {
	Content    []Block `json:"content"`
	StopReason string  `json:"stop_reason"`
	Usage      Usage   `json:"usage"`
}

// LLM is the model behind the agent. Tests inject a fake; production uses AnthropicClient.
type LLM interface {
	Complete(ctx context.Context, req LLMRequest) (LLMResponse, error)
}

// ErrNoAPIKey means the chat is not configured (ANTHROPIC_API_KEY is not set).
var ErrNoAPIKey = errors.New("chat not available: ANTHROPIC_API_KEY is not set")

type AnthropicClient struct {
	APIKey   string
	BaseURL  string // default https://api.anthropic.com
	Version  string // anthropic-version header, default 2026-10-21
	Thinking string // "disabled" (default), "adaptive" or "omit"
	Effort   string // output_config.effort; empty = model default
	HTTP     *http.Client
}

// NewAnthropicClient reads nothing from the environment: the caller passes the key (taken from ANTHROPIC_API_KEY).
func NewAnthropicClient(key string) *AnthropicClient {
	return &AnthropicClient{APIKey: key, BaseURL: "https://api.anthropic.com", Version: "2026-10-21",
		Thinking: "disabled", Effort: "medium", HTTP: &http.Client{Timeout: 25 * time.Second}}
}

func (c *AnthropicClient) Complete(ctx context.Context, r LLMRequest) (LLMResponse, error) {
	var out LLMResponse
	if c.APIKey == "" {
		return out, ErrNoAPIKey
	}
	body := map[string]any{
		"model":      r.Model,
		"max_tokens": r.MaxTokens,
		"system":     []map[string]any{{"type": "text", "text": r.System, "cache_control": map[string]string{"type": "ephemeral"}}},
		"messages":   r.Messages,
	}
	if len(r.Tools) > 0 {
		body["tools"] = r.Tools
	}
	if r.NoMoreTools {
		body["tool_choice"] = map[string]string{"type": "none"}
	}
	switch c.Thinking {
	case "disabled":
		body["thinking"] = map[string]string{"type": "disabled"}
	case "adaptive":
		body["thinking"] = map[string]string{"type": "adaptive"}
	}
	if c.Effort != "" {
		body["output_config"] = map[string]string{"effort": c.Effort}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return out, err
	}
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 25 * time.Second}
	}
	base := strings.TrimRight(c.BaseURL, "/")
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", base+"/v1/messages", bytes.NewReader(payload))
		if err != nil {
			return out, err
		}
		req.Header.Set("x-api-key", c.APIKey)
		req.Header.Set("anthropic-version", c.Version)
		req.Header.Set("content-type", "application/json")
		resp, err := hc.Do(req)
		if err != nil {
			lastErr = fmt.Errorf("claude request failed: %w", err)
		} else {
			data, rerr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
			resp.Body.Close()
			if rerr != nil {
				lastErr = rerr
			} else if resp.StatusCode == 200 {
				if err := json.Unmarshal(data, &out); err != nil {
					return out, fmt.Errorf("claude response: %w", err)
				}
				return out, nil
			} else {
				lastErr = apiError(resp.StatusCode, data)
				if !retryable(resp.StatusCode) {
					return out, lastErr
				}
			}
		}
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case <-time.After(800 * time.Millisecond):
		}
	}
	return out, lastErr
}

func retryable(code int) bool {
	return code == 429 || code == 500 || code == 502 || code == 503 || code == 529
}

// APIError is a non-200 answer from Claude. The message never includes the request (no customer text).
type APIError struct {
	Status  int
	Message string
}

func (e *APIError) Error() string { return fmt.Sprintf("claude api %d: %s", e.Status, e.Message) }

func apiError(status int, data []byte) error {
	var e struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(data, &e)
	m := e.Error.Message
	if len(m) > 200 {
		m = m[:200]
	}
	return &APIError{Status: status, Message: m}
}
