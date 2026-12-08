# Slice 1 · Catálogo de temas y versículos por tema

Autor: Planner Agent. Estado: listo para implementar. Contrato: [`docs/contract.md`](../contract.md).

## 1. Objetivo

Exponer el catálogo local de cinco temas y, para cada tema, los versículos de sus referencias obtenidos de Bible API (Atticus64) en `rv1960` (por defecto) o `nvi`, con errores documentados ante entradas inválidas, temas inexistentes, fallos del proveedor y tiempos de espera. Este slice además deja la **base del proyecto** (módulo, configuración, sobre de errores, router, health, proveedor falso, Docker, README) sobre la que se apoya el slice de favoritos.

Criterios cubiertos: **AC1**, **AC3** (parte de temas/proveedor), **AC5** (parte de contrato/README/Docker).

## 2. Alcance

Dentro:

- Esqueleto Go: `go.mod` (módulo `innovasis-bible-api`, `go 1.27`), `cmd/api/main.go`, `internal/config`, `internal/apierr`, `internal/app` (router).
- `GET /health`, `GET /api/v1/topics`, `GET /api/v1/topics/{topicId}/verses`.
- Registro de los 66 libros (`internal/bible`) — compartido con favoritos para validar libro/capítulo.
- Cliente del proveedor (`internal/bibleapi`) con manejo de las dos formas de respuesta (objeto/array).
- Proveedor falso (`internal/fakeprovider` + `cmd/fakeprovider`) con **texto de marcador**, nunca texto bíblico real.
- `Dockerfile`, `docker-compose.yml`, `.dockerignore`, `.gitattributes`, `README.md` (secciones base).

Fuera (slice 2): favoritos, archivo JSON, volumen de datos (el Dockerfile se amplía en el slice 2).

## 3. Extracto del contrato

Ver detalles y ejemplos en [`docs/contract.md`](../contract.md) §2.1–2.3 y §5.

| Endpoint | Éxito | Errores |
|---|---|---|
| `GET /health` | `200 {"status":"ok"}` | — |
| `GET /api/v1/topics` | `200 {"topics":[…]}` | — |
| `GET /api/v1/topics/{topicId}/verses?version=` | `200 {"topic":{…},"version":"…","verses":[{book,chapter,verse,text,version}]}` | `404 TOPIC_NOT_FOUND`, `400 INVALID_VERSION`, `502 PROVIDER_ERROR` (`reason`: `upstream_status` / `invalid_payload` / `network`), `504 PROVIDER_TIMEOUT` |
| cualquier ruta | — | `404 ROUTE_NOT_FOUND`, `405 METHOD_NOT_ALLOWED`, `500 INTERNAL_ERROR` |

Decisiones clave:

- `version` ausente → `rv1960`; `rv1960`/`nvi` exactos → esa versión; cualquier otro valor, incluido `?version=` vacío o `NVI` → `400`.
- Precedencia: tema inexistente (404) antes que versión inválida (400); ninguno llama al proveedor.
- **Todo-o-nada**: cualquier fallo de una referencia hace fallar la petición completa. Se prefiere un error explícito a una lista parcial silenciosa, que rompería la garantía de AC1 de “mismas referencias en ambas versiones”.
- **Rango exacto (T-01)**: para cada referencia `from..to`, la respuesta del proveedor debe traer exactamente los números `from..to`, sin huecos, extras ni duplicados; un objeto cuenta como un único versículo. Cualquier otra cosa es `502 PROVIDER_ERROR` con `reason:"invalid_payload"` (contrato §2.3 y E9). Es la consecuencia directa del punto anterior: un rango incompleto aceptado sería justo la lista parcial silenciosa que el todo-o-nada prohíbe. Sustituye a la tolerancia con `WARN` que tenía antes §5.3.
- Plazo **total** por petición = `BIBLE_API_TIMEOUT` (defecto 5 s); vencido → `504`, aunque otras referencias hayan respondido.
- **Sin redirecciones (T-02)**: `RedirectTrailingSlash = false` y `RedirectFixedPath = false`; `/api/v1/topics/` y similares → `404 ROUTE_NOT_FOUND` en JSON (contrato §1, E14).

## 4. Hallazgos sobre el proveedor (verificados en el código upstream)

Fuente: `github.com/Atticus64/BibleApi`, rama `main`, commit `d7783f0` (2026-09-04): `src/routers/api/read.ts`, `src/controllers/api/read.ts`, `src/validators/book.ts`, `src/constants.ts`, `src/utils/book.ts`, `tests/verses.test.ts`, `docs/api-reference.md`. Docs públicas: https://docs-bible-api.netlify.app/api/verses.

Endpoint usado: `GET {BIBLE_API_BASE_URL}/api/read/{version}/{book}/{chapter}/{verse|start-end}`.

