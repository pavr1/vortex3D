package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
	"time"

	"vortex3d/seller/be"
)

// Chat limits (the model and tool limits live in be/agent.go).
const (
	chatBodyMax       = 4 << 10 // a 500-character message plus the JSON wrapper fits comfortably
	chatTurnTimeout   = 45 * time.Second
	chatWriteDeadline = 60 * time.Second
)

// chatBot is what the handler needs from be.Agent (an interface so tests can use a fake).
type chatBot interface {
	Chat(ctx context.Context, sessionID, message string) (be.Reply, error)
}

type chatLimits struct {
	ip, session, global *limiter
}

func newChatLimits() chatLimits {
	return chatLimits{
		ip:      newLimiter(40, time.Hour),      // messages per client IP per hour
		session: newLimiter(12, 10*time.Minute), // messages per session per 10 minutes (bursts)
		global:  newLimiter(1500, time.Hour),    // whole shop, caps a distributed flood
	}
}

type chatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

// chat handles POST /api/v1/chat. Without ANTHROPIC_API_KEY (a.chat == nil) it answers 503.
func (a *api) chatHandler(w http.ResponseWriter, r *http.Request) {
	contact := "8844-3317"
	if a.chat == nil {
		writeErr(w, http.StatusServiceUnavailable, "El chat no está disponible por ahora. Escribile a Pablo al "+contact+".")
		return
	}
	if !a.chatLimits.ip.allow(clientIP(r)) || !a.chatLimits.global.allow("all") {
		w.Header().Set("Retry-After", "300")
		writeErr(w, http.StatusTooManyRequests, "Hay muchos mensajes desde tu conexión. Esperá unos minutos o escribile a Pablo al "+contact+".")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, chatBodyMax)
	var in chatRequest
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		writeErr(w, http.StatusBadRequest, "No entendí el mensaje.")
		return
	}
	if !a.chatLimits.session.allow(strings.TrimSpace(in.SessionID)) {
		w.Header().Set("Retry-After", "60")
		writeErr(w, http.StatusTooManyRequests, "Vas muy rápido: esperá un momento y volvé a escribir.")
		return
	}
	// A chat turn can take several model calls: extend this response's deadline beyond the server default.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(chatWriteDeadline))
	ctx, cancel := context.WithTimeout(r.Context(), chatTurnTimeout)
	defer cancel()
	rep, err := a.chat.Chat(ctx, in.SessionID, in.Message)
	if err != nil {
		var apiErr *be.APIError
		switch {
		case errors.Is(err, be.ErrBadSession):
			writeErr(w, http.StatusBadRequest, "Sesión inválida. Recargá la página.")
		case errors.Is(err, be.ErrBadMessage):
			writeErr(w, http.StatusBadRequest, "Escribí un mensaje de hasta 500 caracteres.")
		case errors.Is(err, be.ErrTurnLimit):
			writeErr(w, http.StatusTooManyRequests, "Llegamos al límite de mensajes de esta conversación. Escribile a Pablo al "+contact+" y te ayuda enseguida.")
		case errors.Is(err, be.ErrBusy):
			writeErr(w, http.StatusTooManyRequests, "Todavía estoy respondiendo tu mensaje anterior.")
		case errors.Is(err, be.ErrBudget):
			writeErr(w, http.StatusServiceUnavailable, "El asistente no está disponible por hoy. Escribile a Pablo al "+contact+".")
		case errors.Is(err, be.ErrNoAPIKey):
			writeErr(w, http.StatusServiceUnavailable, "El chat no está disponible por ahora. Escribile a Pablo al "+contact+".")
		default:
			if errors.As(err, &apiErr) {
				log.Printf("chat: claude status %d", apiErr.Status) // never log the customer's text
			} else {
				log.Printf("chat error: %v", err)
			}
			writeErr(w, http.StatusBadGateway, "No pude responder en este momento. Probá de nuevo o escribile a Pablo al "+contact+".")
		}
		return
	}
	writeJSON(w, http.StatusOK, rep)
}
