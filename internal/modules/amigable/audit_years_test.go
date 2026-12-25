package amigable

import (
	"context"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/core"
	"github.com/JOSETRA44/mef-mcp/internal/testutil"
)

// Captured 2026-12-25 from Navegar_7.aspx?…&y=2010: for 1999–2011 the
// navigator answers with its friendly error page, which used to parse as an
// empty, successful result.
func TestNavigatorErrorPageIsAnError(t *testing.T) {
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "Navegar_7.aspx", Reply: testutil.Static(testutil.Fixture(t, "error_y2010.html"))}}}
	m := &Module{Endpoint: "https://fake/Navegar_7.aspx"}
	q, _ := BuildQuery(2026, "todo", "nivel", nil, 1, PageSize)
	_, _, err := m.fetchPage(context.Background(), testutil.Env(t, fake), q)
	if codeOf(err) != core.CodeAPI || !strings.Contains(err.Error(), "col8 is neither a DataColumn") {
		t.Fatalf("want an api error carrying the navigator's message, got %v", err)
	}
}

func TestYearsBeforeNavegar7AreRejected(t *testing.T) {
	cmd := New().gasto()
	for _, y := range []int{1999, 2005, 2011} {
		_, err := cmd.Run(context.Background(), testutil.Env(t, &testutil.Fake{}), testutil.Input(t, cmd, map[string]any{"year": y}), &testutil.Sink{})
		if codeOf(err) != core.CodeUsage {
			t.Fatalf("year %d: got %v", y, err)
		}
		if e := core.AsError(err); !strings.Contains(e.Hint, "2012") {
			t.Fatalf("year %d: hint must give the supported range: %q", y, e.Hint)
		}
	}
}

// The navigator answers a year it does not list with the current one (y=2027
// and y=1998 both came back with ano = "2026" on 2026-12-25). The real 2026
// page served for a 2025 request must not be reported as 2025.
func TestServedYearMustMatchRequestedYear(t *testing.T) {
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "Navegar_7.aspx", Reply: testutil.Static(testutil.Fixture(t, "nivel_2026.html"))}}}
	m := &Module{Endpoint: "https://fake/Navegar_7.aspx"}
	q, _ := BuildQuery(2025, "todo", "nivel", nil, 1, PageSize)
	if _, _, err := m.fetchPage(context.Background(), testutil.Env(t, fake), q); codeOf(err) != core.CodeAPI || !strings.Contains(err.Error(), "served year 2026") {
		t.Fatalf("got %v", err)
	}
	q.Year = 2026
	if pg, _, err := m.fetchPage(context.Background(), testutil.Env(t, fake), q); err != nil || pg.Year != 2026 || len(pg.Lines) != 3 {
		t.Fatalf("matching year: %+v %v", pg, err)
	}
}