1. **Versículo único → OBJETO, no array.** `getOneVerse` hace `SELECT … ` y devuelve `data[0]`. Respuesta: `{"verse":"…","number":16,"study":null|"…","id":123}`. El test upstream `Get verse Genesis 1:1` lo confirma (`assertEquals(json, {id, number, study, verse})`). La página de Netlify sólo muestra el caso array (rango) — es incompleta.
2. **Rango → ARRAY** ordenado por `number`: `[{"verse":"…","number":23,"id":…,"study"?:"…"}]`. En rangos, `study` se **omite** cuando es nulo; en versículo único llega como `null`.
3. **Rango estricto `start < end`.** `"7-7"` → `400 {"error":"Invalid range"}`. Por eso una referencia de un solo versículo **debe** pedirse como `/7`, nunca `/7-7`.
4. **Versículo inexistente → `200` con cuerpo vacío** (Hono serializa `c.json(undefined)`); un error de BD en versículo único devuelve `[]` con `200`; en rango, error → `[]` con `200`. Conclusión: **un `200` no garantiza datos**; el cliente debe validar el payload (→ `invalid_payload`).
5. Errores de validación upstream son `400` con `{"error":"Invalid version|Invalid book|Invalid chapter|Invalid verse|Invalid range", …}`; capítulo fuera de rango también `400`. Para nosotros cualquier no-2xx es `upstream_status` (el catálogo es nuestro: un 400 upstream es un fallo de integración, no del cliente).
6. **Slugs de libro**: el proveedor acepta `names[0]` del array `books` en minúsculas (comparación sin distinguir mayúsculas), la abreviatura (`abrev`, p. ej. `1CO`, `JN`) o el nombre en inglés. Usar siempre el **slug español en minúsculas**. Numerados con guion: `1-samuel`, `2-reyes`, `1-corintios`, `2-tesalonicenses`, `1-timoteo`, `1-pedro`, `1-juan`, `3-juan`… Los slugs van **sin tildes** (`genesis`, `exodo`, `eclesiastes`, `galatas`, `filemon`) con **una excepción: `isaías`** (con tilde en upstream). Para no depender de cómo Hono decodifica `%C3%AD`, el catálogo **no usa Isaías**; si en el futuro se usa, pedirlo por abreviatura `is`.
7. Rarezas upstream irrelevantes para nosotros pero a no copiar: el alias inglés de `1-Corintios` es `Corinthians` y el de `1-Timoteo` es `Timothy` (sin `1-`).
8. Texto NVI upstream contiene dobles espacios (`"Dios,  en el principio"`). El cliente **colapsa espacios en blanco** (`strings.Join(strings.Fields(s), " ")`).
9. Versiones upstream válidas: `rv1960, rv1995, nvi, dhh, pdt, kjv`; nosotros sólo exponemos `rv1960` y `nvi`.
10. El host `https://bible-api.deno.dev` **no resuelve en DNS** (re-verificado 2026-12-07: `curl: (6) Could not resolve host`). Por eso existe el proveedor falso y ningún test usa la red.

### 4.1 Registro de libros (`internal/bible/books.go`)

Datos tomados de `src/constants.ts` upstream (número de capítulos según versificación española upstream, p. ej. Joel 3, Malaquías 4). `Slug` = lo que se envía al proveedor; `Name` = nombre canónico en español (con tildes) que devuelve nuestra API.

| # | Slug | Name | Caps | # | Slug | Name | Caps |
|---|---|---|---|---|---|---|---|
| 1 | genesis | Génesis | 50 | 34 | nahum | Nahúm | 3 |
| 2 | exodo | Éxodo | 40 | 35 | habacuc | Habacuc | 3 |
| 3 | levitico | Levítico | 27 | 36 | sofonias | Sofonías | 3 |
| 4 | numeros | Números | 36 | 37 | hageo | Hageo | 2 |
| 5 | deuteronomio | Deuteronomio | 34 | 38 | zacarias | Zacarías | 14 |
| 6 | josue | Josué | 24 | 39 | malaquias | Malaquías | 4 |
| 7 | jueces | Jueces | 21 | 40 | mateo | Mateo | 28 |
| 8 | rut | Rut | 4 | 41 | marcos | Marcos | 16 |
| 9 | 1-samuel | 1 Samuel | 31 | 42 | lucas | Lucas | 24 |
| 10 | 2-samuel | 2 Samuel | 24 | 43 | juan | Juan | 21 |
| 11 | 1-reyes | 1 Reyes | 22 | 44 | hechos | Hechos | 28 |
| 12 | 2-reyes | 2 Reyes | 25 | 45 | romanos | Romanos | 16 |
| 13 | 1-cronicas | 1 Crónicas | 29 | 46 | 1-corintios | 1 Corintios | 16 |
| 14 | 2-cronicas | 2 Crónicas | 36 | 47 | 2-corintios | 2 Corintios | 13 |
| 15 | esdras | Esdras | 10 | 48 | galatas | Gálatas | 6 |
| 16 | nehemias | Nehemías | 13 | 49 | efesios | Efesios | 6 |
| 17 | ester | Ester | 10 | 50 | filipenses | Filipenses | 4 |
| 18 | job | Job | 42 | 51 | colosenses | Colosenses | 4 |
| 19 | salmos | Salmos | 150 | 52 | 1-tesalonicenses | 1 Tesalonicenses | 5 |
| 20 | proverbios | Proverbios | 31 | 53 | 2-tesalonicenses | 2 Tesalonicenses | 3 |
| 21 | eclesiastes | Eclesiastés | 12 | 54 | 1-timoteo | 1 Timoteo | 6 |
| 22 | cantares | Cantares | 8 | 55 | 2-timoteo | 2 Timoteo | 4 |
| 23 | isaías | Isaías | 66 | 56 | tito | Tito | 3 |
| 24 | jeremias | Jeremías | 52 | 57 | filemon | Filemón | 1 |
| 25 | lamentaciones | Lamentaciones | 5 | 58 | hebreos | Hebreos | 13 |
| 26 | ezequiel | Ezequiel | 48 | 59 | santiago | Santiago | 5 |
| 27 | daniel | Daniel | 12 | 60 | 1-pedro | 1 Pedro | 5 |
| 28 | oseas | Oseas | 14 | 61 | 2-pedro | 2 Pedro | 3 |
| 29 | joel | Joel | 3 | 62 | 1-juan | 1 Juan | 5 |
| 30 | amos | Amós | 9 | 63 | 2-juan | 2 Juan | 1 |
| 31 | abdias | Abdías | 1 | 64 | 3-juan | 3 Juan | 1 |
| 32 | jonas | Jonás | 4 | 65 | judas | Judas | 1 |
| 33 | miqueas | Miqueas | 7 | 66 | apocalipsis | Apocalipsis | 22 |

### 4.2 Catálogo de temas (`internal/topics/catalog.json`, embebido con `//go:embed`)

2–4 referencias por tema; todas en libros con slug ASCII y sin versículos con variantes textuales omitidas en NVI. Orden del array = orden de la respuesta. Este criterio pesa más tras T-01: con la regla de rango exacto, si el proveedor real omitiera un versículo de una referencia, el tema entero respondería `502`. Las referencias no se solapan entre sí: 33 tuplas (libro, capítulo, versículo) distintas en total.

Desde F-02 el catálogo también define **qué versículos se pueden guardar como favorito**: sólo los que caen dentro de alguna de estas referencias (contrato §2.5, E17). Cambiar el catálogo cambia, por tanto, ese conjunto.

