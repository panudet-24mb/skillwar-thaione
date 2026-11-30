package ai

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"thaione/backend/internal/model"
)

// Search tuning for the handbook (FR3.2, FR3.3).
const (
	SourceLimit     = 5
	MinSourceScore  = 0.3
	maxCCTVInPrompt = 10
	maxToolRounds   = 4
)

// Knowledge is the data the assistant reads.
type Knowledge interface {
	SearchHandbook(ctx context.Context, query string, limit int, minScore float64) ([]model.HandbookEntry, error)
	LatestObservations(ctx context.Context) ([]model.CCTVObservation, error)
	ListForms(ctx context.Context) ([]model.FormTemplate, error)
	GetFormByCode(ctx context.Context, code string) (model.FormTemplate, error)
}

// Emitter sends one SSE event to the client.
type Emitter func(event string, data any) error

// Input is one chat turn.
type Input struct {
	Message string
	History []model.ChatMessage
	User    *model.User
}

// Output is what the handler saves to history.
type Output struct {
	Answer  string
	Sources []model.Source
}

// Assistant answers questions with handbook grounding, CCTV context and form tools.
type Assistant struct {
	llm LLM
	kb  Knowledge
	log *slog.Logger
	loc *time.Location
}

// NewAssistant wires the assistant.
func NewAssistant(llm LLM, kb Knowledge, log *slog.Logger) *Assistant {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	return &Assistant{llm: llm, kb: kb, log: log, loc: loc}
}

// Run streams one answer. Events: sources, cctv (optional), token*, form_draft*.
// The caller sends done or error.
func (a *Assistant) Run(ctx context.Context, in Input, emit Emitter) (Output, error) {
	entries := a.searchHandbook(ctx, in.Message)
	sources := make([]model.Source, 0, len(entries))
	for _, e := range entries {
		sources = append(sources, e.ToSource())
	}
	if err := emit("sources", map[string]any{"sources": sources}); err != nil {
		return Output{}, err
	}
	messages, err := a.buildMessages(ctx, in, entries, emit)
	if err != nil {
		return Output{}, err
	}
	answer, err := a.converse(ctx, messages, in.User, emit)
	if err != nil {
		return Output{Answer: answer, Sources: sources}, err
	}
	return Output{Answer: answer, Sources: sources}, nil
}

func (a *Assistant) searchHandbook(ctx context.Context, message string) []model.HandbookEntry {
	entries, err := a.kb.SearchHandbook(ctx, SearchQuery(message), SourceLimit, MinSourceScore)
	if err != nil {
		a.log.Error("handbook search failed", "err", err)
		return nil
	}
	return entries
}

func (a *Assistant) buildMessages(ctx context.Context, in Input, entries []model.HandbookEntry, emit Emitter) ([]Message, error) {
	messages := []Message{
		{Role: "system", Content: SystemPrompt},
		{Role: "system", Content: ProfileContext(in.User)},
		{Role: "system", Content: HandbookContext(entries)},
	}
	obs, err := a.kb.LatestObservations(ctx)
	if err != nil {
		a.log.Error("latest cctv failed", "err", err)
	}
	if len(obs) > 0 && IsTrafficQuestion(in.Message, obs) {
		if len(obs) > maxCCTVInPrompt {
			obs = obs[:maxCCTVInPrompt]
		}
		if err := emit("cctv", map[string]any{"observations": obs}); err != nil {
			return nil, err
		}
		messages = append(messages, Message{Role: "system", Content: CCTVContext(obs, a.loc)})
	}
	for _, h := range in.History {
		messages = append(messages, Message{Role: h.Role, Content: h.Content})
	}
	return append(messages, Message{Role: "user", Content: in.Message}), nil
}

// converse runs the model, executing tool calls until it answers in text.
func (a *Assistant) converse(ctx context.Context, messages []Message, user *model.User, emit Emitter) (string, error) {
	var answer string
	onToken := func(text string) error {
		answer += text
		return emit("token", map[string]string{"text": text})
	}
	for round := 0; round < maxToolRounds; round++ {
		reply, err := a.llm.Chat(ctx, messages, Tools(), onToken)
		if err != nil {
			return answer, fmt.Errorf("assistant model call: %w", err)
		}
		if len(reply.ToolCalls) == 0 {
			return answer, nil
		}
		messages = append(messages, Message{Role: "assistant", Content: reply.Content, ToolCalls: reply.ToolCalls})
		for _, call := range reply.ToolCalls {
			result := a.runTool(ctx, call, user, emit)
			messages = append(messages, Message{Role: "tool", ToolName: call.Function.Name, Content: result})
		}
	}
	return answer, nil
}
