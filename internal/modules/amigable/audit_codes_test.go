package amigable

import (
	"context"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/core"
	"github.com/JOSETRA44/mef-mcp/internal/testutil"
)

// Real pages captured 2026-12-25: an extract of the national pliego listing
// (codes 001, 002, 010 and 011 appear more than once; 457 once) and the
// sector grouping under pliego=011, which splits it into PRESIDENCIA CONSEJO
// MINISTROS (DESPACHO PRESIDENCIAL, PIM 42,246,370) and SALUD (M. DE SALUD,
// PIM 11,859,549,475). where=["pliego=011"] used to return their sum.
func realPliegoFake(t *testing.T) *testutil.Fake {
	return &testutil.Fake{Routes: []testutil.Route{
		{Match: "&3=011&2=&", Reply: testutil.Static(testutil.Fixture(t, "pliego011_por_sector_2026.html"))},
		{Match: "&0=&3=&", Reply: testutil.Static(testutil.Fixture(t, "pliego_2026_extracto.html"))},
	}}
}

func TestBarePliegoFilterIsRejectedAsAmbiguous(t *testing.T) {
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).gasto()
	_, err := cmd.Run(context.Background(), testutil.Env(t, realPliegoFake(t)),
		testutil.Input(t, cmd, map[string]any{"by": "generica", "where": []string{"pliego=011"}, "year": 2026}), &testutil.Sink{})
	e := core.AsError(err)
	if codeOf(err) != core.CodeUsage || !strings.Contains(e.Message, "ambiguous") ||
		!strings.Contains(e.Hint, "sector=11 (SALUD)") || !strings.Contains(e.Hint, "sector=01 (PRESIDENCIA CONSEJO MINISTROS)") {
		t.Fatalf("got %v / hint %q", err, e.Hint)
	}
}

func TestEntidadesFilterCarriesTheSector(t *testing.T) {
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).entidades()
	sink := &testutil.Sink{}
	_, err := cmd.Run(context.Background(), testutil.Env(t, realPliegoFake(t)),
		testutil.Input(t, cmd, map[string]any{"text": "salud", "kind": "pliego", "year": 2026}), sink)
	if err != nil {
		t.Fatal(err)
	}
	if len(sink.Rows) != 1 {
		t.Fatalf("rows: %v", sink.Rows)
	}
	r := sink.Rows[0]
	if r["nombre"] != "M. DE SALUD" || r["filtro"] != "sector=11,pliego=011" || r["pim"] != 11859549475.0 {
		t.Fatalf("row: %v", r)
	}
}

func TestGroupingWithRepeatedCodesSaysSo(t *testing.T) {
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).gasto()
	sink := &testutil.Sink{}
	res, err := cmd.Run(context.Background(), testutil.Env(t, realPliegoFake(t)),
		testutil.Input(t, cmd, map[string]any{"by": "pliego", "year": 2026}), sink)
	if err != nil {
		t.Fatal(err)
	}
	rep, _ := res.Meta["codigos_repetidos"].([]string)
	if strings.Join(rep, ",") != "001,002,010,011" {
		t.Fatalf("codigos_repetidos = %v", res.Meta["codigos_repetidos"])
	}
	if len(res.Notes) == 0 || !strings.Contains(strings.Join(res.Notes, " "), "sector=… before pliego=…") {
		t.Fatalf("notes: %v", res.Notes)
	}
}

// A key that does not exist used to come back as ok:true with zero rows.
func TestNonexistentKeyIsNotFound(t *testing.T) {
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).gasto()
	fake := &testutil.Fake{Routes: []testutil.Route{
		{Match: "&0=&2=77&", Reply: testutil.Static(pageOf())}, // the drill-down: empty
		{Match: "&0=&2=&", Reply: testutil.Static(testutil.Fixture(t, "sector_E_2026.html"))},
	}}
	_, err := cmd.Run(context.Background(), testutil.Env(t, fake),
		testutil.Input(t, cmd, map[string]any{"by": "pliego", "where": []string{"sector=77"}, "year": 2026}), &testutil.Sink{})
	if codeOf(err) != core.CodeNotFound || !strings.Contains(err.Error(), "sector=77 does not exist") {
		t.Fatalf("got %v", err)
	}
	// A key that exists with nothing spent stays a valid empty result.
	_, err = cmd.Run(context.Background(), testutil.Env(t, &testutil.Fake{Routes: []testutil.Route{
		{Match: "&0=&2=01&", Reply: testutil.Static(pageOf())},
		{Match: "&0=&2=&", Reply: testutil.Static(testutil.Fixture(t, "sector_E_2026.html"))},
	}}), testutil.Input(t, cmd, map[string]any{"by": "pliego", "where": []string{"sector=01"}, "year": 2026, "type": "proyecto"}), &testutil.Sink{})
	if err != nil {
		t.Fatalf("existing key, empty result: %v", err)
	}
}

func TestUnknownNivelIsAUsageError(t *testing.T) {
	if _, err := BuildQuery(2026, "todo", "sector", [][2]string{{"nivel", "X"}}, 1, PageSize); codeOf(err) != core.CodeUsage {
		t.Fatalf("got %v", err)
	}
	if _, err := BuildQuery(2026, "todo", "sector", [][2]string{{"nivel", "regional"}}, 1, PageSize); err != nil {
		t.Fatal(err)
	}
}

// by=pliego without sector lists two entities under 011; the series used to
// key by code alone and chain them into one, computing a "variación" between
// M. DE SALUD and DESPACHO PRESIDENCIAL.
func TestSerieKeepsEntitiesWithTheSameCodeApart(t *testing.T) {
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "Navegar_7.aspx", Reply: testutil.Static(pageOf(
		line(0, "011", "DESPACHO PRESIDENCIAL", 42, 38),
		line(1, "011", "M. DE SALUD", 11859, 11227),
	))}}}
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).serie()
	sink := &testutil.Sink{}
	res, err := cmd.Run(context.Background(), testutil.Env(t, fake),
		testutil.Input(t, cmd, map[string]any{"by": "pliego", "from": 2025, "to": 2026}), sink)
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta["groups"] != 2 || len(sink.Rows) != 4 {
		t.Fatalf("groups=%v rows=%v", res.Meta["groups"], sink.Rows)
	}
	for _, r := range sink.Rows {
		if v, ok := r["variacion_pct"]; ok && v != 0.0 {
			t.Fatalf("variation across different entities: %v", r)
		}
	}
}