| id | name | Referencias (slug, cap, desde-hasta) | Etiqueta |
|---|---|---|---|
| `soul` | Alma | genesis 2:7-7 · mateo 10:28-28 · salmos 42:1-2 · eclesiastes 12:7-7 | Génesis 2:7 · Mateo 10:28 · Salmos 42:1-2 · Eclesiastés 12:7 |
| `election` | Elección | efesios 1:4-5 · romanos 8:29-30 · juan 15:16-16 · 2-tesalonicenses 2:13-13 | Efesios 1:4-5 · Romanos 8:29-30 · Juan 15:16 · 2 Tesalonicenses 2:13 |
| `baptism` | Bautismo | mateo 28:19-19 · hechos 2:38-38 · romanos 6:3-4 · colosenses 2:12-12 | Mateo 28:19 · Hechos 2:38 · Romanos 6:3-4 · Colosenses 2:12 |
| `holy-supper` | Santa Cena | 1-corintios 11:23-26 · lucas 22:19-20 · mateo 26:26-28 · 1-corintios 10:16-17 | 1 Corintios 11:23-26 · Lucas 22:19-20 · Mateo 26:26-28 · 1 Corintios 10:16-17 |
| `clothing` | Vestimenta | 1-timoteo 2:9-10 · 1-pedro 3:3-4 · deuteronomio 22:5-5 · genesis 3:21-21 | 1 Timoteo 2:9-10 · 1 Pedro 3:3-4 · Deuteronomio 22:5 · Génesis 3:21 |

Formato del archivo:

```json
[
  {
    "id": "holy-supper",
    "name": "Santa Cena",
    "references": [
      { "book": "1-corintios", "chapter": 11, "from": 23, "to": 26 },
      { "book": "lucas", "chapter": 22, "from": 19, "to": 20 }
    ]
  }
]
```

Etiqueta (`label` en `GET /topics`): `"{Name} {chapter}:{from}"` si `from == to`; `"{Name} {chapter}:{from}-{to}"` si no. Total de versículos por tema: soul 5, election 6, baptism 5, holy-supper 11, clothing 6.

## 5. Diseño

### 5.1 Paquetes

```
cmd/api/main.go                 // carga config, construye deps, app.NewRouter, http.Server + apagado ordenado
cmd/fakeprovider/main.go        // http.ListenAndServe(FAKE_PROVIDER_ADDR, fakeprovider.NewHandler(opts))
internal/config/config.go       // Load() (Config, error) desde env (contract §6)
internal/apierr/apierr.go       // códigos, tipo Error, Write(c *gin.Context, err)
internal/bible/books.go         // registro de libros + Version
internal/bibleapi/client.go     // cliente HTTP del proveedor
internal/fakeprovider/handler.go// handler del proveedor falso (usado por cmd y por tests)
internal/topics/catalog.go      // Catalog (embed + validación)
internal/topics/catalog.json
internal/topics/service.go      // Service.Verses(ctx, topicID, version)
internal/topics/handler.go      // RegisterRoutes(rg *gin.RouterGroup, svc)
internal/app/router.go          // NewRouter(Deps) *gin.Engine: middlewares, /health, /api/v1, NoRoute/NoMethod
internal/app/router_test.go     // tests de integración del router completo
```

Dependencias externas: `github.com/gin-gonic/gin`, `golang.org/x/sync/errgroup`. Tests sólo con la librería estándar (`testing`, `net/http/httptest`), sin testify.

### 5.2 Tipos e interfaces

```go
// internal/bible
type Version string
const (RV1960 Version = "rv1960"; NVI Version = "nvi")
var Versions = []Version{RV1960, NVI}
func ParseVersion(s string) (Version, bool)          // exacto, sensible a mayúsculas
type Book struct { Slug, Name string; Chapters int }
func BookBySlug(slug string) (Book, bool)
func LookupBook(s string) (Book, bool)               // acepta Name o Slug, case-insensitive (usado por favoritos)
func Books() []Book

// internal/apierr
type Code string // INVALID_JSON, PAYLOAD_TOO_LARGE, UNKNOWN_FAVORITE_TYPE, VALIDATION_ERROR, INVALID_VERSION,
                 // TOPIC_NOT_FOUND, FAVORITE_NOT_FOUND, PROVIDER_ERROR, PROVIDER_TIMEOUT, STORAGE_WRITE_FAILED,
                 // ROUTE_NOT_FOUND, METHOD_NOT_ALLOWED, INTERNAL_ERROR
type Error struct { Status int; Code Code; Message string; Details map[string]any }
func (e *Error) Error() string
func Write(c *gin.Context, err error) // *Error → su estado; otro error → 500 INTERNAL_ERROR (y log)

// internal/bibleapi
type Verse struct { Number int; Text string }
type ErrorKind string // "upstream_status" | "invalid_payload" | "network" | "timeout"
type Error struct { Kind ErrorKind; UpstreamStatus int; Ref string; Err error }
func (e *Error) Error() string; func (e *Error) Unwrap() error
type Client struct { baseURL string; http *http.Client }
func NewClient(baseURL string, hc *http.Client) *Client
func (c *Client) Passage(ctx context.Context, v bible.Version, bookSlug string, chapter, from, to int) ([]Verse, error)

// internal/topics
type Reference struct { Book bible.Book; Chapter, From, To int }
type Topic struct { ID, Name string; References []Reference }
type Catalog struct { /* orden + índice por id */ }
func LoadCatalog() (*Catalog, error)          // parsea el JSON embebido y lo valida
func (c *Catalog) All() []Topic
func (c *Catalog) Get(id string) (Topic, bool)
func (c *Catalog) TopicName(id string) (string, bool)  // junto con HasVerse satisface favorites.CatalogLookup
// HasVerse (F-02): ¿hay alguna referencia de algún tema con el mismo libro (comparando Slug) y capítulo
// y From <= verse <= To? Recorrido lineal (≤ 20 referencias). No depende de la versión bíblica.
func (c *Catalog) HasVerse(book bible.Book, chapter, verse int) bool
type VerseProvider interface {
    Passage(ctx context.Context, v bible.Version, bookSlug string, chapter, from, to int) ([]bibleapi.Verse, error)
}
type Service struct { catalog *Catalog; provider VerseProvider; timeout time.Duration }
type VerseDTO struct { Book string `json:"book"`; Chapter int `json:"chapter"`; Verse int `json:"verse"`; Text string `json:"text"`; Version bible.Version `json:"version"` }
func (s *Service) Verses(ctx context.Context, topicID string, v bible.Version) (Topic, []VerseDTO, error)

// internal/app
type Deps struct { Topics *topics.Service; Catalog *topics.Catalog /* + Favorites en slice 2 */ }
func NewRouter(d Deps) *gin.Engine
```

