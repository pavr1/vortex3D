package be

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

// Prueba contra un PostgreSQL real. Se omite si IDEAS_TEST_DB no está definida, por ejemplo:
//
//	IDEAS_TEST_DB=postgres://vortex:vortex-dev-password@localhost:5432/ideas go test ./...
//
// Usa el esquema de db/init/001_schema.sql y deja la tabla vacía al empezar y al terminar.
func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("IDEAS_TEST_DB")
	if url == "" {
		t.Skip("IDEAS_TEST_DB no definida: se omiten las pruebas con base de datos")
	}
	ctx := context.Background()
	s, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	clean := func() { s.pool.Exec(ctx, `TRUNCATE idea RESTART IDENTITY`) }
	clean()
	t.Cleanup(func() { clean(); s.Close() })
	return s
}

func TestStoreLifecycle(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()

	a, err := s.Create(ctx, "  primera  ")
	if err != nil {
		t.Fatal(err)
	}
	if a.Text != "primera" || a.Status != StatusPending || a.ExecutedAt != nil {
		t.Fatalf("idea nueva mal: %+v", a)
	}
	if _, err := s.Create(ctx, "   "); err == nil {
		t.Fatal("texto vacío debe fallar")
	}

	// pendiente -> implementada fija ejecutada_at
	impl := StatusImplemented
	b, err := s.Update(ctx, a.ID, nil, &impl)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != StatusImplemented || b.ExecutedAt == nil {
		t.Fatalf("implementada mal: %+v", b)
	}
	// volver a mandar "implementada" conserva la fecha original
	time.Sleep(5 * time.Millisecond)
	b2, err := s.Update(ctx, a.ID, nil, &impl)
	if err != nil || !b2.ExecutedAt.Equal(*b.ExecutedAt) {
		t.Fatalf("la fecha de ejecución debe conservarse: %+v, %v", b2, err)
	}
	// editar solo el texto no toca estado ni fecha
	txt := "primera editada"
	b3, err := s.Update(ctx, a.ID, &txt, nil)
	if err != nil || b3.Text != txt || b3.Status != StatusImplemented || b3.ExecutedAt == nil {
		t.Fatalf("editar texto: %+v, %v", b3, err)
	}
	// implementada -> pendiente borra la fecha; cancelada también
	pend, canc := StatusPending, StatusCancelled
	c, err := s.Update(ctx, a.ID, nil, &pend)
	if err != nil || c.Status != StatusPending || c.ExecutedAt != nil {
		t.Fatalf("volver a pendiente: %+v, %v", c, err)
	}
	if _, err := s.Update(ctx, a.ID, nil, &impl); err != nil {
		t.Fatal(err)
	}
	d, err := s.Update(ctx, a.ID, nil, &canc)
	if err != nil || d.Status != StatusCancelled || d.ExecutedAt != nil {
		t.Fatalf("cancelar: %+v, %v", d, err)
	}

	// errores
	bad := "hecha"
	var ie *InvalidError
	if _, err := s.Update(ctx, a.ID, nil, &bad); !errors.As(err, &ie) {
		t.Fatalf("estado inválido debe ser InvalidError: %v", err)
	}
	if _, err := s.Update(ctx, a.ID, nil, nil); !errors.As(err, &ie) {
		t.Fatalf("sin cambios debe ser InvalidError: %v", err)
	}
	if _, err := s.Update(ctx, 9999, nil, &pend); !errors.Is(err, ErrNotFound) {
		t.Fatalf("id inexistente debe ser ErrNotFound: %v", err)
	}

	// borrar
	if err := s.Delete(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, a.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("borrar dos veces: %v", err)
	}
	if n, _ := s.Count(ctx); n != 0 {
		t.Fatalf("debe quedar vacía, hay %d", n)
	}
}

func TestStoreListOrderAndFilter(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	day := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC) }
	pe := func(d int) *time.Time { t := day(d); return &t }
	seed := []Idea{
		{Text: "P-nueva", Status: StatusPending, CreatedAt: day(5), UpdatedAt: day(5)},
		{Text: "P-vieja", Status: StatusPending, CreatedAt: day(1), UpdatedAt: day(1)},
		{Text: "I-antigua", Status: StatusImplemented, CreatedAt: day(1), ExecutedAt: pe(2), UpdatedAt: day(2)},
		{Text: "I-reciente", Status: StatusImplemented, CreatedAt: day(1), ExecutedAt: pe(9), UpdatedAt: day(9)},
		{Text: "C-vieja", Status: StatusCancelled, CreatedAt: day(3), UpdatedAt: day(3)},
		{Text: "C-nueva", Status: StatusCancelled, CreatedAt: day(7), UpdatedAt: day(7)},
	}
	if n, err := s.Import(ctx, seed); err != nil || n != len(seed) {
		t.Fatalf("import: %d, %v", n, err)
	}
	all, err := s.List(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"P-vieja", "P-nueva", "I-reciente", "I-antigua", "C-nueva", "C-vieja"}
	if len(all) != len(want) {
		t.Fatalf("esperaba %d, got %d", len(want), len(all))
	}
	for i, w := range want {
		if all[i].Text != w {
			t.Errorf("posición %d: esperaba %s, got %s", i, w, all[i].Text)
		}
	}
	impl, _ := s.List(ctx, StatusImplemented)
	if len(impl) != 2 || impl[0].Text != "I-reciente" {
		t.Errorf("filtro implementada: %+v", impl)
	}
	if _, err := s.List(ctx, "nope"); err == nil {
		t.Error("filtro inválido debe fallar")
	}
}

func TestSchemaRejectsInconsistentRows(t *testing.T) {
	s := testStore(t)
	ctx := context.Background()
	// implementada sin fecha de ejecución: la tabla lo rechaza
	if _, err := s.pool.Exec(ctx, `INSERT INTO idea (text, status) VALUES ('x', 'implemented')`); err == nil {
		t.Error("implementada sin executed_at debe rechazarse")
	}
	// pendiente con fecha de ejecución: también
	if _, err := s.pool.Exec(ctx, `INSERT INTO idea (text, status, executed_at) VALUES ('x', 'pending', now())`); err == nil {
		t.Error("pendiente con executed_at debe rechazarse")
	}
}
