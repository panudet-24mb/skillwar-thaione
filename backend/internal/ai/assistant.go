package ai

import (
	"context"
	"log/slog"
	"sync"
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

// Assistant orchestrates classify, retrieve and generate over the handbook,
// cctv-ai cameras and water levels, and the form tools.
type Assistant struct {
	llm    LLM
	kb     Knowledge
	log    *slog.Logger
	loc    *time.Location
	cctv   CCTV
	vision *Vision

	toolsMu   sync.Mutex
	cctvTools []Tool
	toolsAt   time.Time
}

// NewAssistant wires the assistant without cctv-ai (traffic answers use DB observations only).
func NewAssistant(llm LLM, kb Knowledge, log *slog.Logger) *Assistant {
	loc, err := time.LoadLocation("Asia/Bangkok")
	if err != nil {
		loc = time.FixedZone("ICT", 7*3600)
	}
	return &Assistant{llm: llm, kb: kb, log: log, loc: loc}
}

// WithCCTV adds live cameras, vision assessment, water levels and the cctv-ai tools.
func (a *Assistant) WithCCTV(cctv CCTV, vision *Vision) *Assistant {
	a.cctv, a.vision = cctv, vision
	return a
}