### 5.3 Comportamiento del cliente `bibleapi`

- URL: `base + "/api/read/" + v + "/" + url.PathEscape(slug) + "/" + chapter + "/" + seg`, con `seg = from` si `from == to`, o `from-to` si no. `base` sin `/` final.
- Petición con `http.NewRequestWithContext`, `Accept: application/json`, `User-Agent: innovasis-bible-api`. El `http.Client` **no** fija su propio `Timeout`: el plazo lo pone el contexto del servicio.
- Errores:
  - `Do` falla y `ctx.Err() == context.DeadlineExceeded` (o `errors.Is(err, context.DeadlineExceeded)`) → `Kind=timeout`.
  - `Do` falla por otra causa (DNS, conexión rechazada, EOF) → `Kind=network`.
  - Estado fuera de 200–299 → `Kind=upstream_status`, `UpstreamStatus=resp.StatusCode` (drenar y cerrar cuerpo).
  - Leer cuerpo con `io.LimitReader(resp.Body, 1<<20)`; fallo de lectura por deadline → `timeout`.
- Decodificación tolerante a la forma: tras recortar espacios, cuerpo vacío o `null` → `invalid_payload`; si empieza por `{` → decodificar un objeto; si empieza por `[` → decodificar array; otro → `invalid_payload`. Campos esperados: `verse` (string) y `number` (int); `study` e `id` se ignoran.
- Validación (**rango exacto**, T-01). Sea `want = to - from + 1`:
  - Una respuesta **objeto** cuenta como **un** versículo. Un array cuenta como tantos versículos como elementos tenga.
  - El número de versículos debe ser exactamente `want`, y sus `number`, ordenados, deben ser exactamente `from, from+1, …, to`: ni huecos, ni números fuera de `[from, to]`, ni repetidos.
  - Cada `verse` debe quedar no vacío tras colapsar espacios.
  - Consecuencias: para una referencia de un versículo (`from == to`) valen el objeto o un array de un elemento con `number == from`. Para un rango (`from < to`) un objeto es siempre inválido, porque aporta 1 versículo y se esperan `want ≥ 2`.
  - Cualquier violación → `Kind=invalid_payload` (→ `502 PROVIDER_ERROR`, `reason:"invalid_payload"`, E9).
  - **Se elimina la tolerancia anterior** (aceptar un rango con menos versículos y sólo registrar un `WARN`). Contradecía §3: aceptar menos versículos es devolver una lista parcial y permite que `rv1960` y `nvi` devuelvan tuplas distintas, lo que rompe AC1. Si el proveedor real omite un versículo del catálogo en alguna versión, la respuesta correcta es `502`; el remedio es ajustar el catálogo (§4.2), no aceptar la omisión.
- Resultado ordenado por `Number`, texto con espacios colapsados.

### 5.4 Servicio `topics.Service.Verses`

1. `catalog.Get(topicID)`; si no existe → `apierr` 404 `TOPIC_NOT_FOUND`.
2. (La versión ya llega validada desde el handler.)
3. `ctx, cancel := context.WithTimeout(ctx, s.timeout)`; `g, gctx := errgroup.WithContext(ctx)`; una goroutine por referencia que escribe en `results[i]` (slice preasignado: sin mutex, orden estable).
4. `err := g.Wait()`. Si `err != nil`: si `ctx.Err() == context.DeadlineExceeded` o el error es `Kind=timeout` → 504 `PROVIDER_TIMEOUT` (`details.timeout = s.timeout.String()`); si no, 502 `PROVIDER_ERROR` con `details.reason = Kind` (+ `upstreamStatus` cuando aplique). Loguear `Ref` y causa.
5. Aplanar `results` en orden de catálogo → `[]VerseDTO{Book: ref.Book.Name, Chapter, Verse: v.Number, Text, Version}`.

### 5.5 Handler

- `GET /api/v1/topics` → `{"topics":[{id,name,references:[{book,chapter,verseStart,verseEnd,label}]}]}` (DTOs propios; nunca serializar tipos internos).
- `GET /api/v1/topics/:topicId/verses`: comprobar tema (404) → leer `c.GetQuery("version")`: si `!present` → `rv1960`; si presente y `ParseVersion` falla → 400 `INVALID_VERSION` con `details {received, allowed}` → llamar servicio → `200`.
- Router (`internal/app`): `gin.New()`, `HandleMethodNotAllowed = true`, middleware de recuperación propio que escribe `500 INTERNAL_ERROR` con el sobre, logger (gin.Logger o `slog`), `NoRoute` → 404 `ROUTE_NOT_FOUND`, `NoMethod` → 405 `METHOD_NOT_ALLOWED`.
- **Sin redirecciones (T-02)**: fijar explícitamente `r.RedirectTrailingSlash = false` y `r.RedirectFixedPath = false` justo después de `gin.New()`. El segundo ya es el valor por defecto de Gin; se fija igualmente para que la intención quede en el código. Sin ellos, Gin responde `301`/`307` con cuerpo HTML y cabecera `Location`, lo que contradice el contrato §1. Con ellos, `GET /api/v1/topics/`, `GET /api/v1/topics/soul/verses/`, `GET /health/`, `GET /API/v1/topics` y `POST /api/v1/favorites/` caen en `NoRoute` → `404 ROUTE_NOT_FOUND` con el sobre JSON. `RemoveExtraSlash` se queda en `false` (valor por defecto).

