package be

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Tool registry for the chat agent. To add a capability, build a Tool and call Registry.Register
// (see docs/chat-agent.md, "Adding a tool"). Tools get a JSON input that the server validates itself:
// the model's arguments are never trusted.

// Card is a small product card the front end can show next to the reply (image + code + name).
type Card struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

// ToolResult is what a tool returns: Data goes back to the model, Cards and Escalate are for the server.
type ToolResult struct {
	Data     any
	Cards    []Card
	Escalate bool
}

type Tool struct {
	Name        string
	Description string
	Schema      map[string]any // JSON Schema for the input (type object)
	Run         func(ctx context.Context, input json.RawMessage) (ToolResult, error)
}

type Registry struct {
	tools map[string]Tool
	order []string
}

func NewRegistry() *Registry { return &Registry{tools: map[string]Tool{}} }

var toolNameRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

// Register adds a tool. It fails on a bad or duplicate name so mistakes show up at start-up.
func (r *Registry) Register(t Tool) error {
	if !toolNameRe.MatchString(t.Name) {
		return fmt.Errorf("invalid tool name %q", t.Name)
	}
	if _, dup := r.tools[t.Name]; dup {
		return fmt.Errorf("tool %q already registered", t.Name)
	}
	if t.Run == nil || t.Description == "" || t.Schema == nil {
		return fmt.Errorf("tool %q needs a description, a schema and a Run function", t.Name)
	}
	r.tools[t.Name] = t
	r.order = append(r.order, t.Name)
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) { t, ok := r.tools[name]; return t, ok }

// Defs returns the definitions in registration order (a stable order keeps the prompt cache valid).
func (r *Registry) Defs() []ToolDef {
	out := make([]ToolDef, 0, len(r.order))
	for _, n := range r.order {
		t := r.tools[n]
		out = append(out, ToolDef{Name: t.Name, Description: t.Description, InputSchema: t.Schema})
	}
	return out
}

// Limits for tool inputs.
const (
	maxSearchText   = 80
	maxTopicText    = 200
	maxReasonText   = 200
	maxQuoteLines   = 10
	maxSearchLimit  = 8
	defaultSearch   = 5
	maxQuoteQty     = 99
	toolResultBytes = 6000
)

var (
	codeRe = regexp.MustCompile(`^vtx-[0-9]{2}-[0-9]{3}$`)
	slugRe = regexp.MustCompile(`^[a-z0-9-]{1,40}$`)
)

// decodeStrict rejects unknown fields and trailing data.
func decodeStrict(in json.RawMessage, v any) error {
	if len(bytes.TrimSpace(in)) == 0 {
		in = json.RawMessage("{}")
	}
	dec := json.NewDecoder(bytes.NewReader(in))
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return fmt.Errorf("invalid arguments: %v", err)
	}
	if dec.More() {
		return errors.New("invalid arguments: trailing data")
	}
	return nil
}

// CleanText drops control characters, collapses spaces and cuts to max runes.
func CleanText(s string, max int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, s)
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) > max {
		s = string([]rune(s)[:max])
	}
	return s
}

func obj(props map[string]any, required ...string) map[string]any {
	m := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(required) > 0 {
		m["required"] = required
	}
	return m
}

