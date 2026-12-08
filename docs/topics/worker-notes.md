# Worker notes · Slice 1 (topics + base del proyecto)

Autor: Worker Agent. Desviaciones, interpretaciones y observaciones respecto de [`plan.md`](plan.md) y [`../contract.md`](../contract.md). Ninguna cambia el contrato HTTP.

## Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| T-D1 | Tarea 11: README al final del slice 1 y ampliado en el slice 2. | Un único commit `docs: README` al final, cubriendo ambos slices. | Evitar reescribir el README dos veces; el orden de trabajo pedido al Worker agrupa el empaquetado al final. |
| T-D2 | §5.4 no especifica qué hacer si el proveedor devuelve un error que no es `*bibleapi.Error`. | Se trata como `502 PROVIDER_ERROR` con `reason: "network"` (nunca `500`). | Lectura más segura: es un fallo del proveedor, no del servidor. |
| T-D3 | §5.6: `cmd/fakeprovider` lee las variables de entorno. | El parseo vive en `fakeprovider.ConfigFromEnv` (con tests); valores inválidos terminan el proceso con código 1. | Testeable sin red. |
| T-D4 | §6 contrato: validación de `PORT` / `BIBLE_API_BASE_URL`. | Además: `PORT` debe estar en 1–65535; la URL debe tener host; una variable vacía equivale a no definida. | Lectura estricta de "valores inválidos". |
| T-D5 | §5.7 compose. | Se añadió `name: innovasis-bible-api` en `docker-compose.yml`. | Nombres de contenedores y del volumen estables independientemente del nombre del directorio del clon. |
| T-D6 | §5.7 `.dockerignore`. | También excluye `docs/`, `*.md`, `Dockerfile`, `docker-compose.yml`, `tmp/`, `bin/`. | Contexto de build mínimo; no afecta al binario. |
| T-D7 | §4.1 `LookupBook`. | No recorta espacios (`" Juan"` no existe); acentos obligatorios (`"Isaías"`/`"isaías"`, no `"isaias"`). | Coincide con el contrato ("nombre canónico o slug, sin distinguir mayúsculas"). |

## Observaciones de verificación

- **Windows / Smart App Control**: en la máquina de desarrollo, la política de control de aplicaciones de Windows bloqueó la ejecución de algunos binarios de test compilados localmente (`app.test.exe: An Application Control policy has blocked this file`). Por eso, la verificación previa a cada commit fue `gofmt -l .` + `go build ./...` + `go vet ./...` en local y `go vet ./... && go test -race -count=1 ./...` dentro de `golang:1.27` (Docker). Es un problema del entorno, no del código; en equipos sin esa política `go test ./...` funciona en local.
- Prueba manual con Docker Compose (perfil `fake`): M-T-1…M-T-9 verificados. M-T-7 (sin perfil, proveedor real) → `502` `reason: "network"`, como documenta el contrato.
- Con el contenedor `fakeprovider` **detenido** (`docker compose stop fakeprovider`), `/topics/{id}/verses` responde `504 PROVIDER_TIMEOUT` en vez de `502 network`: la resolución DNS de un servicio detenido dentro de la red de compose no falla de inmediato y consume el plazo total. Es coherente con la precedencia del contrato (E11 si el plazo ya venció).

## Correcciones tras la revisión

Ronda de correcciones de la revisión `ae3e553`, según el plan y el contrato actualizados en `7118bd2`. Un commit `fix:` por hallazgo.