### 5.6 Proveedor falso (`internal/fakeprovider`)

`func NewHandler(opts Options) http.Handler` con `Options{ Delay time.Duration; FailStatus int; Hook func(*http.Request) }` (el `Hook` permite a los tests contar/registrar peticiones). Rutas (con `http.ServeMux` y patrones de Go 1.22+):

- `GET /api/checkhealth` → `{"ok":true}`.
- `GET /api/read/{version}/{book}/{chapter}/{verse}`:
  - Si `Delay > 0`: esperar `Delay` o `r.Context().Done()`.
  - Si `FailStatus != 0` → responder ese estado con `{"error":"fake failure"}`.
  - `version ∉ {rv1960, nvi}` → 400 `{"error":"Invalid version"}` (imitando upstream; versiones extra upstream no se simulan).
  - Libro desconocido (vía `bible.BookBySlug`, case-insensitive) → 400 `{"error":"Invalid book"}`; capítulo fuera de rango → 400 `{"error":"Invalid chapter"}`.
  - `verse` numérico → **objeto** `{"verse":T,"number":n,"study":null,"id":n}`; rango `a-b` con `a<b` → **array** de objetos sin `study`; `a>=b` o no numérico → 400 `{"error":"Invalid range"}`.
  - Texto de marcador: `T = "[" + version + "] " + book.Name + " " + chapter + ":" + n + " — texto de prueba"` (p. ej. `[rv1960] Juan 3:16 — texto de prueba`). **Prohibido incluir texto bíblico real** (RV1960 y NVI tienen copyright).
- `cmd/fakeprovider/main.go`: lee `FAKE_PROVIDER_ADDR` (`:8081`), `FAKE_PROVIDER_DELAY` (`0s`), `FAKE_PROVIDER_FAIL_STATUS` (vacío).

Para tests de payload inválido no hace falta ampliar el fake: usar `httptest.NewServer(http.HandlerFunc(...))` ad hoc.

### 5.7 Docker, compose y repositorio

- `.gitattributes`: `* text=auto eol=lf` + `*.png binary` etc. (fuerza LF en todos los textos; importante en Windows).
- `.dockerignore`: `.git`, `data/`, `*.md` excepto lo necesario, `.claude/`.
- `Dockerfile` multi-etapa:
  - `FROM golang:1.27-alpine AS build` → `go mod download` (capa cacheada) → `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` de `./cmd/api` y `./cmd/fakeprovider`.
  - `FROM alpine:3 AS fakeprovider` → copia binario, `USER 10001`, `EXPOSE 8081`, `ENTRYPOINT ["/usr/local/bin/fakeprovider"]`.
  - `FROM alpine:3 AS api` (**última etapa = objetivo por defecto**) → `adduser -D -u 10001 app`, copia binario, `ENV PORT=8080 GIN_MODE=release`, `EXPOSE 8080`, `USER app`, `HEALTHCHECK [--interval …] CMD wget -qO- "http://localhost:${PORT:-8080}/health" || exit 1`, `ENTRYPOINT ["/usr/local/bin/api"]`. (El slice 2 añade `/data`, `VOLUME` y `FAVORITES_FILE`.)
  - **HEALTHCHECK en el puerto configurado (T-03)**: el `CMD` del healthcheck debe usar la forma *shell* (texto plano, no la forma JSON `["CMD", …]`, que no expande variables), para que `${PORT:-8080}` se expanda en cada ejecución con el `PORT` del contenedor. Con `docker run -e PORT=9090 …` el contenedor debe quedar `healthy`. El puerto no va fijo en la URL: `8080` sólo actúa como valor por defecto si `PORT` no está definida, y la imagen ya define `ENV PORT=8080`.
- `docker-compose.yml`:
  - `api`: `build: {context: ., target: api}`, `ports: ["8080:8080"]`, `environment: BIBLE_API_BASE_URL: ${BIBLE_API_BASE_URL:-https://bible-api.deno.dev}`, `BIBLE_API_TIMEOUT: ${BIBLE_API_TIMEOUT:-5s}`.
  - `fakeprovider`: `profiles: ["fake"]`, `build: {context: ., target: fakeprovider}`, `ports: ["8081:8081"]`, `environment: FAKE_PROVIDER_DELAY: ${FAKE_PROVIDER_DELAY:-0s}`, `FAKE_PROVIDER_FAIL_STATUS: ${FAKE_PROVIDER_FAIL_STATUS:-}`.
  - Demo: `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build`.
- `README.md` (secciones mínimas de este slice): descripción, requisitos, “Ejecutar con Docker” (con y sin perfil `fake`, comandos bash y PowerShell), “Ejecutar con Go” (dos terminales: `go run ./cmd/fakeprovider` y `BIBLE_API_BASE_URL=http://localhost:8081 go run ./cmd/api`), tabla de variables de entorno (copia de contract §6), “Pruebas automáticas” (`go test ./...`; `go test -race ./...` donde haya cgo, o vía `docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -race ./...`), “Guía de pruebas manuales” (curl de §7.3), nota sobre el DNS del proveedor y sobre el texto de marcador, enlaces a `docs/`.

## 6. Tareas de implementación (en orden, commits pequeños del Worker)

1. `chore: bootstrap go module` — `go.mod` (`innovasis-bible-api`, `go 1.27`), `.gitattributes`, `.dockerignore`, actualizar `.gitignore` (`/data/`, binarios).
2. `feat(platform): config and error envelope` — `internal/config` (+ tests), `internal/apierr` (+ tests).
3. `feat(bible): book registry and versions` — tabla §4.1 completa, `ParseVersion`, `LookupBook` (+ tests).
4. `feat(app): router with health and error fallbacks` — `internal/app/router.go`, `cmd/api/main.go` con `http.Server{ReadHeaderTimeout: 5s}` y apagado ordenado con `signal.NotifyContext` (+ tests de `/health`, 404, 405, pánico→500).
5. `feat(topics): embedded catalog` — `catalog.json` (§4.2), `LoadCatalog` con validación (+ tests). `GET /api/v1/topics`.
6. `feat(fakeprovider): placeholder provider` — `internal/fakeprovider`, `cmd/fakeprovider` (+ tests de forma objeto/array y errores).
7. `feat(bibleapi): provider client` — §5.3 (+ tests unitarios).
8. `feat(topics): verses by topic` — servicio §5.4 y handler §5.5 (+ tests unitarios con proveedor stub).
9. `test(topics): router integration tests` — §7.2.
10. `chore: docker and compose` — Dockerfile, compose (§5.7). Verificar `docker compose --profile fake up --build` y los curl de §7.3.
11. `docs: README` — secciones §5.7.

Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde.

