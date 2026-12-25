package datosabiertos

import (
	"context"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/core"
	"github.com/JOSETRA44/mef-mcp/internal/testutil"
)

// Since late 2026 the wrapper answers both an unknown column and an unknown
// resource with HTTP 400 {"oCod":"400","oDes":"Recurso o filtros invalidos"}
// (bodies captured 2026-12-25, srcIP redacted). That used to surface as an
// api error, exit 1, hint "retry later" — for what is a caller mistake.
func ds400(t *testing.T, name string, okSample bool) *testutil.Fake {
	routes := []testutil.Route{}
	if okSample {
		// The explaining request: no filters, limit 1.
		routes = append(routes, testutil.Route{Match: "limit=1&offset=0&resource_id=", Reply: testutil.Static(testutil.Fixture(t, "datastore_ok_2filas.json"))})
	}
	routes = append(routes, testutil.Route{Match: "datastore", Status: 400, Reply: testutil.Static(testutil.Fixture(t, name))})
	return &testutil.Fake{Routes: routes}
}

func TestDatastore400UnknownColumnIsUsageWithColumns(t *testing.T) {
	cmd := fakeModule().consultar()
	_, err := cmd.Run(context.Background(), testutil.Env(t, ds400(t, "datastore_400_columna.json", true)),
		testutil.Input(t, cmd, map[string]any{"resource_id": rid, "filter": []string{"NOEXISTE=1"}}), &testutil.Sink{})
	e := core.AsError(err)
	if e == nil || e.Code != core.CodeUsage || !strings.Contains(e.Hint, "NIVEL_GOBIERNO") || !strings.HasPrefix(e.Hint, "Valid columns:") {
		t.Fatalf("got %v / %q", err, e.Hint)
	}
}

func TestDatastore400UnknownResourceIsNotFound(t *testing.T) {
	cmd := fakeModule().consultar()
	const missing = "00000000-0000-4000-8000-000000000000"
	_, err := cmd.Run(context.Background(), testutil.Env(t, ds400(t, "datastore_400_recurso.json", false)),
		testutil.Input(t, cmd, map[string]any{"resource_id": missing}), &testutil.Sink{})
	if e := core.AsError(err); e == nil || e.Code != core.CodeNotFound || !strings.Contains(e.Message, "does not exist") {
		t.Fatalf("got %v", err)
	}
	// With filters too: the explaining request also fails, so it is the resource.
	_, err = cmd.Run(context.Background(), testutil.Env(t, ds400(t, "datastore_400_recurso.json", false)),
		testutil.Input(t, cmd, map[string]any{"resource_id": missing, "filter": []string{"SECTOR=01"}}), &testutil.Sink{})
	if e := core.AsError(err); e == nil || e.Code != core.CodeNotFound {
		t.Fatalf("filtered: got %v", err)
	}
}

func TestConsultarReportsUpstreamTotal(t *testing.T) {
	cmd := fakeModule().consultar()
	fake := &testutil.Fake{Routes: []testutil.Route{{Match: "datastore", Reply: testutil.Static(testutil.Fixture(t, "datastore_ok_2filas.json"))}}}
	sink := &testutil.Sink{}
	res, err := cmd.Run(context.Background(), testutil.Env(t, fake), testutil.Input(t, cmd, map[string]any{"resource_id": rid, "page_size": 2}), sink)
	if err != nil {
		t.Fatal(err)
	}
	if res.Meta["total_registros"] != 7810490 || len(sink.Rows) != 2 {
		t.Fatalf("meta=%v rows=%d", res.Meta, len(sink.Rows))
	}
}
