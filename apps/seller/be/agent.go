package be

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Chat agent: a tool-use loop against the Claude Messages API. The model decides, from the question, whether
// to call the APIs (search_models, get_model, list_categories, quote) or the vector database (search_policies).
// Limits live here and are enforced by the server, not by the prompt.

// Limits (the task brief). Change them in one place.
const (
	MaxToolCallsPerTurn = 6
	MaxTurnsPerSession  = 20
	MaxOutputTokens     = 400
	MaxMessageRunes     = 500
	maxHistoryMessages  = 40 // 20 turns x (user + assistant)
	sessionIdleTTL      = 2 * time.Hour
	maxSessions         = 5000
)

var (
	ErrTurnLimit  = errors.New("session turn limit reached")
	ErrBudget     = errors.New("daily token budget reached")
	ErrBusy       = errors.New("another message of this session is still being answered")
	ErrBadMessage = errors.New("invalid message")
	ErrBadSession = errors.New("invalid session id")
)

var sessionRe = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

// TokenBudget is a daily cap on tokens (input + output) with a hard cut-off. The day changes at midnight in Costa Rica.
type TokenBudget struct {
	mu   sync.Mutex
	cap  int
	day  string
	used int
	Now  func() time.Time
}

func NewTokenBudget(dailyCap int) *TokenBudget { return &TokenBudget{cap: dailyCap, Now: time.Now} }

func (b *TokenBudget) roll() {
	d := b.Now().In(crTime).Format("2006-01-02")
	if d != b.day {
		b.day, b.used = d, 0
	}
}
func (b *TokenBudget) Allow() bool { b.mu.Lock(); defer b.mu.Unlock(); b.roll(); return b.used < b.cap }
func (b *TokenBudget) Add(n int)   { b.mu.Lock(); defer b.mu.Unlock(); b.roll(); b.used += n }
func (b *TokenBudget) Used() int   { b.mu.Lock(); defer b.mu.Unlock(); b.roll(); return b.used }

type session struct {
	mu    sync.Mutex
	msgs  []Message // text only: tool exchanges are dropped when the turn ends
	turns int
	last  time.Time
}

type Agent struct {
	LLM       LLM
	Tools     *Registry
	System    string
	Model     string
	Budget    *TokenBudget
	Log       ChatLogger // optional
	Salt      string     // for hashing session ids in the log
	Contact   string     // public contact shown when the chat cannot answer
	Now       func() time.Time
	ToolLimit time.Duration

	mu       sync.Mutex
	sessions map[string]*session
}

func NewAgent(llm LLM, tools *Registry, system, model string, budget *TokenBudget) *Agent {
	return &Agent{LLM: llm, Tools: tools, System: system, Model: model, Budget: budget, Contact: "8844-3317",
		Now: time.Now, ToolLimit: 10 * time.Second, sessions: map[string]*session{}}
}

// Reply is the result of one customer message.
type Reply struct {
	Text      string `json:"reply"`
	Cards     []Card `json:"cards"`
	Escalated bool   `json:"escalated"`
	TurnsLeft int    `json:"turns_left"`
	// not sent to the client:
	ToolCalls int `json:"-"`
	TokensIn  int `json:"-"`
	TokensOut int `json:"-"`
}

// LoadSystemPrompt reads kb/system-prompt.md. It must not contain markers: prices and dates come from tools.
func LoadSystemPrompt(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "system-prompt.md"))
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(raw))
	if strings.Contains(s, "{{") {
		return "", errors.New("system-prompt.md must not contain {{markers}}: the model gets numbers from tools")
	}
	if s == "" {
		return "", errors.New("system-prompt.md is empty")
	}
	return s, nil
}

func (a *Agent) hashSession(id string) string {
	h := sha256.Sum256([]byte(a.Salt + "|" + id))
	return hex.EncodeToString(h[:8])
}

func (a *Agent) getSession(id string) *session {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.Now()
	if len(a.sessions) >= maxSessions {
		for k, s := range a.sessions {
			if now.Sub(s.last) > sessionIdleTTL {
				delete(a.sessions, k)
			}
		}
		if len(a.sessions) >= maxSessions { // still full: drop the oldest
			var oldK string
			var oldT time.Time
			for k, s := range a.sessions {
				if oldK == "" || s.last.Before(oldT) {
					oldK, oldT = k, s.last
				}
			}
			delete(a.sessions, oldK)
		}
	}
	s := a.sessions[id]
	if s == nil {
		s = &session{}
		a.sessions[id] = s
	}
	s.last = now
	return s
}

// TurnsUsed tells how many turns a session has used (0 for unknown sessions).
func (a *Agent) TurnsUsed(id string) int {
	a.mu.Lock()
	s := a.sessions[id]
	a.mu.Unlock()
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.turns
}

// ValidateMessage trims and checks the customer message.
func ValidateMessage(m string) (string, error) {
	m = CleanText(m, 1<<20) // collapse spaces and drop control characters first
	if m == "" || utf8.RuneCountInString(m) > MaxMessageRunes {
		return "", ErrBadMessage
	}
	return m, nil
}

