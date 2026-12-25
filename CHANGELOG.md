# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org/).

## [Unreleased]

Accuracy audit against the live MEF sources (2026-12-25). No version bump.

### Fixed

- Pliego, provincia and tipo de recurso codes are only unique under their
  parent: `where=["pliego=011"]` summed M. DE SALUD and DESPACHO PRESIDENCIAL.
  Such a filter now fails with a usage error listing the options,
  `mef_entidades` returns `sector=11,pliego=011`, groupings with repeated codes
  say so in `meta.codigos_repetidos`, and `mef_serie` no longer chains two
  entities with the same code into one series.
- A filter key that does not exist (`sector=77`, `nivel=X`) returned an empty
  success; it is now `not_found` (or `usage` for nivel).
- Consulta Amigable years: 1999–2011 returned the navigator's error page as an
  empty result, and a year it does not list came back as the current year.
  The range is now 2012–current, the error page is an `api` error and the
  served year must match the requested one.
- `avance_pct` is null when there is no PIM (it read 0 %), and ranking by
  avance puts those rows last.
- Totals are rounded to the cent (JSON showed 270167218058.84003).
- The datastore's new HTTP 400 "Recurso o filtros invalidos" is a `usage`
  error listing the resource's columns, or `not_found` for an unknown
  resource, instead of "retry later"; `meta.total_registros` exposes the
  upstream row count.
- `mef --version` and the MCP `serverInfo.version` reported a Go
  pseudo-version (0.2.2-0.2026…) for builds from a checkout.
- Timeout hints are specific to the source; years are not printed as "2,024".

### Changed

- `mef doctor` adds a `fix` column and `Fix:` lines for every failing source,
  and checks that Consulta Amigable serves the current year.
- Docs re-verified live on 2026-12-25 (75 datasets, latencies, error shapes);
  Invierte.pe could not be reached that day and is documented as unverified.

## [0.2.1] - 2026-12-11

### Added

- Continuous integration on every push and pull request: build and tests on
  Linux, Windows and macOS; `go mod tidy -diff`, `gofmt`, `go vet` for all six
  release targets, `staticcheck`, the race detector and `govulncheck`.
- A tag-driven release workflow: pushing `vX.Y.Z` checks the tag against the
  code, runs GoReleaser into a draft GitHub release and builds the npm packages
  from the release archives. A dry-run workflow exercises the whole path in
  `--snapshot` mode without publishing. See `docs/RELEASING.md`.
- `tools/npmstage`, which assembles the npm packages from the GoReleaser
  archives after verifying their SHA-256, and `scripts/npm-pack.sh` /
  `scripts/npm-smoke.sh` around it.

### Fixed

- npm on macOS and Linux: the 0.2.0 platform packages store the binaries with
  mode 0644, so the launcher's spawn failed with EACCES. The launcher now
  restores the exec bit (and explains the fix if it cannot), and staged
  packages always carry 0755 binaries.
- The npm sources in `npm/` had drifted from the published package: the
  launcher (`bin/launch.js`, `bin/mef.js`) was git-ignored and the platform
  packages were declared under `@josetra44/` instead of the published
  `@josetra/`. Both are now versioned and tested against each other.
- File-system errors (a read-only `MEF_HOME`, a full disk) were reported as
  network failures (exit 6, "check connectivity") because `syscall.Errno`
  satisfies `net.Error`. They are now internal errors (exit 1).
- The CLI classified usage errors by searching the message for words such as
  "invalid argument", so an internal failure with that text exited 2 with a
  usage hint. Errors are now classified by origin: anything a command returns
  is typed when it leaves the command, and only cobra's own parsing errors
  become usage errors.
- `scripts/install.sh` was committed without the executable bit.

### Security

- Go toolchain pinned to 1.26.12 (`toolchain` in `go.mod`) and dependencies
  updated (`excelize` 2.11.1, `golang.org/x/net` 0.65.0 and the modules they
  pull in). `govulncheck` reported 10 reachable advisories before the update
  (3 in the standard library, 7 in `excelize`) and none after.

### Changed

- GoReleaser no longer runs `go mod tidy` during a release (it now only checks
  with `go mod tidy -diff`), builds with commit timestamps for reproducible
  archives, and creates the GitHub release as a draft. The Scoop manifest is
  uploaded only when a `SCOOP_BUCKET_TOKEN` secret exists.