| ID | Commit | Cambio | Pruebas y verificación |
|---|---|---|---|
| T-01 | `76b393e` fix(topics): require exact verse range from provider (T-01) | `bibleapi.decodeVerses` exige exactamente `from..to`: sin huecos, extras ni repetidos; un objeto sólo vale si `from == to`. Cualquier otro caso → `502 PROVIDER_ERROR` con `reason:"invalid_payload"`, nunca una lista incompleta. Se quitó el `slog.Warn` de rango incompleto. | U-API-3 reescrito (`TestShapeVersusCount`), U-API-9 (`TestExactRange`, 11 casos inválidos y el rango exacto desordenado), `TestT01PartialRange` (el reproductor de `review.md`, caja negra), I-T-18 e I-T-19. |
| T-02 | `9a2a89f` fix(app): disable trailing-slash and fixed-path redirects (T-02) | `RedirectTrailingSlash = false` y `RedirectFixedPath = false` (este ya era `false` por defecto; se fija para documentar la intención). | I-T-20 (además `HEAD`/`POST` con barra final, `/Health` y `/api/v1/topics/SOUL/verses` → `404 TOPIC_NOT_FOUND`), I-F-19 en favoritos; README M-T-11 y M-F-13. |
| T-03 | `7c3a226` fix(docker): healthcheck uses configured PORT (T-03) | `HEALTHCHECK … CMD wget -qO- "http://localhost:${PORT:-8080}/health" \|\| exit 1` en forma *shell*. | M-T-12: con `PORT=9090` el contenedor pasa a `healthy` en ~6 s y `curl -s localhost:9090/health` → `{"status":"ok"}`; sin `PORT`, también `healthy`. Contraprueba: el healthcheck anterior (8080 fijo, vía `--health-cmd`) con `PORT=9090` → `unhealthy`. |
| T-04 | `5a3767f` fix(readme): docker test command for Git Bash, PowerShell and Linux/macOS (T-04) | README: comando Docker de tests por terminal: Linux/macOS (`"$PWD"`), Git Bash (`MSYS_NO_PATHCONV=1` y `"$(pwd -W)"`) y PowerShell (`"${PWD}:/src"`). | Ejecutados aquí, tal cual están en el README: Git Bash → 8 paquetes `ok`; PowerShell → 8 paquetes `ok`. La variante de Linux/macOS no se puede ejecutar en esta máquina (Windows); es el comando original sin cambios. Comprobado que esa variante, escrita en Git Bash, falla con `the working directory 'C:/Program Files/Git/src' is invalid`. |
| T-05 | `199f8e2` fix(readme): keep PowerShell provider variables from leaking into M-T-7 (T-05) | README: en PowerShell, `Remove-Item Env:BIBLE_API_BASE_URL` al terminar la demo, y antes de cambiar de variante (sobre todo antes de M-T-7) `docker compose --profile fake down` + `Remove-Item Env:BIBLE_API_BASE_URL, Env:FAKE_PROVIDER_DELAY, Env:FAKE_PROVIDER_FAIL_STATUS -ErrorAction SilentlyContinue`. Variantes de PowerShell equivalentes a las de bash, y la comprobación con `docker compose config`. | En PowerShell 5.1: con la variable definida, `docker compose config` resuelve `BIBLE_API_BASE_URL: http://fakeprovider:8081`; tras la línea `Remove-Item` del README (con dos de las tres variables ausentes), `https://bible-api.deno.dev`. |
| F-02 (compartido) | `c77f5de` fix(favorites): accept only verses returned by the API (F-02) | `Catalog.HasVerse(book, chapter, verse)`: recorrido lineal, compara `Slug`, capítulo y `From <= verse <= To`, sin versión. `*topics.Catalog` satisface `favorites.CatalogLookup` sin importar `favorites`. | U-CAT-4 (`TestCatalogHasVerse`): los casos del plan y, sobre todos los libros, capítulos y versículos 1–176, exactamente las 33 tuplas del catálogo. |

### Desviaciones de esta ronda

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| T-C1 | §6.1, tarea 12: asunto `fix(bibleapi): reject incomplete or inexact ranges (T-01)`. | Asunto `fix(topics): require exact verse range from provider (T-01)`. | Es el ejemplo literal del coordinador para esta ronda. El cambio es el mismo. |
| T-C2 | §6.1, tarea 15: commit propio `feat(topics): Catalog.HasVerse for favorites (F-02)`. | `HasVerse` y U-CAT-4 van en el commit `fix:` de F-02. | El coordinador pidió un único commit `fix:` por hallazgo. El orden se respeta: `HasVerse` llega junto con su único consumidor. |
| T-C3 | I-T-18: proveedor que en `nvi` omite el último versículo de cada rango. | Tabla de 6 mutaciones en `nvi` (omite el último, el primero, hueco, sobra uno, repetido, objeto para un rango) × 5 temas. En cada caso: `nvi` → `502 invalid_payload` sin `verses`, `rv1960` → `200` con el total de §4.2, y nunca dos `200` con tuplas distintas. | Cubre la propiedad pedida ("rv1960 y nvi nunca devuelven referencias distintas") con todas las formas de rango inexacto, no sólo una. |
| T-C4 | — | Pruebas extra: `TestRewritingProviderIdentity` comprueba que el proveedor que reescribe respuestas (usado por I-T-18/I-T-19) es fiel cuando no cambia nada, para que esas pruebas no pasen por un defecto del propio proveedor de prueba. | Validez de las pruebas. |

Contrapruebas de mutación (cambio revertido después de cada una): sin la comprobación de cantidad de T-01 fallan U-API-3, U-API-9, `TestT01PartialRange`, I-T-18 e I-T-19; con `RedirectTrailingSlash = true` fallan I-T-20 e I-F-19 (301); con `HasVerse` usando `verse < r.To` fallan U-CAT-4, I-F-22 y las pruebas de integración que guardan `Juan 15:16`.

Verificación final con Docker Compose (perfil `fake`, imágenes construidas desde `199f8e2`): `api` pasó a `healthy` a los 4 s con el healthcheck nuevo. T-02: `GET /api/v1/topics/`, `/api/v1/topics/soul/verses/`, `/health/` y `/API/v1/topics`, y `POST /api/v1/favorites/` → `404 ROUTE_NOT_FOUND` con `Content-Type: application/json; charset=utf-8` y sin `Location`. T-01 con el proveedor falso, que devuelve rangos exactos: `soul` 5, `election` 6, `baptism` 5, `holy-supper` 11 y `clothing` 6 versículos, iguales en `rv1960` y `nvi`. Al terminar se eliminaron los contenedores, la red, el volumen y las imágenes del proyecto (`docker compose --profile fake down -v --rmi local`), además de las dos imágenes de la primera ronda que llevaban el nombre del directorio (`scratch-2026-12-07-5cfc3b-*`, anteriores a `name:` en compose).