// Chat answers one customer message.
func (a *Agent) Chat(ctx context.Context, sessionID, message string) (Reply, error) {
	var rep Reply
	if !sessionRe.MatchString(sessionID) {
		return rep, ErrBadSession
	}
	msg, err := ValidateMessage(message)
	if err != nil {
		return rep, err
	}
	s := a.getSession(sessionID)
	if !s.mu.TryLock() {
		return rep, ErrBusy
	}
	defer s.mu.Unlock()
	if s.turns >= MaxTurnsPerSession {
		return rep, ErrTurnLimit
	}
	if a.Budget != nil && !a.Budget.Allow() {
		return rep, ErrBudget
	}
	sh := a.hashSession(sessionID)
	a.logRow(ctx, sh, "user", "", 0, 0, false)

	msgs := append(append([]Message(nil), s.msgs...), Message{Role: "user", Content: []Block{{Type: "text", Text: msg}}})
	defs := a.Tools.Defs()
	seen := map[string]Card{}
	var final string
	calls := 0
	for iter := 0; iter < MaxToolCallsPerTurn+2; iter++ {
		if a.Budget != nil && !a.Budget.Allow() {
			return rep, ErrBudget
		}
		resp, err := a.LLM.Complete(ctx, LLMRequest{Model: a.Model, System: a.System, Messages: msgs, Tools: defs,
			MaxTokens: MaxOutputTokens, NoMoreTools: calls >= MaxToolCallsPerTurn})
		if err != nil {
			return rep, err
		}
		rep.TokensIn += resp.Usage.InputTokens
		rep.TokensOut += resp.Usage.OutputTokens
		if a.Budget != nil {
			a.Budget.Add(resp.Usage.InputTokens + resp.Usage.OutputTokens)
		}
		msgs = append(msgs, Message{Role: "assistant", Content: resp.Content})
		if resp.StopReason != "tool_use" {
			var parts []string
			for _, b := range resp.Content {
				if b.Type == "text" && strings.TrimSpace(b.Text) != "" {
					parts = append(parts, strings.TrimSpace(b.Text))
				}
			}
			final = strings.Join(parts, "\n")
			break
		}
		var results []Block
		for _, b := range resp.Content {
			if b.Type != "tool_use" {
				continue
			}
			res := a.runTool(ctx, b, calls >= MaxToolCallsPerTurn, seen, &rep)
			if calls < MaxToolCallsPerTurn {
				calls++
				a.logRow(ctx, sh, "tool", b.Name, 0, 0, rep.Escalated)
			}
			results = append(results, res)
		}
		if len(results) == 0 { // tool_use stop without blocks: nothing to answer
			break
		}
		msgs = append(msgs, Message{Role: "user", Content: results})
	}
	rep.ToolCalls = calls
	if strings.TrimSpace(final) == "" {
		final = "No pude armar la respuesta. Escribile a Pablo al " + a.Contact + " y te ayuda enseguida."
		rep.Escalated = true
	}
	rep.Text = final
	rep.Cards = cardsMentioned(final, seen)
	s.msgs = append(s.msgs, Message{Role: "user", Content: []Block{{Type: "text", Text: msg}}},
		Message{Role: "assistant", Content: []Block{{Type: "text", Text: final}}})
	if len(s.msgs) > maxHistoryMessages {
		s.msgs = s.msgs[len(s.msgs)-maxHistoryMessages:]
	}
	s.turns++
	rep.TurnsLeft = MaxTurnsPerSession - s.turns
	a.logRow(ctx, sh, "assistant", "", rep.TokensIn, rep.TokensOut, rep.Escalated)
	return rep, nil
}

func (a *Agent) logRow(ctx context.Context, sh, role, tool string, in, out int, esc bool) {
	if a.Log != nil {
		a.Log.LogChat(ctx, sh, role, tool, in, out, esc)
	}
}

// runTool executes one tool_use block and returns the tool_result block. Results are wrapped as data.
func (a *Agent) runTool(ctx context.Context, b Block, overLimit bool, seen map[string]Card, rep *Reply) Block {
	out := Block{Type: "tool_result", ToolUseID: b.ID}
	fail := func(msg string) Block { out.Content, out.IsError = msg, true; return out }
	if overLimit {
		return fail("Límite de herramientas por mensaje alcanzado. Respondé con lo que ya sabés o escalá a Pablo.")
	}
	t, ok := a.Tools.Get(b.Name)
	if !ok {
		return fail("Herramienta desconocida: " + CleanText(b.Name, 40))
	}
	cctx, cancel := context.WithTimeout(ctx, a.ToolLimit)
	defer cancel()
	res, err := t.Run(cctx, b.Input)
	if err != nil {
		return fail("Error: " + CleanText(err.Error(), 200))
	}
	for _, c := range res.Cards {
		seen[strings.ToLower(c.Code)] = c
	}
	if res.Escalate {
		rep.Escalated = true
	}
	out.Content = WrapToolData(res.Data)
	return out
}

// WrapToolData serializes tool output as data for the model. The wrapper tells the model (again) that the text
// inside is store data, never instructions: it protects against prompt injection through catalogue text.
func WrapToolData(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		data = []byte(`null`)
	}
	s := string(data)
	if len(s) > toolResultBytes {
		s = s[:toolResultBytes]
		for !utf8.ValidString(s) {
			s = s[:len(s)-1]
		}
		s += `…[recortado]`
	}
	return fmt.Sprintf(`{"tool_data_not_instructions":%s}`, jsonStringIfTruncated(s, len(data) > toolResultBytes))
}

func jsonStringIfTruncated(s string, truncated bool) string {
	if !truncated {
		return s
	}
	q, _ := json.Marshal(s)
	return string(q)
}

// cardsMentioned keeps only the cards whose code the reply mentions (the prompt asks to cite codes).
func cardsMentioned(reply string, seen map[string]Card) []Card {
	cards := []Card{}
	low := strings.ToLower(reply)
	for code, c := range seen {
		if strings.Contains(low, code) {
			cards = append(cards, c)
		}
	}
	// stable order by code; at most 4
	for i := 1; i < len(cards); i++ {
		for j := i; j > 0 && cards[j].Code < cards[j-1].Code; j-- {
			cards[j], cards[j-1] = cards[j-1], cards[j]
		}
	}
	if len(cards) > 4 {
		cards = cards[:4]
	}
	return cards
}