- `httpx`: `Do`, `DoFresh` and `Stream` build the request URL in one function.
  `Stream` ignored the documented `_raw` (order-preserving query) convention
  and would have sent it as a literal `_raw=` parameter; no current caller
  streams with `_raw`, so this closes a trap rather than fixing a visible bug.

## [0.2.0] - 2026-10-03

Five new tools (16 in total), aimed at the two things the server could not do
before: let an agent navigate from a name to a query, and hand back a
deliverable instead of a table.

### Added

- **`mef_entidades`** — finds a sector, pliego, unidad ejecutora or
  municipalidad by name (accent- and case-insensitive, words in any order, or
  by code) and returns a ready-to-paste `filtro` such as `pliego=011`. Until
  now a named institution meant guessing codes or drilling blindly.
- **`mef_serie`** — the same grouping across a range of fiscal years, with
  year-on-year variation and per-year totals. Years are fetched concurrently;
  it replaces one `mef_gasto` call per year.
- **`mef_analizar`** — conclusions instead of rows: totals and overall avance,
  ranking with each row's share, concentration of the top five, laggards that
  do have budget, and rows with PIM and zero execution. Every figure is
  computed server-side, each finding carrying its own sentence.
- **`mef_reporte`** — writes the deliverable: an Excel workbook (sheet
  *Resumen* with indicators, findings and a native bar chart; *Datos* with the
  full table, frozen header and autofilter; *Fuente* with provenance), a
  self-contained HTML page (inline SVG chart, no external asset, prints to
  PDF) or a Markdown memo. Sources: `gasto`, `serie` or `sql`.
- **`mef_ayuda`** — maps a question in Spanish to the right tools with example
  arguments and the reason for the order; without a question it returns every
  playbook, which doubles as a map of the server. Local and instant.
- **Server-side sorting in `mef_gasto`**: `sort` (devengado, pim, avance,
  nombre…) with `desc`, so `sort` + `max` is a true top-N.
- `MEF_OUTPUT` to choose where reports are written (default
  `$MEF_HOME/output`); `mef cache path` prints it.
- New internal layers: `internal/analysis` (statistics and findings) and
  `internal/report` (xlsx/html/md writers and the SVG chart).

### Changed

- Reports and analyses run the existing commands through a capturing sink, so
  a report of spending is the output of `mef_gasto` rather than a second
  implementation that could disagree with it.
- The Consulta Amigable commands share one `fetchPage` primitive, so charset
  repair, error-page detection and URL shape cannot drift between them.

### Fixed

- Concentration of the top five was adding rounded shares, which could total
  100.1 %. It is now computed from the raw amounts.
- Multi-word entity searches matched nothing: the dimension-alias normaliser
  (which turns spaces into dashes) was being used on free text.

## [0.1.0] - 2026-09-11

### Added

- `mef` CLI and `mef-mcp` stdio server as two Go binaries built from one
  command registry: flags, MCP tool schemas and the `describe --json` manifest
  are derived from a single declaration per command.
- **Consulta Amigable** module (`mef amigable gasto`, `mef_gasto`): daily
  budget execution — PIA, PIM, certificación, compromiso, devengado, girado,
  avance % — for 1999–today, grouped and filtered by 29 dimensions, through
  the navigator's stateless export URL. Handles the service's mixed
  UTF-8/Windows-1252 responses and budget-less time dimensions.
- **Datos Abiertos** module: catalog search, dataset detail, datastore reads
  with exact-match filters (errors list the valid columns), streaming file
  downloads.
- **Invierte.pe / SSI** module: project sheet by CUI or SNIP, name search, and
  execution by executor, year, month, funding source and classifier, plus SEACE
  contracts and InfoObras works.
- Local SQLite store (pure Go, no CGO): `mef sync`, read-only `mef sql`,
  `mef tablas` with column profiling and provenance.
- ARSENAL-SPEC contract: five output formats, JSON envelope, seven exit codes,
  cross-process disk cache with `--refresh`/`--no-cache`, `--all`/`--max`,
  `mef doctor`.
- MCP resources (`mef://guia`, `mef://dimensiones`, `mef://catalogo`) and
  prompts (`analisis_ejecucion_presupuestal`, `ficha_inversion`,
  `comparar_regiones`).