### 6.1 Ronda de correcciones tras la revisión `ae3e553`

Commits `fix:` que citan el ID del hallazgo (`AGENTS.md`). Orden recomendado; la tarea 15 va antes que las de favoritos (`docs/favorites/plan.md` §6.1), porque favoritos la necesita.

12. `fix(bibleapi): reject incomplete or inexact ranges (T-01)` — validación de §5.3; actualizar U-API-3, añadir U-API-9, I-T-18 e I-T-19. Quitar el `slog.Warn` de rango incompleto.
13. `fix(app): disable trailing-slash and fixed-path redirects (T-02)` — §5.5; añadir I-T-20.
14. `fix(docker): healthcheck uses configured PORT (T-03)` — §5.7; verificar M-T-12.
15. `feat(topics): Catalog.HasVerse for favorites (F-02)` — §5.2; añadir U-CAT-4.

## 7. Plan de pruebas

Convenciones: tests de tabla, `t.Parallel()` cuando no haya estado compartido, **ninguna llamada a red externa** (sólo `httptest`), aserciones sobre `error.code` y estado HTTP, no sobre `message`.

### 7.1 Tests unitarios

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 | config | defaults sin env | `PORT=8080`, base URL deno.dev, timeout 5s, `FAVORITES_FILE=data/favorites.json` | AC5 |
| U-CFG-2 | config | valores inválidos (`PORT=abc`, `BIBLE_API_TIMEOUT=0`, `=-1s`, `=abc`, base URL `ftp://x`) | `Load` devuelve error | AC5 |
| U-CFG-3 | config | base URL con `/` final | se recorta | AC5 |
| U-ERR-1 | apierr | `Write` con `*Error` | estado, sobre `{error:{code,message,details?}}`, `details` omitido si vacío | AC3 |
| U-ERR-2 | apierr | `Write` con error genérico | `500 INTERNAL_ERROR`, sin filtrar el mensaje interno | AC3 |
| U-BIB-1 | bible | registro | 66 libros, slugs únicos, nombres únicos, capítulos > 0; `1-corintios`→`1 Corintios`/16; `juan`→21 | AC1 |
| U-BIB-2 | bible | `ParseVersion` | `rv1960`,`nvi` ok; `""`,`NVI`,`kjv`,`rv1960 ` fallan | AC1, AC3 |
| U-BIB-3 | bible | `LookupBook` | `"1 Corintios"`, `"1 corintios"`, `"1-CORINTIOS"`, `"Génesis"`, `"genesis"` encuentran; `"Genesís"`, `""` no | AC2, AC3 |
| U-CAT-1 | topics | `LoadCatalog` | exactamente los ids `soul, election, baptism, holy-supper, clothing` en ese orden; nombres en español de la tabla del enunciado | AC1 |
| U-CAT-2 | topics | validación de catálogo | cada tema 2–4 refs; libro existe en registro; `1 ≤ chapter ≤ Chapters`; `1 ≤ from ≤ to`; ningún slug con caracteres no ASCII | AC1 |
| U-CAT-3 | topics | etiquetas | `Juan 15:16` (único) y `1 Corintios 11:23-26` (rango) | AC1 |
| U-CAT-4 | topics | `HasVerse` (F-02) | `true`: `1-corintios` 11:23, 11:25 y 11:26 (extremos y medio de un rango), `juan` 15:16 (referencia de un versículo), `salmos` 42:2. `false`: `1-corintios` 11:22 y 11:27 (justo fuera del rango), `1-corintios` 12:23 (otro capítulo), `juan` 3:16, `salmos` 150:176, `isaías` 53:5 (libro que no está en el catálogo). Además: el número de tuplas con `HasVerse == true` es 33 | AC2, AC3 |
| U-API-1 | bibleapi | versículo único | ruta pedida `/api/read/rv1960/juan/3/16` (sin rango); respuesta **objeto** con `study:null` → 1 versículo | AC1 |
| U-API-2 | bibleapi | rango | ruta `/api/read/nvi/1-corintios/11/23-26`; respuesta **array** desordenada → ordenada, 4 versículos | AC1 |
| U-API-3 | bibleapi | forma frente a cantidad (T-01) | Versículo único (`from == to`): un objeto da 1 versículo y un array de 1 elemento con `number == from` también. **Rango `23-26` respondido con un objeto → `Kind=invalid_payload`**, porque el objeto cuenta como 1 versículo y se esperan 4 | AC1, AC3 |
| U-API-4 | bibleapi | colapso de espacios | `"a,  b\n c"` → `"a, b c"` | AC1 |
| U-API-5 | bibleapi | payload inválido (tabla) | cuerpo vacío, `null`, `[]`, `{}`, JSON roto, `"texto"`, `verse:""`, `number` fuera de rango, `number:"3"`, duplicados → `Kind=invalid_payload` | AC3 |
| U-API-6 | bibleapi | estado no 2xx | 400, 404, 500, 503 → `Kind=upstream_status` con `UpstreamStatus` | AC3 |
| U-API-7 | bibleapi | red | servidor `httptest` cerrado antes de la llamada → `Kind=network` | AC3 |
| U-API-8 | bibleapi | timeout | handler que duerme 500 ms, ctx de 50 ms → `Kind=timeout` en < 300 ms | AC3 |
| U-API-9 | bibleapi | rango inexacto (T-01, tabla) | Para `23-26`: `[23,24,25]` (falta el último, el caso del reproductor de la revisión), `[24,25,26]` (falta el primero), `[23,24,26]` (hueco), `[23,24,25,26,27]` (sobra uno), `[23,24,25,25,26]` (repetido), `[23]` (array de 1) → `Kind=invalid_payload`. `[26,24,23,25]` (exacto pero desordenado) → válido, devuelve 23..26 ordenados. Para `from == to` (16): `[16,16]` → `invalid_payload` | AC1, AC3 |
| U-FAKE-1 | fakeprovider | forma | `/7` → objeto; `/1-2` → array de 2; texto contiene `[nvi]` y `— texto de prueba` | AC1 |
| U-FAKE-2 | fakeprovider | errores | versión `kjv`, libro `xyz`, capítulo 99 de `juan`, rango `7-7`/`3-1` → 400 | AC3 |
| U-FAKE-3 | fakeprovider | opciones | `FailStatus=500` → 500; `Delay` respeta cancelación del contexto | AC3 |
| U-SVC-1 | topics | orden y aplanado | stub que responde en orden inverso con retardos → salida en orden de catálogo | AC1 |
| U-SVC-2 | topics | todo-o-nada | stub que falla en 1 de 4 refs → error `PROVIDER_ERROR`, sin versículos | AC3 |
| U-SVC-3 | topics | concurrencia | stub con retardo 100 ms por ref y timeout 1 s → total < 300 ms (paralelo) | AC1 |
| U-SVC-4 | topics | cancelación | primer fallo cancela el resto (`gctx.Done()` observado por el stub) | AC3 |
| U-SVC-5 | topics | mapeo timeout | stub que bloquea hasta `ctx.Done()` → `504 PROVIDER_TIMEOUT` con `details.timeout` | AC3 |

