package meta

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"testing"

	"github.com/JOSETRA44/mef-mcp/internal/modules"
	"github.com/JOSETRA44/mef-mcp/internal/modules/amigable"
	"github.com/JOSETRA44/mef-mcp/internal/version"
)

// The figures the docs state must match what the repository can check: the
// catalog fixture captured live (getDatasets page 1, 2026-12-25), the
// dimension table and the tool registry. The 2026-12-25 audit found the
// docs still saying 74 datasets after MEF had published a 75th; recapturing
// the fixture now forces the docs to follow.
func TestDocumentedCountsMatchTheirSources(t *testing.T) {
	var cat struct {
		CountTotal string `json:"countTotal"`
	}
	if err := json.Unmarshal([]byte(read(t, "internal/modules/datosabiertos/testdata/search_catalogo_p1.json")), &cat); err != nil {
		t.Fatal(err)
	}
	readme, sources := read(t, "README.md"), read(t, "docs/SOURCES.md")
	if want := "(" + cat.CountTotal + " datasets"; !strings.Contains(readme, want) {
		t.Errorf("README must state the catalog size %q", want)
	}
	if want := "**" + cat.CountTotal + " datasets"; !strings.Contains(sources, want) {
		t.Errorf("SOURCES.md must state the catalog size %q", want)
	}
	for _, c := range modules.Registry().Commands() {
		if c.Tool == "mef_datos_buscar" && !strings.Contains(c.Summary+c.Description, cat.CountTotal+" datasets") {
			t.Errorf("mef_datos_buscar description must state %s datasets", cat.CountTotal)
		}
	}
	for _, stale := range []string{"74 datasets", "1999–hoy", "desde 1999 hasta hoy", "mef 0.2.0\n", "todavía no hay etiquetas", "Aún no hay releases"} {
		if strings.Contains(readme, stale) {
			t.Errorf("README still claims %q", stale)
		}
	}
	if want := fmt.Sprintf("Las %d dimensiones", len(amigable.Dimensions)); !strings.Contains(readme, want) {
		t.Errorf("README must say %q", want)
	}
	if want := fmt.Sprintf("con %d tools MCP", len(modules.Registry().Tools())); !strings.Contains(readme, want) {
		t.Errorf("README must say %q", want)
	}
	if m := regexp.MustCompile(`badge/version-([0-9.]+)-`).FindStringSubmatch(readme); m == nil || m[1] != version.Version {
		t.Errorf("README version badge %v != %s", m, version.Version)
	}
}

// A bare pliego filter mixes entities (011 = M. DE SALUD + DESPACHO
// PRESIDENCIAL): no user-facing text may recommend one.
func TestNoDocRecommendsABarePliegoFilter(t *testing.T) {
	bare := regexp.MustCompile(`(^|[^,\w])pliego=\d{3}`)
	for _, rel := range []string{"README.md", "skills/mef/SKILL.md"} {
		for i, line := range strings.Split(read(t, rel), "\n") {
			if bare.MatchString(line) && !strings.Contains(line, "ambiguous") && !strings.Contains(line, "a secas") {
				t.Errorf("%s:%d recommends a bare pliego filter: %s", rel, i+1, line)
			}
		}
	}
	for _, c := range modules.Registry().Commands() {
		for _, ex := range c.Examples {
			if bare.MatchString(ex) {
				t.Errorf("%s example uses a bare pliego filter: %s", c.Name(), ex)
			}
		}
	}
}
