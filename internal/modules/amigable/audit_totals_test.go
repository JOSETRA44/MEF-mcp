package amigable

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/testutil"
)

// Live page of 2026-12-25 (cut-off 2026-12-23). The navigator's own TOTAL row
// (code 0, captured the same day) reads
// /257561619143/305591512374/283745068989.62/278267875805.85/270167218058.84/263275816475.82/293112378013.57;
// mef_gasto's totales must equal it to the cent, and the JSON must not carry
// float residue such as 270167218058.84003.
func TestTotalsMatchNavigatorTotalRowToTheCent(t *testing.T) {
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "Navegar_7.aspx", Reply: testutil.Static(testutil.Fixture(t, "nivel_2026_corte_2026-12-23.html"))}}}
	cmd := (&Module{Endpoint: "https://fake/Navegar_7.aspx"}).gasto()
	res, err := cmd.Run(context.Background(), testutil.Env(t, fake), testutil.Input(t, cmd, map[string]any{"by": "nivel", "year": 2026}), &testutil.Sink{})
	if err != nil {
		t.Fatal(err)
	}
	tot := res.Data.(map[string]any)["totales"].(Line)
	want := Line{PIA: 257561619143, PIM: 305591512374, CompAnual: 283745068989.62, CompMensual: 278267875805.85,
		Devengado: 270167218058.84, Girado: 263275816475.82, Certificado: 293112378013.57, AvancePct: 88.4}
	if tot.PIA != want.PIA || tot.PIM != want.PIM || tot.CompAnual != want.CompAnual || tot.CompMensual != want.CompMensual ||
		tot.Devengado != want.Devengado || tot.Girado != want.Girado || tot.Certificado != want.Certificado || tot.AvancePct != want.AvancePct {
		t.Fatalf("totales %+v\nwant     %+v", tot, want)
	}
	b, _ := json.Marshal(tot)
	if strings.Contains(string(b), "84003") || !strings.Contains(string(b), `"devengado":270167218058.84`) {
		t.Fatalf("json: %s", b)
	}
	if res.Meta["last_updated"] != "2026-12-23" {
		t.Fatalf("last_updated %v", res.Meta["last_updated"])
	}
}
