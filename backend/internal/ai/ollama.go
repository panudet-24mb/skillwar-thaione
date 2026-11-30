// Package ai is the ThaiOne assistant: an Ollama client, grounded Thai prompts,
// CCTV context and form-filling tools (FR3).
package ai

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// RequestTimeout bounds one Ollama call, streaming included.
const RequestTimeout = 120 * time.Second

// Message is an Ollama chat message. Images are base64 JPEGs without a data: prefix.
type Message struct {
	Role      string     `json:"role"`
	Content   string     `json:"content"`
	Images    []string   `json:"images,omitempty"`
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
	ToolName  string     `json:"tool_name,omitempty"`
}

// ToolCall is a function call requested by the model.
type ToolCall struct {
	Function struct {
		Name      string         `json:"name"`
		Arguments map[string]any `json:"arguments"`
	} `json:"function"`
}

// Tool describes a function the model may call.
type Tool struct {
	Type     string       `json:"type"`
	Function ToolFunction `json:"function"`
}

// ToolFunction is the JSON-schema description of a tool.
type ToolFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

// LLM streams one chat completion and returns the final assistant message.
// ChatJSON is a short non-streaming call that must answer one JSON object
// (classification and frame assessment).
type LLM interface {
	Chat(ctx context.Context, messages []Message, tools []Tool, onToken func(string) error) (Message, error)
	ChatJSON(ctx context.Context, messages []Message, numPredict int) (string, error)
}

// Ollama talks to a local Ollama server.
type Ollama struct {
	baseURL string
	model   string
	think   *bool
	http    *http.Client
}

// NewOllama builds a client. think is "", "true" or "false"; empty turns
// thinking off for qwen3 models (faster first token, NFR2) and leaves it unset otherwise.
func NewOllama(baseURL, model, think string) *Ollama {
	o := &Ollama{baseURL: strings.TrimRight(baseURL, "/"), model: model, http: &http.Client{Timeout: RequestTimeout}}
	switch {
	case think == "true":
		o.think = boolPtr(true)
	case think == "false", think == "" && strings.HasPrefix(model, "qwen3"):
		o.think = boolPtr(false)
	}
	return o
}

func boolPtr(b bool) *bool { return &b }

// Model returns the configured model name.
func (o *Ollama) Model() string { return o.model }

type chatRequest struct {
	Model     string         `json:"model"`
	Messages  []Message      `json:"messages"`
	Tools     []Tool         `json:"tools,omitempty"`
	Stream    bool           `json:"stream"`
	Format    string         `json:"format,omitempty"`
	Think     *bool          `json:"think,omitempty"`
	KeepAlive string         `json:"keep_alive"`
	Options   map[string]any `json:"options"`
}

type chatChunk struct {
	Message Message `json:"message"`
	Done    bool    `json:"done"`
	Error   string  `json:"error"`
}

// Chat streams /api/chat. Content tokens go to onToken as they arrive.
func (o *Ollama) Chat(ctx context.Context, messages []Message, tools []Tool, onToken func(string) error) (Message, error) {
	body, err := json.Marshal(chatRequest{
		Model: o.model, Messages: messages, Tools: tools, Stream: true, Think: o.think, KeepAlive: "30m",
		Options: map[string]any{"temperature": 0.2, "num_ctx": 8192},
	})
	if err != nil {
		return Message{}, fmt.Errorf("encode ollama request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return Message{}, fmt.Errorf("build ollama request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return Message{}, fmt.Errorf("call ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return Message{}, fmt.Errorf("ollama returned %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	return readStream(resp.Body, onToken)
}

// ChatJSON asks for one JSON object without streaming or thinking.
func (o *Ollama) ChatJSON(ctx context.Context, messages []Message, numPredict int) (string, error) {
	body, err := json.Marshal(chatRequest{
		Model: o.model, Messages: messages, Stream: false, Format: "json", Think: boolPtr(false), KeepAlive: "30m",
		Options: map[string]any{"temperature": 0, "num_ctx": 4096, "num_predict": numPredict},
	})
	if err != nil {
		return "", fmt.Errorf("encode ollama request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.baseURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		return "", fmt.Errorf("build ollama request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("call ollama: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return "", fmt.Errorf("ollama returned %d: %s", resp.StatusCode, strings.TrimSpace(string(msg)))
	}
	// A non-streaming reply is one object; a streaming-style body is also accepted.
	final, err := readStream(resp.Body, func(string) error { return nil })
	if err != nil {
		return "", err
	}
	return final.Content, nil
}

func readStream(r io.Reader, onToken func(string) error) (Message, error) {
	final := Message{Role: "assistant"}
	var content strings.Builder
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var chunk chatChunk
		if err := json.Unmarshal(line, &chunk); err != nil {
			return final, fmt.Errorf("decode ollama chunk: %w", err)
		}
		if chunk.Error != "" {
			return final, fmt.Errorf("ollama: %s", chunk.Error)
		}
		if text := chunk.Message.Content; text != "" {
			content.WriteString(text)
			if err := onToken(text); err != nil {
				return final, err
			}
		}
		final.ToolCalls = append(final.ToolCalls, chunk.Message.ToolCalls...)
		if chunk.Done {
			break
		}
	}
	if err := scanner.Err(); err != nil {
		return final, fmt.Errorf("read ollama stream: %w", err)
	}
	final.Content = content.String()
	return final, nil
}

// Check confirms Ollama is reachable and the model is installed (FR1.3).
func (o *Ollama) Check(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, o.baseURL+"/api/tags", nil)
	if err != nil {
		return err
	}
	resp, err := o.http.Do(req)
	if err != nil {
		return fmt.Errorf("ollama unreachable at %s", o.baseURL)
	}
	defer resp.Body.Close()
	var tags struct {
		Models []struct {
			Name string `json:"name"`
		} `json:"models"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tags); err != nil {
		return fmt.Errorf("decode ollama tags: %w", err)
	}
	for _, m := range tags.Models {
		if m.Name == o.model || m.Name == o.model+":latest" {
			return nil
		}
	}
	return fmt.Errorf("model %s not installed (ollama pull %s)", o.model, o.model)
}
