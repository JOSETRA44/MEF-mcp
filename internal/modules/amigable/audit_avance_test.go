package amigable

import (
	"encoding/json"
	"strings"
	"testing"
)

// Real tipo de recurso rows (captured 2026-12-25): PIM 0 next to billions of
// devengado, e.g. "A/0/0/0/788536715.23/788536715.23/520609588.16/0" for
// BONOS SOBERANOS DEUDA EXTERNA. avance_pct used to come out as 0 %, a ratio
// the source never published.
func TestAvanceIsNullWithoutPIM(t *testing.T) {
	p := page(t, "tiporecurso_2026_extracto.html")
	if len(p.Lines) != 12 {
		t.Fatalf("rows: %d", len(p.Lines))
	}
	bonos := p.Lines[0]
	if bonos.Code != "A" || bonos.PIM != 0 || bonos.Devengado != 788536715.23 {
		t.Fatalf("first row: %+v", bonos)
	}
	if r := lineRow(bonos); r["avance_pct"] != nil || r["pim"] != 0.0 {
		t.Fatalf("row: %v", r)
	}
	b, _ := json.Marshal(bonos)
	if !strings.Contains(string(b), `"avance_pct":null`) {
		t.Fatalf("json: %s", b)
	}
	// A ranking by avance must not present budgetless rows as laggards.
	lines := append([]Line{{Code: "X", PIM: 100, Devengado: 50, AvancePct: 50}}, p.Lines...)
	SortLines(lines, "avance", false)
	if lines[0].Code != "X" {
		t.Fatalf("ascending avance put a row without PIM first: %+v", lines[0])
	}
	SortLines(lines, "avance", true)
	if lines[0].Code != "X" {
		t.Fatalf("descending avance put a row without PIM first: %+v", lines[0])
	}
}
