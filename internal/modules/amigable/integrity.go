package amigable

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/JOSETRA44/mef-mcp/internal/core"
)

// Some navigator codes are only unique inside a parent dimension. Verified
// live on 2026-12-25 by grouping each dimension for the whole country:
//
//   - pliego codes repeat across sectors: 26 codes in 2026, among them 010
//     (M. DE EDUCACION and DIRECCION NACIONAL DE INTELIGENCIA) and 011 (M. DE
//     SALUD and DESPACHO PRESIDENCIAL). where=["pliego=011"] silently summed
//     both: PIM 11,901,795,845 against M. DE SALUD's 11,859,549,475;
//   - provincia codes repeat across departamentos (01, 02, … in each one);
//   - tipo de recurso codes repeat across rubros (A, B, C…).
//
// The navigator itself only reaches these through their parent, so the
// parent is what makes a filter mean one entity.
var parentOf = map[int]int{3: 2, 6: 5, 17: 15}

// validNivel are the only keys of dimension 1.
var validNivel = map[string]bool{"E": true, "R": true, "M": true}

func hasDim(fs []Filter, code int) bool {
	for _, f := range fs {
		if f.Dim.Code == code {
			return true
		}
	}
	return false
}

// listing groups dim under the given filters for a year, every spending
// type, so it answers "which keys exist here", not "which ones have projects".
func (m *Module) listing(ctx context.Context, env *core.Env, year int, filters []Filter, dim Dimension, maxPages int) ([]Line, bool, error) {
	q := Query{Year: year, Tipo: "todo", Filters: filters, GroupBy: dim, Page: 1, PageSize: PageSize}
	lines, _, _, trunc, err := m.fetchAll(ctx, env, q, maxPages)
	return lines, trunc, err
}

// checkAmbiguous rejects a query whose result would add up several
// entities that share a code because the code's parent dimension is not
// fixed. It groups the parent under the full filter path (one cached request
// per missing parent, none when the parent is present): more than one parent
// row means the filtered figures mix entities. A later filter that is unique
// on its own (e.g. ejecutora) leaves a single parent row and passes.
func (m *Module) checkAmbiguous(ctx context.Context, env *core.Env, q Query) error {
	checked := map[int]bool{}
	for i, f := range q.Filters {
		pc, ok := parentOf[f.Dim.Code]
		if !ok || checked[pc] || hasDim(q.Filters[:i], pc) || q.GroupBy.Code == pc {
			// Grouping by the parent already separates the entities row by row.
			continue
		}
		checked[pc] = true
		parent, _ := Lookup(fmt.Sprint(pc))
		lines, _, err := m.listing(ctx, env, q.Year, q.Filters, parent, 1)
		if err != nil {
			return err
		}
		if len(lines) > 1 {
			opts := make([]string, 0, len(lines))
			for _, l := range lines {
				opts = append(opts, fmt.Sprintf("%s=%s (%s)", parent.Alias, l.Code, l.Name))
			}
			return core.Usagef(
				fmt.Sprintf("Put the %s first, e.g. where=[\"%s=%s\",\"%s=%s\"]. Options: %s.",
					parent.Alias, parent.Alias, lines[0].Code, f.Dim.Alias, f.Value, strings.Join(opts, "; ")),
				"%s=%s is ambiguous in %d: it names %d different entities, one per %s", f.Dim.Alias, f.Value, q.Year, len(lines), parent.Alias)
		}
	}
	return nil
}

// checkExists explains an empty result: it walks the filters in order and
// fails on the first key that does not exist under the ones before it.
// Only called when a filtered query returned no rows, so a valid query pays
// nothing. If every key exists, the empty result is genuine.
func (m *Module) checkExists(ctx context.Context, env *core.Env, q Query) error {
	for i, f := range q.Filters {
		lines, trunc, err := m.listing(ctx, env, q.Year, q.Filters[:i], f.Dim, 5)
		if err != nil {
			return err
		}
		found := false
		for _, l := range lines {
			if l.Code == f.Value {
				found = true
				break
			}
		}
		if !found && !trunc {
			scope := ""
			if i > 0 {
				scope = " under " + describeFilters(q.Filters[:i])
			}
			return core.NotFoundf(
				fmt.Sprintf("Keys are the \"codigo\" column of by=%s%s; mef_entidades finds them by name.", f.Dim.Alias, scope),
				"%s=%s does not exist in %d%s", f.Dim.Alias, f.Value, q.Year, scope)
		}
	}
	return nil
}

func describeFilters(fs []Filter) string {
	parts := make([]string, len(fs))
	for i, f := range fs {
		parts[i] = f.Dim.Alias + "=" + f.Value
	}
	return strings.Join(parts, ",")
}

// repeatedCodes lists codes that appear on more than one row of a grouping.
func repeatedCodes(counts map[string]int) []string {
	var out []string
	for c, n := range counts {
		if n > 1 {
			out = append(out, c)
		}
	}
	sort.Strings(out)
	return out
}

// repeatedNote tells the reader that a code column is not a key.
func repeatedNote(g Dimension, codes []string) string {
	shown := codes
	if len(shown) > 5 {
		shown = shown[:5]
	}
	more := ""
	if len(codes) > len(shown) {
		more = fmt.Sprintf(" and %d more", len(codes)-len(shown))
	}
	fix := "they are different entities"
	if pc, ok := parentOf[g.Code]; ok {
		parent, _ := Lookup(fmt.Sprint(pc))
		fix += fmt.Sprintf("; to filter on one, put %s=… before %s=…", parent.Alias, g.Alias)
	}
	return fmt.Sprintf("codes repeat in this grouping (%s%s): %s", strings.Join(shown, ", "), more, fix)
}
