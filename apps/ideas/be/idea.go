// Package be es la capa de negocio de Vortex Ideas: validación, reglas de estado y acceso a PostgreSQL.
package be

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	StatusPending     = "pending"
	StatusImplemented = "implemented"
	StatusCancelled   = "cancelled"

	// MaxTextLen es el largo máximo de una idea, en caracteres (igual que el CHECK de la tabla).
	MaxTextLen = 2000
)

var ErrNotFound = errors.New("no encontrado")

// InvalidError es un dato que el usuario puede corregir; Msg se le muestra tal cual.
type InvalidError struct{ Msg string }

func (e *InvalidError) Error() string { return e.Msg }

func invalid(format string, a ...any) error { return &InvalidError{Msg: fmt.Sprintf(format, a...)} }

// Idea es una fila de la tabla idea.
type Idea struct {
	ID         int64      `json:"id"`
	Text       string     `json:"text"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
	ExecutedAt *time.Time `json:"executed_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func ValidStatus(s string) bool {
	return s == StatusPending || s == StatusImplemented || s == StatusCancelled
}

// CleanText recorta espacios y valida el texto de una idea.
func CleanText(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", invalid("Escribe la idea primero.")
	}
	if n := utf8.RuneCountInString(s); n > MaxTextLen {
		return "", invalid("La idea es demasiado larga (%d caracteres; el máximo es %d).", n, MaxTextLen)
	}
	return s, nil
}

// LegacyIdea es el formato de las ideas guardadas hasta ahora en la base del artifact "Vortex 3D nube"
// (colección db "ideas"): { texto, creada, ejecutada, estado }.
type LegacyIdea struct {
	Texto     string  `json:"texto"`
	Creada    string  `json:"creada"`
	Ejecutada *string `json:"ejecutada"`
	Estado    string  `json:"estado"`
}

// legacyRow acepta cada fila tal cual o envuelta en {"id": ..., "data": {...}} (como la devuelve db_list).
type legacyRow struct {
	LegacyIdea
	Data *LegacyIdea `json:"data"`
}

func parseTime(s string) (time.Time, error) {
	return time.Parse(time.RFC3339, strings.TrimSpace(s)) // acepta milisegundos (toISOString de JS)
}

// ToIdea convierte una idea del formato viejo al nuevo. Estado desconocido o vacío = pendiente
// (igual que hacía la pantalla). Una idea implementada sin fecha de ejecución usa la de creación.
func (l LegacyIdea) ToIdea() (Idea, error) {
	text, err := CleanText(l.Texto)
	if err != nil {
		return Idea{}, err
	}
	created, err := parseTime(l.Creada)
	if err != nil {
		return Idea{}, invalid("fecha de creación inválida: %q", l.Creada)
	}
	it := Idea{Text: text, Status: StatusPending, CreatedAt: created.UTC(), UpdatedAt: created.UTC()}
	switch strings.TrimSpace(l.Estado) {
	case "implementada":
		it.Status = StatusImplemented
		exec := created
		if l.Ejecutada != nil && strings.TrimSpace(*l.Ejecutada) != "" {
			if exec, err = parseTime(*l.Ejecutada); err != nil {
				return Idea{}, invalid("fecha de ejecución inválida: %q", *l.Ejecutada)
			}
		}
		exec = exec.UTC()
		it.ExecutedAt = &exec
		it.UpdatedAt = exec
	case "cancelada":
		it.Status = StatusCancelled
	}
	return it, nil
}

// ParseLegacy lee un arreglo JSON de ideas en formato viejo.
func ParseLegacy(r io.Reader) ([]Idea, error) {
	var rows []legacyRow
	if err := json.NewDecoder(r).Decode(&rows); err != nil {
		return nil, fmt.Errorf("el archivo de ideas no es un arreglo JSON válido: %w", err)
	}
	out := make([]Idea, 0, len(rows))
	for i, row := range rows {
		l := row.LegacyIdea
		if row.Data != nil {
			l = *row.Data
		}
		it, err := l.ToIdea()
		if err != nil {
			return nil, fmt.Errorf("idea #%d: %w", i+1, err)
		}
		out = append(out, it)
	}
	return out, nil
}