// DefaultTools builds the phase-1 tools (read only). contact is the public contact text, e.g. "8844-3317".
// Phase 2 (create order, upload receipt, order status) will be added here with the same pattern.
func DefaultTools(b ChatBackend, contact string) []Tool {
	cardOf := func(m ChatModel) []Card {
		if m.Image == "" {
			return nil
		}
		return []Card{{Code: m.Code, Name: m.Name, Image: m.Image}}
	}
	return []Tool{
		{
			Name: "search_models",
			Description: "Busca modelos del catálogo por texto (animal, tema, nombre o código vtx) y opcionalmente por categoría. " +
				"Usala cuando el cliente pregunte si hay algo en específico. Devuelve código, nombre, tamaño y precio de 1 unidad; " +
				"para el precio de un pedido usá quote.",
			Schema: obj(map[string]any{
				"text":     map[string]any{"type": "string", "description": "Qué busca el cliente, por ejemplo 'perro' o 'vtx-01-005'", "maxLength": maxSearchText},
				"category": map[string]any{"type": "string", "description": "Slug de categoría opcional (ver list_categories)", "maxLength": 40},
				"limit":    map[string]any{"type": "integer", "description": "Máximo de resultados, 1 a 8 (por defecto 5)", "minimum": 1, "maximum": maxSearchLimit},
			}),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct {
					Text     string `json:"text"`
					Category string `json:"category"`
					Limit    int    `json:"limit"`
				}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				a.Text = CleanText(a.Text, maxSearchText)
				a.Category = strings.ToLower(strings.TrimSpace(a.Category))
				if a.Text == "" && a.Category == "" {
					return ToolResult{}, errors.New("text or category is required")
				}
				if a.Category != "" && !slugRe.MatchString(a.Category) {
					return ToolResult{}, errors.New("invalid category slug")
				}
				if a.Limit <= 0 {
					a.Limit = defaultSearch
				}
				if a.Limit > maxSearchLimit {
					a.Limit = maxSearchLimit
				}
				ms, err := b.SearchModels(ctx, a.Text, a.Category, a.Limit)
				if err != nil {
					return ToolResult{}, err
				}
				var cards []Card
				for _, m := range ms {
					cards = append(cards, cardOf(m)...)
				}
				return ToolResult{Data: map[string]any{"count": len(ms), "models": ms}, Cards: cards}, nil
			},
		},
		{
			Name:        "list_categories",
			Description: "Lista las categorías del catálogo con cantidad de modelos, precios por cantidad y días mínimos de entrega.",
			Schema:      obj(map[string]any{}),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct{}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				cs, err := b.ListCategories(ctx)
				if err != nil {
					return ToolResult{}, err
				}
				return ToolResult{Data: map[string]any{"categories": cs}}, nil
			},
		},
		{
			Name:        "get_model",
			Description: "Detalle de un modelo por su código exacto (formato vtx-##-###): descripción, tamaño, colores, precios por cantidad y fotos.",
			Schema: obj(map[string]any{
				"code": map[string]any{"type": "string", "description": "Código del modelo, por ejemplo vtx-01-005", "pattern": "^vtx-[0-9]{2}-[0-9]{3}$"},
			}, "code"),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct {
					Code string `json:"code"`
				}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				a.Code = strings.ToLower(strings.TrimSpace(a.Code))
				if !codeRe.MatchString(a.Code) {
					return ToolResult{}, errors.New("code must look like vtx-01-005")
				}
				m, err := b.GetModel(ctx, a.Code)
				if errors.Is(err, ErrNotFound) {
					return ToolResult{}, errors.New("model not found or not available")
				}
				if err != nil {
					return ToolResult{}, err
				}
				return ToolResult{Data: m, Cards: cardOf(m)}, nil
			},
		},
		{
			Name: "quote",
			Description: "Cotización oficial del servidor para una lista de modelos y cantidades: precio por unidad, total, si el envío es gratis, " +
				"cuánto falta para el envío gratis, días mínimos y condiciones de pago (50/50 o 100 %). Es la ÚNICA fuente de precios de un pedido.",
			Schema: obj(map[string]any{
				"items": map[string]any{"type": "array", "minItems": 1, "maxItems": maxQuoteLines, "items": obj(map[string]any{
					"code": map[string]any{"type": "string", "pattern": "^vtx-[0-9]{2}-[0-9]{3}$"},
					"qty":  map[string]any{"type": "integer", "minimum": 1, "maximum": maxQuoteQty},
				}, "code", "qty")},
			}, "items"),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct {
					Items []QuoteItem `json:"items"`
				}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				if len(a.Items) < 1 || len(a.Items) > maxQuoteLines {
					return ToolResult{}, fmt.Errorf("items must have 1 to %d lines", maxQuoteLines)
				}
				for i := range a.Items {
					a.Items[i].Code = strings.ToLower(strings.TrimSpace(a.Items[i].Code))
					if !codeRe.MatchString(a.Items[i].Code) {
						return ToolResult{}, fmt.Errorf("invalid code %q", CleanText(a.Items[i].Code, 20))
					}
					if a.Items[i].Qty < 1 || a.Items[i].Qty > maxQuoteQty {
						return ToolResult{}, fmt.Errorf("qty must be 1 to %d", maxQuoteQty)
					}
				}
				q, err := b.QuoteForChat(ctx, a.Items)
				if err != nil {
					return ToolResult{}, err
				}
				return ToolResult{Data: q}, nil
			},
		},
		{
			Name: "search_policies",
			Description: "Busca en los documentos oficiales de Vortex 3D (pago, envío, tiempos de entrega, cómo pedir, tamaños, litofanías, preguntas frecuentes). " +
				"Usala para cualquier pregunta de políticas o procesos. Las cifras que devuelve vienen de la base de datos.",
			Schema: obj(map[string]any{
				"topic": map[string]any{"type": "string", "description": "El tema o la pregunta, por ejemplo 'cómo se paga' o 'cuánto tarda una litofanía'", "maxLength": maxTopicText},
			}, "topic"),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct {
					Topic string `json:"topic"`
				}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				a.Topic = CleanText(a.Topic, maxTopicText)
				if a.Topic == "" {
					return ToolResult{}, errors.New("topic is required")
				}
				hits, err := b.SearchPolicies(ctx, a.Topic, 4)
				if err != nil {
					return ToolResult{}, err
				}
				if len(hits) == 0 {
					return ToolResult{Data: map[string]any{"count": 0, "note": "No hay información oficial sobre eso: escalá a Pablo."}}, nil
				}
				return ToolResult{Data: map[string]any{"count": len(hits), "passages": hits}}, nil
			},
		},
		{
			Name: "escalate",
			Description: "Pasa la conversación a Pablo (persona). Usala cuando no tengas la información oficial, el cliente pida algo fuera de lo que podés hacer " +
				"(descuentos, plazos especiales, reclamos, pedidos a medida) o cuando lo pida. Devuelve el contacto para dárselo al cliente.",
			Schema: obj(map[string]any{
				"reason": map[string]any{"type": "string", "description": "Motivo en pocas palabras", "maxLength": maxReasonText},
			}, "reason"),
			Run: func(ctx context.Context, in json.RawMessage) (ToolResult, error) {
				var a struct {
					Reason string `json:"reason"`
				}
				if err := decodeStrict(in, &a); err != nil {
					return ToolResult{}, err
				}
				if CleanText(a.Reason, maxReasonText) == "" {
					return ToolResult{}, errors.New("reason is required")
				}
				return ToolResult{Escalate: true, Data: map[string]any{
					"contact": "Pablo, por WhatsApp o llamada al " + contact,
					"note":    "Dale este contacto al cliente y explicale que Pablo lo atiende personalmente.",
				}}, nil
			},
		},
	}
}

// RegisterDefaultTools registers the phase-1 tools.
func RegisterDefaultTools(r *Registry, b ChatBackend, contact string) error {
	for _, t := range DefaultTools(b, contact) {
		if err := r.Register(t); err != nil {
			return err
		}
	}
	return nil
}

// ToolNames lists registered tool names, sorted (for logs and tests).
func (r *Registry) ToolNames() []string {
	n := append([]string(nil), r.order...)
	sort.Strings(n)
	return n
}