### 7.2 Tests de integración (router Gin completo + proveedor falso `httptest`)

Helper `newTestServer(t, opts fakeprovider.Options, timeout)` → arranca `httptest.NewServer(fakeprovider.NewHandler(opts))`, construye `bibleapi.NewClient(fake.URL, …)`, `topics.Service`, `app.NewRouter(...)`, y devuelve el router + contador de peticiones al proveedor (vía `Hook`). En el slice 2 el helper se amplía con `t.TempDir()` para el archivo de favoritos.

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-1 | `GET /health` | 200 `{"status":"ok"}`, 0 peticiones al proveedor | AC5 |
| I-T-2 | `GET /api/v1/topics` | 200, 5 temas en orden, cada uno con 2–4 refs y `label`; 0 peticiones al proveedor | AC1 |
| I-T-3 | Para cada uno de los 5 temas, sin `version` | 200, `version:"rv1960"`, `len(verses) ≥ 1` (y = total de §4.2), todos los `verses[].version == "rv1960"`, cada `text` empieza por `[rv1960]`; rutas al proveedor contienen `/api/read/rv1960/` | AC1 |
| I-T-4 | Para cada tema, `?version=rv1960` | idéntico a I-T-3 | AC1 |
| I-T-5 | Para cada tema, `?version=nvi` | 200; lista de tuplas `(book,chapter,verse)` **idéntica** a la de rv1960; todos `version:"nvi"`, textos `[nvi]…` distintos de los rv1960 | AC1 |
| I-T-6 | Campos de cada versículo | presentes `book` (nombre canónico, p. ej. `1 Corintios`), `chapter`, `verse`, `text`, `version` y nada más | AC1 |
| I-T-7 | `?version=kjv`, `?version=`, `?version=NVI` | 400 `INVALID_VERSION`, `details.allowed == ["rv1960","nvi"]`, 0 peticiones al proveedor | AC3 |
| I-T-8 | `GET /api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND`, 0 peticiones | AC3 |
| I-T-9 | `GET /api/v1/topics/love/verses?version=kjv` | 404 `TOPIC_NOT_FOUND` (precedencia) | AC3 |
| I-T-10 | Proveedor `FailStatus=500` | 502 `PROVIDER_ERROR`, `details.reason == "upstream_status"`, `upstreamStatus == 500` | AC3 |
| I-T-11 | Proveedor ad hoc que responde `200` cuerpo vacío | 502 `PROVIDER_ERROR`, `reason == "invalid_payload"` | AC3 |
| I-T-12 | Proveedor ad hoc que falla sólo en una referencia del tema (p. ej. `lucas`) | 502, cuerpo sin `verses` (todo-o-nada) | AC3 |
| I-T-13 | Base URL apuntando a un `httptest.Server` ya cerrado | 502 `PROVIDER_ERROR`, `reason == "network"` | AC3 |
| I-T-14 | `Delay=300ms`, `BIBLE_API_TIMEOUT=50ms` | 504 `PROVIDER_TIMEOUT` en < 250 ms | AC3 |
| I-T-15 | `GET /api/v1/nope` | 404 `ROUTE_NOT_FOUND` | AC3 |
| I-T-16 | `POST /api/v1/topics` | 405 `METHOD_NOT_ALLOWED` | AC3 |
| I-T-17 | Todas las respuestas de error de esta tabla (también I-T-18…I-T-20) | validan contra el esquema del sobre (contract §4): `error.code` y `error.message` no vacíos, sin claves extra | AC3, AC5 |
| I-T-18 | (T-01) Proveedor ad hoc que en `nvi` omite el último versículo de cada rango y en `rv1960` responde completo | Para cada tema: `?version=nvi` → 502 `PROVIDER_ERROR`, `reason == "invalid_payload"`, sin `verses`. Sin `version` → 200 con el total de §4.2. Nunca 200 con tuplas distintas entre versiones | AC1, AC3 |
| I-T-19 | (T-01) Proveedor ad hoc que responde un objeto (un solo versículo) a toda petición, también a los rangos | Los 5 temas → 502 `invalid_payload`, porque todos tienen al menos un rango | AC1, AC3 |
| I-T-20 | (T-02) `GET /api/v1/topics/`, `GET /api/v1/topics/soul/verses/`, `GET /health/`, `GET /API/v1/topics`, `GET /api/v1/Topics/soul/verses` | 404 `ROUTE_NOT_FOUND` con el sobre JSON y `Content-Type: application/json; charset=utf-8`; nunca 301/307/308; sin cabecera `Location`; 0 peticiones al proveedor | AC3, AC5 |

