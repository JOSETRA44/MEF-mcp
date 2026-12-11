# Cómo se publica una versión

Una versión sale de **una etiqueta `vX.Y.Z`** y de nada más. El flujo crea el release de GitHub como **borrador** y prepara los paquetes npm; hacer pública cada cosa es un paso explícito de quien mantiene el proyecto.

## 1. Preparar la versión (en un PR)

Cambia el número en los cuatro sitios que lo declaran:

| Archivo | Qué cambiar |
|---|---|
| `internal/version/version.go` | `const Version = "X.Y.Z"` |
| `server.json` | `version` y `packages[0].version` |
| `npm/package.json` | `version` y las seis `optionalDependencies` |
| `CHANGELOG.md` | Convierte `## [Unreleased]` en `## [X.Y.Z] - AAAA-MM-DD` |

`go test ./...` falla si no coinciden (`internal/meta` y `tools/npmstage`). El PR debe pasar **CI** y **Release dry run**: este último construye los 12 binarios con GoReleaser en modo `--snapshot`, arma los paquetes npm y prueba la instalación con `npm` sin publicar nada.

## 2. Etiquetar

Con el PR ya fusionado en `main`:

```bash
git switch main && git pull
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

El workflow **Release** (`.github/workflows/release.yml`):

1. Comprueba que la etiqueta coincide con `internal/version/version.go`.
2. Ejecuta GoReleaser: `go mod tidy -diff` y `go test ./...`, compila `mef` y `mef-mcp` para Windows, macOS y Linux (amd64 y arm64), genera los archivos y `checksums.txt`, y crea el **release en borrador**.
3. Arma los siete paquetes npm a partir de esos mismos archivos (`scripts/npm-pack.sh`, que usa `tools/npmstage` y verifica cada SHA-256), comprueba que la instalación con npm arranca ambos binarios (`scripts/npm-smoke.sh`) y los guarda como artefacto `npm-packages-vX.Y.Z`.

## 3. Publicar el release de GitHub

Revisa el borrador en *Releases* (notas, archivos, checksums) y pulsa **Publish release**. Desde ese momento `scripts/install.sh --release` y `scripts/install.ps1 -FromRelease` lo encuentran (ambos usan el último release publicado; los borradores no cuentan).

## 4. Publicar en npm (trusted publishing)

Con el release de GitHub ya publicado, ejecuta el workflow **Publish npm**
(`.github/workflows/publish-npm.yml`) desde Actions indicando la versión.
Descarga los archivos del release, arma los siete paquetes, los prueba y los
publica con *trusted publishing* de npm (OIDC, sin token guardado). Cada
paquete debe listar ese workflow como trusted publisher en npmjs.com:
organización `JOSETRA44`, repositorio `MEF-mcp`, workflow `publish-npm.yml`
y **sin nombre de entorno**.

## 5. Registro MCP

Con la versión ya en npm, publica `server.json` con `mcp-publisher publish`. El registro comprueba que `mcpName` del paquete npm coincide con `name` de `server.json`.

## Por qué así

- **Borrador primero.** Una etiqueta empujada por error no publica nada.
- **npm sale de los archivos del release.** En 0.2.0 los paquetes npm se armaron aparte y los binarios quedaron sin permiso de ejecución, así que `npx mef-mcp` no arrancaba en macOS ni Linux. Ahora npm recibe exactamente los binarios del release, con checksum verificado y modo 0755, y una prueba de humo lo confirma antes de guardarlos.
- **npm se publica con trusted publishing** desde GitHub Actions, sin token guardado; el disparo sigue siendo explícito y posterior a publicar el release.
- **Scoop es opcional.** El manifiesto para `JOSETRA44/scoop-bucket` solo se sube si existe ese repositorio y el secreto `SCOOP_BUCKET_TOKEN`; sin él, GoReleaser lo omite y el release no falla.
