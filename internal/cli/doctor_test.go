package cli_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/testutil"
)

// Every degraded source must come with the action that fixes it, in the row
// and on stderr. Observed 2026-12-25: ofi5.mef.gob.pe (Invierte.pe) closed
// the connection with an empty reply from this environment while the other
// three sources answered.
func TestDoctorGivesAFixForEachFailure(t *testing.T) {
	fake := &testutil.Fake{Routes: []testutil.Route{
		{Match: "Navegar_7.aspx", Reply: testutil.Static(fixture(t, "internal/modules/amigable/testdata/nivel_2026.html"))},
		{Match: "getDatasets", Reply: testutil.Static(fixture(t, "internal/modules/datosabiertos/testdata/search_deuda.json"))},
		{Match: "datastore_search", Reply: testutil.Static(fixture(t, "internal/modules/datosabiertos/testdata/datastore_3.json"))},
		// no route for ofi5: the fake answers with a network error
	}}
	r := run(t, fake, "doctor", "-f", "json")
	var env struct {
		Rows []map[string]any `json:"rows"`
	}
	if err := json.Unmarshal([]byte(r.stdout), &env); err != nil {
		t.Fatalf("%v\n%s", err, r.stdout)
	}
	seen := 0
	for _, row := range env.Rows {
		fix, _ := row["fix"].(string)
		switch row["source"] {
		case "invierte":
			seen++
			if row["ok"] != false || !strings.Contains(fix, "proxy") || !strings.Contains(fix, "mef_inversion_") {
				t.Fatalf("invierte row: %v", row)
			}
		default:
			if row["ok"] != true || fix != "" {
				t.Fatalf("healthy row must not carry a fix: %v", row)
			}
		}
	}
	if seen != 1 || !strings.Contains(r.stderr, "invierte:") || !strings.Contains(r.stderr, "Fix:") {
		t.Fatalf("stderr: %s", r.stderr)
	}
}

// Every January the navigator keeps serving the previous year for y=<new
// year>; doctor must say so instead of reporting the source healthy.
func TestDoctorFlagsAYearNotServedYet(t *testing.T) {
	stale := strings.Replace(string(fixture(t, "internal/modules/amigable/testdata/nivel_2026.html")), `ano = "2026"`, `ano = "2025"`, 1)
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "Navegar_7.aspx", Reply: testutil.Static([]byte(stale))}}}
	r := run(t, fake, "doctor", "-f", "json")
	if !strings.Contains(r.stdout, "does not serve 2026 yet") || !strings.Contains(r.stdout, "--year with the previous year") {
		t.Fatalf("%s", r.stdout)
	}
}