### 7.3 Pruebas manuales (curl)

Con `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build` (o los dos `go run`). En Windows usar `curl.exe`.

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-1 | `curl -i localhost:8080/health` | 200 `{"status":"ok"}` | AC5 |
| M-T-2 | `curl -s localhost:8080/api/v1/topics` | 5 temas | AC1 |
| M-T-3 | `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; done` | cada uno 200, `"version":"rv1960"`, ≥ 1 versículo | AC1 |
| M-T-4 | `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | mismas referencias, `[nvi]` | AC1 |
| M-T-5 | `curl -i "localhost:8080/api/v1/topics/soul/verses?version=kjv"` | 400 `INVALID_VERSION` | AC3 |
| M-T-6 | `curl -i localhost:8080/api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND` | AC3 |
| M-T-7 | `docker compose up --build` **sin** perfil fake (proveedor real, DNS caído) y `curl -i localhost:8080/api/v1/topics/soul/verses` | 502 `PROVIDER_ERROR` `reason:"network"` | AC3 |
| M-T-8 | `FAKE_PROVIDER_FAIL_STATUS=500` + perfil fake | 502 `reason:"upstream_status"` | AC3 |
| M-T-9 | `FAKE_PROVIDER_DELAY=10s` + perfil fake | 504 `PROVIDER_TIMEOUT` tras ~5 s | AC3 |
| M-T-10 | Clon limpio → seguir README (Docker y Go) | ambos caminos funcionan | AC5 |
| M-T-11 | (T-02) `curl -si localhost:8080/api/v1/topics/` y `curl -si localhost:8080/api/v1/topics/soul/verses/` | 404 `ROUTE_NOT_FOUND` en JSON, sin `Location` ni cuerpo HTML | AC5 |
| M-T-12 | (T-03) `docker build --target api -t rv-api .` → `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api` → esperar ~30 s → `docker inspect --format '{{.State.Health.Status}}' rv-port` y `curl -s localhost:9090/health`; limpiar con `docker rm -f rv-port` | `healthy` y `{"status":"ok"}` | AC5 |

## 8. Definición de terminado

- [ ] `go build ./...`, `go vet ./...`, `gofmt -l .` (vacío) y `go test ./...` pasan; `go test -race ./...` pasa en Linux/Docker.
- [ ] Todos los tests U-* e I-* de §7 existen (nombres o comentarios con su ID) y pasan sin acceso a red.
- [ ] Endpoints, estados, `code` y formas de respuesta coinciden con `docs/contract.md` §2.1–2.3 y §5.
- [ ] Catálogo = §4.2; registro de libros = §4.1; versículo único se pide sin rango y se decodifica como objeto.
- [ ] Política todo-o-nada y plazo total implementados y probados.
- [ ] Rango exacto (T-01): un rango incompleto o inexacto, o un objeto como respuesta a un rango, da `502 invalid_payload`; no queda ninguna tolerancia con `WARN` (U-API-3, U-API-9, I-T-18, I-T-19).
- [ ] Sin redirecciones (T-02): `RedirectTrailingSlash = false` y `RedirectFixedPath = false`; I-T-20 y M-T-11 dan `404 ROUTE_NOT_FOUND` en JSON.
- [ ] `HEALTHCHECK` en el `PORT` configurado (T-03); M-T-12 da `healthy` con `PORT=9090`.
- [ ] `Catalog.HasVerse` (F-02) implementado y probado (U-CAT-4); `*topics.Catalog` satisface `favorites.CatalogLookup` sin que `topics` importe `favorites`.
- [ ] El proveedor falso sólo produce texto de marcador; ningún archivo del repo contiene texto bíblico real.
- [ ] `docker compose --profile fake up --build` + checks M-T-1…M-T-9 y M-T-11 verificados manualmente; M-T-12 con `docker run`.
- [ ] `.gitattributes` fuerza LF; README con las secciones de §5.7.
- [ ] Commits pequeños con identidad `Worker Agent` y prefijos de `AGENTS.md`.

## 9. Cambios tras la revisión (ae3e553)

Revisión: [`review.md`](review.md), veredicto «Aprobado con observaciones», sin bloqueantes. Decisiones incorporadas a este plan y al [contrato](../contract.md):

| ID | Decisión | Dónde |
|---|---|---|
| T-01 | Un rango incompleto o inexacto del proveedor es un error del proveedor: `502 PROVIDER_ERROR` con `reason:"invalid_payload"`. Los números devueltos deben ser exactamente `from..to`, sin huecos, extras ni duplicados, y un objeto cuenta como un único versículo. Se elimina la tolerancia con `WARN`, con lo que desaparece la contradicción entre §3 y §5.3/U-API-3. | §3, §4.2, §5.3, §6.1 (tarea 12), U-API-3, U-API-9, I-T-18, I-T-19; contrato §2.3 y E9 |
| T-02 | Sin redirecciones: `RedirectTrailingSlash = false` y `RedirectFixedPath = false`. `/api/v1/topics/` y similares → `404 ROUTE_NOT_FOUND` con el sobre JSON. | §3, §5.5, §6.1 (tarea 13), I-T-20, M-T-11; contrato §1 y E14 |
| T-03 | El `HEALTHCHECK` usa el `PORT` configurado (`${PORT:-8080}` en forma *shell*), no un 8080 fijo. | §5.7, §6.1 (tarea 14), M-T-12; contrato §6 |
| F-02 (compartido) | El catálogo de temas define qué versículos se pueden guardar como favorito. `topics.Catalog` expone `HasVerse(book, chapter, verse)`; `favorites` lo consume mediante su interfaz `CatalogLookup`, sin importar `topics` (detalle en [`../favorites/plan.md`](../favorites/plan.md) §8). | §4.2, §5.2, §6.1 (tarea 15), U-CAT-4 |

T-04 y T-05 sólo afectan al README; los corrige el Worker sin cambios de plan. F-01 se trata en [`../favorites/plan.md`](../favorites/plan.md) §9.
