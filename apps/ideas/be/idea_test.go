package be

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestCleanText(t *testing.T) {
	got, err := CleanText("  hola mundo \n")
	if err != nil || got != "hola mundo" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []string{"", "   \n\t", strings.Repeat("a", MaxTextLen+1)} {
		_, err := CleanText(bad)
		var ie *InvalidError
		if !errors.As(err, &ie) {
			t.Fatalf("%.20q: esperaba InvalidError, got %v", bad, err)
		}
	}
	// el límite cuenta caracteres, no bytes
	if _, err := CleanText(strings.Repeat("ñ", MaxTextLen)); err != nil {
		t.Fatalf("2000 ñ deben caber: %v", err)
	}
}

func TestValidStatus(t *testing.T) {
	for _, s := range []string{StatusPending, StatusImplemented, StatusCancelled} {
		if !ValidStatus(s) {
			t.Errorf("%s debe ser válido", s)
		}
	}
	for _, s := range []string{"", "pendiente", "done", "PENDING"} {
		if ValidStatus(s) {
			t.Errorf("%q no debe ser válido", s)
		}
	}
}

func TestParseLegacy(t *testing.T) {
	in := `[
	 {"texto":"Idea A","creada":"2026-12-13T15:04:05.123Z","ejecutada":null,"estado":"pendiente"},
	 {"texto":"Idea B","creada":"2026-12-13T16:00:00.000Z","ejecutada":"2026-12-14T10:00:00.000Z","estado":"implementada"},
	 {"texto":"Idea C","creada":"2026-12-13T17:00:00Z","estado":"cancelada"},
	 {"texto":"Idea D","creada":"2026-12-13T18:00:00Z","estado":"implementada"},
	 {"texto":"Idea E","creada":"2026-12-13T19:00:00Z"},
	 {"id":"i1","data":{"texto":"Idea F","creada":"2026-12-13T20:00:00Z","ejecutada":null,"estado":"pendiente"}}
	]`
	got, err := ParseLegacy(strings.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 6 {
		t.Fatalf("esperaba 6, got %d", len(got))
	}
	a, b, c, d, e, f := got[0], got[1], got[2], got[3], got[4], got[5]
	if a.Status != StatusPending || a.ExecutedAt != nil || a.CreatedAt.Nanosecond() != 123_000_000 {
		t.Errorf("A mal convertida: %+v", a)
	}
	if b.Status != StatusImplemented || b.ExecutedAt == nil || !b.ExecutedAt.Equal(time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("B mal convertida: %+v", b)
	}
	if c.Status != StatusCancelled || c.ExecutedAt != nil {
		t.Errorf("C mal convertida: %+v", c)
	}
	// implementada sin fecha de ejecución: usa la de creación (la tabla exige que la tenga)
	if d.Status != StatusImplemented || d.ExecutedAt == nil || !d.ExecutedAt.Equal(d.CreatedAt) {
		t.Errorf("D mal convertida: %+v", d)
	}
	// sin estado = pendiente
	if e.Status != StatusPending {
		t.Errorf("E debe ser pendiente: %+v", e)
	}
	// fila envuelta en {id, data}
	if f.Text != "Idea F" || f.Status != StatusPending {
		t.Errorf("F mal convertida: %+v", f)
	}
}

func TestParseLegacyErrors(t *testing.T) {
	cases := map[string]string{
		"no es arreglo":  `{"texto":"x"}`,
		"texto vacío":    `[{"texto":"  ","creada":"2026-12-13T15:04:05Z","estado":"pendiente"}]`,
		"fecha inválida": `[{"texto":"x","creada":"ayer","estado":"pendiente"}]`,
		"ejecución mala": `[{"texto":"x","creada":"2026-12-13T15:04:05Z","ejecutada":"mañana","estado":"implementada"}]`,
	}
	for name, in := range cases {
		if _, err := ParseLegacy(strings.NewReader(in)); err == nil {
			t.Errorf("%s: esperaba error", name)
		}
	}
}
