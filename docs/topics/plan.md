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
- Plazo **total** por petición = `BIBLE_API_TIMEOUT` (defecto 5 s); vencido → `504`, aunque otras referencias hayan respondido. Desde 2026-12-09 ese es el plazo del intento con Bible API: si falla, entra el respaldo bolls.life con su propio plazo (§10). Desde el 2026-12-15, el respaldo de `nvi` es YouVersion, con `YOUVERSION_TIMEOUT` (§12). Desde el 2026-12-18, detrás de YouVersion entra API Biblia en español, con `SPANISH_BIBLE_TIMEOUT` (§14).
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
10. El host `https://bible-api.deno.dev` **no resuelve en DNS** (re-verificado 2026-12-07: `curl: (6) Could not resolve host`). Por eso existe el proveedor falso y ningún test usa la red. **Actualización 2026-12-09:** el servicio se mudó a `https://bibleapi.atticus64.deno.net`, que responde `200 []` a toda lectura de versículos. Es el nuevo valor por defecto y se añade bolls.life como respaldo: ver §10. **Actualización 2026-12-15:** `nvi` tiene su propio respaldo, YouVersion Platform: ver §12. **Actualización 2026-12-18:** detrás de YouVersion entra API Biblia en español, que no necesita clave: ver §14.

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

(Ampliado en §10.4, 2026-12-09: `bible.Book.Number`, paquete `internal/provider` con los tipos comunes de los proveedores, `Passage` recibe un `bible.Book` y `topics.Service` admite un proveedor principal y un respaldo. Las firmas de este bloque que cambian están marcadas allí.)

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

(Estos pasos describen un intento con un proveedor. El respaldo bolls.life los repite con su propio plazo: §10.4.3. Desde el 2026-12-15, YouVersion hace lo mismo para `nvi`: §12.4.3. Desde el 2026-12-18, el servicio prueba en orden todos los respaldos de la versión: §14.4.3.)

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
- `.dockerignore`: `.git`, `data/`, `*.md` excepto lo necesario, `.claude/`. Desde el 2026-12-15, también `.env` y `.env.*` (§12.4.6); desde el 2026-12-18, en cualquier carpeta (§13.2).
- `Dockerfile` multi-etapa:
  - `FROM golang:1.27-alpine AS build` → `go mod download` (capa cacheada) → `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"` de `./cmd/api` y `./cmd/fakeprovider`.
  - `FROM alpine:3 AS fakeprovider` → copia binario, `USER 10001`, `EXPOSE 8081`, `ENTRYPOINT ["/usr/local/bin/fakeprovider"]`.
  - `FROM alpine:3 AS api` (**última etapa = objetivo por defecto**) → `adduser -D -u 10001 app`, copia binario, `ENV PORT=8080 GIN_MODE=release`, `EXPOSE 8080`, `USER app`, `HEALTHCHECK [--interval …] CMD wget -qO- "http://localhost:${PORT:-8080}/health" || exit 1`, `ENTRYPOINT ["/usr/local/bin/api"]`. (El slice 2 añade `/data`, `VOLUME` y `FAVORITES_FILE`.)
  - **HEALTHCHECK en el puerto configurado (T-03)**: el `CMD` del healthcheck debe usar la forma *shell* (texto plano, no la forma JSON `["CMD", …]`, que no expande variables), para que `${PORT:-8080}` se expanda en cada ejecución con el `PORT` del contenedor. Con `docker run -e PORT=9090 …` el contenedor debe quedar `healthy`. El puerto no va fijo en la URL: `8080` sólo actúa como valor por defecto si `PORT` no está definida, y la imagen ya define `ENV PORT=8080`.
- `docker-compose.yml`:
  - `api`: `build: {context: ., target: api}`, `ports: ["8080:8080"]`, `environment: BIBLE_API_BASE_URL: ${BIBLE_API_BASE_URL:-https://bibleapi.atticus64.deno.net}` (valor por defecto desde 2026-12-09; antes `https://bible-api.deno.dev`), `BIBLE_API_TIMEOUT: ${BIBLE_API_TIMEOUT:-5s}`, las variables `FALLBACK_*` de §10.4.6, desde el 2026-12-15 las `YOUVERSION_*` de §12.4.6 y desde el 2026-12-18 las `SPANISH_BIBLE_*` de §14.4.6.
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
| U-CFG-1 | config | defaults sin env | `PORT=8080`, base URL `https://bibleapi.atticus64.deno.net` (actualizado 2026-12-09), timeout 5s, `FAVORITES_FILE=data/favorites.json`, y los defaults de respaldo de §10.7.1 | AC5 |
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
| U-API-7 | bibleapi | red | servidor que cierra la conexión sin responder, y conexión rechazada → `Kind=network` (R5, §13.1) | AC3 |
| U-API-8 | bibleapi | timeout | handler que duerme 500 ms, ctx de 50 ms → `Kind=timeout` en < 300 ms (rehecho en §11.2, T-09) | AC3 |
| U-API-9 | bibleapi | rango inexacto (T-01, tabla) | Para `23-26`: `[23,24,25]` (falta el último, el caso del reproductor de la revisión), `[24,25,26]` (falta el primero), `[23,24,26]` (hueco), `[23,24,25,26,27]` (sobra uno), `[23,24,25,25,26]` (repetido), `[23]` (array de 1) → `Kind=invalid_payload`. `[26,24,23,25]` (exacto pero desordenado) → válido, devuelve 23..26 ordenados. Para `from == to` (16): `[16,16]` → `invalid_payload` | AC1, AC3 |
| U-FAKE-1 | fakeprovider | forma | `/7` → objeto; `/1-2` → array de 2; texto contiene `[nvi]` y `— texto de prueba` | AC1 |
| U-FAKE-2 | fakeprovider | errores | versión `kjv`, libro `xyz`, capítulo 99 de `juan`, rango `7-7`/`3-1` → 400 | AC3 |
| U-FAKE-3 | fakeprovider | opciones | `FailStatus=500` → 500; `Delay` respeta cancelación del contexto | AC3 |
| U-SVC-1 | topics | orden y aplanado | stub que responde en orden inverso con retardos → salida en orden de catálogo | AC1 |
| U-SVC-2 | topics | todo-o-nada | stub que falla en 1 de 4 refs → error `PROVIDER_ERROR`, sin versículos | AC3 |
| U-SVC-3 | topics | concurrencia | stub con retardo 100 ms por ref y timeout 1 s → total < 300 ms (paralelo; rehecho en §11.2, T-09) | AC1 |
| U-SVC-4 | topics | cancelación | primer fallo cancela el resto (`gctx.Done()` observado por el stub; rehecho en §11.2, T-09) | AC3 |
| U-SVC-5 | topics | mapeo timeout | stub que bloquea hasta `ctx.Done()` → `504 PROVIDER_TIMEOUT` con `details.timeout` (límite de tiempo según §11.2, T-09) | AC3 |

### 7.2 Tests de integración (router Gin completo + proveedor falso `httptest`)

Helper `newTestServer(t, opts fakeprovider.Options, timeout)` → arranca `httptest.NewServer(fakeprovider.NewHandler(opts))`, construye `bibleapi.NewClient(fake.URL, …)`, `topics.Service`, `app.NewRouter(...)`, y devuelve el router + contador de peticiones al proveedor (vía `Hook`). En el slice 2 el helper se amplía con `t.TempDir()` para el archivo de favoritos.

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-1 | `GET /health` | 200 `{"status":"ok"}`, 0 peticiones al proveedor | AC5 |
| I-T-2 | `GET /api/v1/topics` | 200, 5 temas en orden, cada uno con 2–4 refs y `label`; 0 peticiones al proveedor | AC1 |
| I-T-3 | Para cada uno de los 5 temas, sin `version` | 200, `version:"rv1960"`, `len(verses) ≥ 1` (y = total de §4.2), todos los `verses[].version == "rv1960"`, cada `text` empieza por `[rv1960]`; rutas al proveedor contienen `/api/read/rv1960/` | AC1 |
| I-T-4 | Para cada tema, `?version=rv1960` | idéntico a I-T-3 | AC1 |
| I-T-5 | Para cada tema, `?version=nvi` | 200; lista de tuplas `(book,chapter,verse)` **idéntica** a la de rv1960; todos `version:"nvi"`, textos `[nvi]…` distintos de los rv1960. Desde el 2026-12-18, la respuesta lleva además `attribution` (§14.6.2) | AC1 |
| I-T-6 | Campos de cada versículo | presentes `book` (nombre canónico, p. ej. `1 Corintios`), `chapter`, `verse`, `text`, `version` y nada más | AC1 |
| I-T-7 | `?version=kjv`, `?version=`, `?version=NVI` | 400 `INVALID_VERSION`, `details.allowed == ["rv1960","nvi"]`, 0 peticiones al proveedor | AC3 |
| I-T-8 | `GET /api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND`, 0 peticiones | AC3 |
| I-T-9 | `GET /api/v1/topics/love/verses?version=kjv` | 404 `TOPIC_NOT_FOUND` (precedencia) | AC3 |
| I-T-10 | Proveedor `FailStatus=500` | 502 `PROVIDER_ERROR`, `details.reason == "upstream_status"`, `upstreamStatus == 500` | AC3 |
| I-T-11 | Proveedor ad hoc que responde `200` cuerpo vacío | 502 `PROVIDER_ERROR`, `reason == "invalid_payload"` | AC3 |
| I-T-12 | Proveedor ad hoc que falla sólo en una referencia del tema (p. ej. `lucas`) | 502, cuerpo sin `verses` (todo-o-nada) | AC3 |
| I-T-13 | Base URL apuntando a un servidor que cierra la conexión sin responder (R5, §13.1) | 502 `PROVIDER_ERROR`, `reason == "network"` | AC3 |
| I-T-14 | `Delay=300ms`, `BIBLE_API_TIMEOUT=50ms` | 504 `PROVIDER_TIMEOUT` en < 250 ms (rehecho en §11.2, T-09) | AC3 |
| I-T-15 | `GET /api/v1/nope` | 404 `ROUTE_NOT_FOUND` | AC3 |
| I-T-16 | `POST /api/v1/topics` | 405 `METHOD_NOT_ALLOWED` | AC3 |
| I-T-17 | Todas las respuestas de error de esta tabla (también I-T-18…I-T-20) | validan contra el esquema del sobre (contract §4): `error.code` y `error.message` no vacíos, sin claves extra | AC3, AC5 |
| I-T-18 | (T-01) Proveedor ad hoc que en `nvi` omite el último versículo de cada rango y en `rv1960` responde completo | Para cada tema: `?version=nvi` → 502 `PROVIDER_ERROR`, `reason == "invalid_payload"`, sin `verses`. Sin `version` → 200 con el total de §4.2. Nunca 200 con tuplas distintas entre versiones | AC1, AC3 |
| I-T-19 | (T-01) Proveedor ad hoc que responde un objeto (un solo versículo) a toda petición, también a los rangos | Los 5 temas → 502 `invalid_payload`, porque todos tienen al menos un rango | AC1, AC3 |
| I-T-20 | (T-02) `GET /api/v1/topics/`, `GET /api/v1/topics/soul/verses/`, `GET /health/`, `GET /API/v1/topics`, `GET /api/v1/Topics/soul/verses` | 404 `ROUTE_NOT_FOUND` con el sobre JSON y `Content-Type: application/json; charset=utf-8`; nunca 301/307/308; sin cabecera `Location`; 0 peticiones al proveedor | AC3, AC5 |

### 7.3 Pruebas manuales (curl)

Con `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build` (o los dos `go run`). Desde 2026-12-09 las dos URLs apuntan al proveedor falso, para que la demo no use la red ni siquiera cuando entra el respaldo. Desde el 2026-12-15 se añaden `YOUVERSION_BASE_URL=http://fakeprovider:8081` y `YOUVERSION_APP_KEY=clave-de-prueba`, por la misma razón y para que no se use la clave real de un `.env` (§12.6.4). En Windows usar `curl.exe`. Con el proveedor falso sano, M-T-3 y M-T-4 muestran además `"provider":"bible-api"`. Las pruebas manuales del respaldo (M-T-13…M-T-16) están en §10.7.4. **Desde el 2026-12-18** el comando de todas estas demos es `docker compose --env-file fake.env --profile fake up --build`, sin las URLs ni la clave en la línea de comandos (§14.6.4).

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-1 | `curl -i localhost:8080/health` | 200 `{"status":"ok"}` | AC5 |
| M-T-2 | `curl -s localhost:8080/api/v1/topics` | 5 temas | AC1 |
| M-T-3 | `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; done` | cada uno 200, `"version":"rv1960"`, ≥ 1 versículo | AC1 |
| M-T-4 | `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | mismas referencias, `[nvi]` | AC1 |
| M-T-5 | `curl -i "localhost:8080/api/v1/topics/soul/verses?version=kjv"` | 400 `INVALID_VERSION` | AC3 |
| M-T-6 | `curl -i localhost:8080/api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND` | AC3 |
| M-T-7 | (actualizada 2026-12-09) `docker compose up --build` **sin** perfil fake y sin variables de proveedor en la sesión (en PowerShell quitar también `FALLBACK_*` y `FAKE_*`); luego `curl -s localhost:8080/api/v1/topics/soul/verses` y `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` | Sin `version`: `200`, `"version":"rv1960"`, `"provider":"bolls.life"`, 5 versículos (Génesis 2:7 … Eclesiastés 12:7) con texto real, que no se copia al repo, sin `<`, `>`, `&…;` ni dobles espacios. Con `nvi`: `502 PROVIDER_ERROR`, `reason:"invalid_payload"`, `details.fallback.reason:"unsupported_version"`. Si Bible API recupera sus datos: `"provider":"bible-api"` y `nvi` → `200`. **Desde el 2026-12-18**, `nvi` → `200` con `"provider":"spanish-bible-api"` y sin clave: M-T-7 (act.) en §14.6.4 | AC1, AC3, AC5 |
| M-T-8 | `FAKE_PROVIDER_FAIL_STATUS=500 FALLBACK_ENABLED=false` + perfil fake | 502 `reason:"upstream_status"`, sin `details.fallback` (se desactiva el respaldo para aislar el error de Bible API; con respaldo, ver M-T-15) | AC3 |
| M-T-9 | `FAKE_PROVIDER_DELAY=10s FALLBACK_ENABLED=false` + perfil fake | 504 `PROVIDER_TIMEOUT` tras ~5 s, sin `details.fallback` (con respaldo, ver M-T-16) | AC3 |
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
- [ ] Proveedor de respaldo (2026-12-09): además, la lista de §10.8.

## 9. Cambios tras la revisión (ae3e553)

Revisión: [`review.md`](review.md), veredicto «Aprobado con observaciones», sin bloqueantes. Decisiones incorporadas a este plan y al [contrato](../contract.md):

| ID | Decisión | Dónde |
|---|---|---|
| T-01 | Un rango incompleto o inexacto del proveedor es un error del proveedor: `502 PROVIDER_ERROR` con `reason:"invalid_payload"`. Los números devueltos deben ser exactamente `from..to`, sin huecos, extras ni duplicados, y un objeto cuenta como un único versículo. Se elimina la tolerancia con `WARN`, con lo que desaparece la contradicción entre §3 y §5.3/U-API-3. | §3, §4.2, §5.3, §6.1 (tarea 12), U-API-3, U-API-9, I-T-18, I-T-19; contrato §2.3 y E9 |
| T-02 | Sin redirecciones: `RedirectTrailingSlash = false` y `RedirectFixedPath = false`. `/api/v1/topics/` y similares → `404 ROUTE_NOT_FOUND` con el sobre JSON. | §3, §5.5, §6.1 (tarea 13), I-T-20, M-T-11; contrato §1 y E14 |
| T-03 | El `HEALTHCHECK` usa el `PORT` configurado (`${PORT:-8080}` en forma *shell*), no un 8080 fijo. | §5.7, §6.1 (tarea 14), M-T-12; contrato §6 |
| F-02 (compartido) | El catálogo de temas define qué versículos se pueden guardar como favorito. `topics.Catalog` expone `HasVerse(book, chapter, verse)`; `favorites` lo consume mediante su interfaz `CatalogLookup`, sin importar `topics` (detalle en [`../favorites/plan.md`](../favorites/plan.md) §8). | §4.2, §5.2, §6.1 (tarea 15), U-CAT-4 |

T-04 y T-05 sólo afectan al README; los corrige el Worker sin cambios de plan. F-01 se trata en [`../favorites/plan.md`](../favorites/plan.md) §9.

## 10. Proveedor de respaldo (2026-12-09)

Origen: [`docs/challenge.md`](../challenge.md), sección «Actualización del entorno (2026-12-09)» (commit `ae88cf7`). Contrato: [`docs/contract.md`](../contract.md) §1, §2, §2.3 (subsección «Proveedor de respaldo»), §5 (E8–E11, `details.fallback` y precedencia), §6, §8 y §9. Donde esta sección difiera de §3–§8, manda esta sección; §3, §4, §5.2, §5.4, §5.7, §7 y §8 ya remiten aquí. **Actualización 2026-12-15:** `nvi` tiene su propio respaldo, YouVersion Platform. Donde §12 difiera de esta sección, manda §12. **Actualización 2026-12-18:** `nvi` tiene un segundo respaldo, API Biblia en español, que no necesita clave. Donde §14 difiera de esta sección, manda §14.

Criterios cubiertos: **AC1** (texto real de `rv1960` aunque Bible API no tenga datos), **AC3** (errores del proveedor con y sin respaldo), **AC5** (contrato, README y Docker coherentes; desviación documentada y visible).

### 10.1 Contexto y desviación consciente

- **Bible API se mudó** a `https://bibleapi.atticus64.deno.net`. Re-verificado el 2026-12-09: `GET /api/read/rv1960/juan/15/16`, `…/rv1960/salmos/42/1-2` y `…/nvi/juan/15/16` → `200` con cuerpo `[]` (también el versículo único, que antes era un objeto); el capítulo `…/rv1960/juan/15` → `"vers":[]`; `/api/versions` responde. El cliente de §5.3 ya lo clasifica como `invalid_payload` (array vacío), en menos de 1 s.
- **Decisión del usuario:** (1) `BIBLE_API_BASE_URL` por defecto = host nuevo; (2) bolls.life como respaldo automático cuando Bible API falla o no devuelve los versículos pedidos, con Bible API como fuente principal; (3) ningún texto bíblico real en el repositorio.
- **Desviación consciente del enunciado** («el texto de cada referencia se recupera de Bible API»). Queda acotada así: Bible API se consulta siempre primero y, mientras responda bien, todo el texto sale de él; bolls.life sólo actúa cuando el intento con Bible API falla; cada respuesta `200` declara en `provider` quién sirvió el texto; y `FALLBACK_ENABLED=false` restaura el comportamiento estricto del enunciado. Consta en el contrato (§2.3) y en el README.
- **Limitación detectada: bolls.life no sirve NVI.** La premisa «bolls.life, con RV1960 y NVI» se cumple sólo a medias: bolls.life lista NVI, pero la tiene **retirada** (§10.2, hallazgo 6). El respaldo cubre sólo `rv1960`. Mientras Bible API siga sin datos, `?version=nvi` responde `502` con `details.fallback.reason = "unsupported_version"`. Se descarta servir otra traducción con la etiqueta `nvi`, porque rompería AC1 («texto NVI»). Hay que comunicarlo al usuario: hasta que Bible API recargue sus datos, la parte `nvi` de AC1 sólo se puede demostrar con el proveedor falso. **Actualización 2026-12-15:** el usuario decidió servir `nvi` desde YouVersion Platform cuando Bible API falla, con la clave del operador (§12). Sin clave, `nvi` sigue respondiendo este `502`. **Actualización 2026-12-18:** ya no: sin clave, la NVI llega de API Biblia en español (§14).

### 10.2 Hallazgos sobre bolls.life (verificados el 2026-12-09)

Fuentes: la documentación de la API (`https://bolls.life/api/` es una SPA que a un cliente HTTP sin JavaScript le responde `404`, así que se leyó su plantilla en el repositorio público del autor, `github.com/Bohooslav/bain`, archivo `django/bolls/templates/bolls/api.html`); `https://bolls.life/static/bolls/app/views/languages.json`; `https://bolls.life/static/bolls/app/views/translations_books.json`; y peticiones reales con **todas** las referencias del catálogo (20 referencias, 33 versículos) en las dos traducciones, más los 20 capítulos completos que las contienen. Las respuestas se analizaron fuera del repositorio; aquí sólo se describen con texto de marcador. El 2026-12-10 (T-10) se añadieron, del repositorio actual del proyecto (`github.com/Bolls-Bible/bain`, sucesor de `Bohooslav/bain`), la documentación `docs/API.md` (actualizada el 31 de marzo de 2026), `django/bolls/urls.py`, `django/bolls/views.py` y `nginx/conf.d/nginx.conf`, y **una** petición real a `POST /get-verses/` (§11.3.2).

1. **Acceso y uso** (corregido el 2026-12-10, T-10: la versión anterior decía que no había límite de tasa). Sin clave ni registro; `Access-Control-Allow-Origin: *`; `robots.txt` sólo excluye `/admin/`; el aviso legal del sitio pide que se le comuniquen infracciones de derechos de autor; no hay términos de uso formales.
   - **bolls.life sí limita la tasa, sin anunciarlo.** Responde `429` desde nginx, sin `Retry-After` ni cabeceras `RateLimit`/`X-RateLimit`. La frase «without limits» venía de la descripción `<meta>` de la página antigua de la API, no de una política de uso, y la documentación actual no la repite.
   - La configuración pública de nginx del proyecto aplica a todas las rutas que empiezan por `/get`, `/api`, `/v2/` y `/dictionary-definition/` un `limit_req` de 24 peticiones/s por IP con ráfaga de 12 y un `limit_conn` de 24 conexiones por IP, y rechaza con `429` en los dos casos.
   - Lo observado es mucho más estricto (revisión §6.8, T-10, 2026-12-10, horas UTC): tras ≈ 60 peticiones en ≈ 17 s (las pruebas en vivo), 13 de 14 intentos de respaldo recibieron `429` durante 1–2 minutos; tras 4 minutos sin peticiones, los 5 temas con 5 s entre ellos → 5/5 `200`; cinco ráfagas de 4 peticiones paralelas en ≈ 30 s → `429` en las dos últimas peticiones. El despliegue monta la configuración de nginx desde el servidor, así que la de producción puede ser otra. **No se puede deducir una tasa segura**: hay que pedir poco y sin ráfagas.
   - La documentación actual pide no recorrer la Biblia con `get-text`/`get-chapter`, porque el servidor es pequeño (un solo núcleo), y ofrece descargar las traducciones completas.
   - **Política de uso** (sustituye a la del 2026-12-09, que hacía una petición por referencia, 2–4 por tema y en paralelo): **una petición por tema** con `POST /get-verses/`, caché en memoria de los éxitos, sin reintentos ni precarga, con `User-Agent: innovasis-bible-api` (§11.3.3, D13–D16).
   - Latencia medida: 0,53–0,57 s por petición de una referencia (4 en paralelo, ≈ 0,55 s); 0,71 s por una sola petición `get-verses` con las 20 referencias del catálogo.
2. **Traducciones** (`languages.json`, grupo «Spanish Español», campo `short_name`, sensible a mayúsculas): `RV1960` («Reina-Valera 1960») y `NVI` («Nueva Versión Internacional, 2015», marcada con `"ablated": true`). Hay otras traducciones españolas (`NTV`, `LBLA`, `PDT`…) que no se usan.
3. **Libros.** `bookid` = número canónico 1–66 (Génesis = 1 … Apocalipsis = 66). Comparado con §4.1 en `RV1960` y en `NVI`: 66 libros, el mismo orden que la columna `#` y el mismo número de capítulos en los 66. Sólo difiere la grafía de un nombre (`Nahum` frente a `Nahúm`), que no importa porque se envía el número.
4. **Endpoints.**

   | Uso | Petición | Respuesta `200` | Ausencias y errores |
   |---|---|---|---|
   | **Elegido desde el 2026-12-10:** las referencias de un tema en una sola petición | `POST /get-verses/` (con barra final). Cuerpo: un array con un elemento por referencia, `[{"translation":"RV1960","book":46,"chapter":11,"verses":[23,24,25,26]}, …]` | Un array interior por elemento, en el orden pedido; en cada interior, los versículos encontrados en el orden de `verses`, con `pk`, `translation`, `book`, `chapter`, `verse` y `text` | Versículo inexistente → **se omite**, sin marcador. Libro inexistente → interior `[]`. Cuerpo no válido → `400 text/html` (según el código del servidor). Detalle en §11.3.2 |
   | **Elegido hasta el 2026-12-10:** varios versículos de un capítulo (ruta marcada como obsoleta en el código del servidor: errata de `get-parallel-verses`) | `POST /get-paralel-verses/` (así, con una sola «l» en *paralel* y **con barra final**), `Content-Type: application/json`, cuerpo `{"translations":["RV1960"],"verses":[23,24,25,26],"book":46,"chapter":11}` | Un array interior por traducción pedida, en el orden de `translations`; cada interior trae un objeto por número pedido, en el orden de `verses` (un número repetido se repite): `[[{"pk":1,"translation":"RV1960","book":46,"chapter":11,"verse":23,"text":"…"}, …]]` | Versículo, capítulo, libro o traducción inexistentes → ese elemento llega como `{"translation":"RV1960"}`, sin `verse` ni `text`, con `200`. Cuerpo vacío o no válido → `400 text/html` («Body json is incorrect»). Sin barra final → `301` a la URL con barra. También acepta los arrays serializados como cadena, como en el ejemplo `curl` de la documentación; nosotros enviamos arrays JSON |
   | Capítulo completo | `GET /get-text/{TR}/{libro}/{cap}/` | `[{"pk","verse","text"}, …]` | Capítulo, libro o traducción inexistentes → `200 []` |
   | Capítulo con comentarios | `GET /get-chapter/{TR}/{libro}/{cap}/` | Como el anterior, más `comment` opcional | — |
   | Un versículo | `GET /get-verse/{TR}/{libro}/{cap}/{v}/` | `{"pk","verse","text","comment"?}` | Inexistente → `404 text/html` («The verse is not found») |

   Se elige `POST /get-paralel-verses/`: la documentación lo indica para obtener uno o varios versículos; supone una petición por referencia, como con Bible API; trae sólo los versículos pedidos; y repite `translation`, `book` y `chapter`, lo que permite validar la respuesta. `get-text` devolvió exactamente el mismo `text` en los 33 versículos del catálogo, así que queda como alternativa documentada si el `POST` dejara de funcionar. **Actualización 2026-12-10 (T-10):** se sustituye por `POST /get-verses/`, que trae todas las referencias de un tema en una sola petición con la misma información para validar (§11.3, D13).
5. **Marcado observado en `RV1960`** (los 33 versículos del catálogo y los 20 capítulos completos):
   - P1. **Dos espacios tras los signos de puntuación interiores** (`,` `;` `:` `.` `?` `!`), casi siempre: en los 20 capítulos hay 1 482 casos con dos espacios y 11 con uno; los 33 versículos del catálogo tienen al menos uno. Muy de vez en cuando también entre dos palabras. Nunca hay espacios al principio ni al final. Forma: `"Texto A,  texto B;  texto C."`.
   - P2. **`<br>` como salto de línea** en poesía y en citas: en el catálogo, Salmos 42:1 y 42:2 (uno en cada versículo); en los 20 capítulos, 44 en total. Siempre a mitad del versículo, casi siempre justo tras un signo de puntuación (42 de 44; los otros 2, tras una letra), y seguido de un espacio o directamente del texto: `"Texto A,<br> texto B"`, `"Texto A;<br>texto B"`, `"Texto A<br> texto B"`. Por eso `<br>` se sustituye por un espacio y no se elimina sin más: si no, quedarían palabras pegadas.
   - P3. Ninguna otra etiqueta, ninguna entidad HTML, ningún dígito, comilla, espacio duro (U+00A0) ni carácter de control. En los versículos del catálogo aparecen `¿`, `?`, `,`, `.`, `:` y `;`; en los capítulos completos, también `¡`, `!` y paréntesis.
   - P4. `comment` (notas del traductor, con su propio marcado) no aparece en `RV1960`; sí en algunas respuestas `NVI` de `get-verse`. Nunca es texto del versículo.
6. **NVI retirada.** Los 33 versículos del catálogo en `NVI` devuelven **el mismo** `text`: un aviso del operador del sitio, en español, que explica que la editorial le prohibió publicar esa traducción (1 346 caracteres; 1 251 sin etiquetas). Lleva 11 `<br>` (párrafos separados por `<br><br>`), 3 viñetas `•` y un enlace `<a href="…">…</a>`. Su forma, con texto de marcador: `"Aviso, párrafo 1.<br><br>Aviso, párrafo 2.<br><br>…<br>• Viñeta con <a href=\"https://example.invalid/\">enlace</a><br>• Viñeta"`. Ese es el «versículo» de ~1,5 KB con `<br>` y `<a>` que se había observado: no son encabezados ni notas mezclados con el versículo, sino un reemplazo completo del texto, sin rastro del versículo. Por eso bolls.life no puede servir `nvi`.

### 10.3 Decisiones

| # | Tema | Decisión |
|---|---|---|
| D1 | Proveedores | Principal: Bible API (`BIBLE_API_BASE_URL`, defecto `https://bibleapi.atticus64.deno.net`), con el cliente de §5.3 sin cambios de comportamiento. Respaldo: bolls.life (`FALLBACK_BASE_URL`, defecto `https://bolls.life`), con un cliente nuevo en `internal/bolls`. Valores de `provider`: `"bible-api"` y `"bolls.life"`. |
| D2 | Disparador | El intento con Bible API devuelve un error de proveedor de **cualquier** clase: `network`, `upstream_status`, `invalid_payload` (incluye `[]`, cuerpo vacío y rango inexacto) o `timeout`. Condiciones adicionales: `FALLBACK_ENABLED=true`, versión servida por el respaldo y contexto de la petición entrante aún vivo (si el cliente se fue, no se intenta). E5 y E6 nunca llegan a los proveedores. |
| D3 | Alcance | Tema completo: se piden a bolls.life **todas** las referencias y se descarta lo que Bible API hubiera devuelto, aunque fuera casi todo. Una respuesta nunca mezcla proveedores, así que el texto de un tema es homogéneo y `provider` describe toda la respuesta. Todo-o-nada y rango exacto (T-01) se aplican igual al respaldo. |
| D4 | Versiones | Mapa fijo en `internal/bolls`: `rv1960 → "RV1960"`. `nvi` no tiene entrada (§10.2, hallazgo 6): no se llama a bolls.life y el error lleva `details.fallback.reason = "unsupported_version"`. No se sustituye por otra traducción. Si bolls.life restaurara NVI, la prueba en vivo LT-2 lo detectaría y bastaría con añadir la entrada al mapa (cambio de plan y de código). |
| D5 | Plazos | Separados y secuenciales: `BIBLE_API_TIMEOUT` (5 s, sin cambios) para el intento principal y `FALLBACK_TIMEOUT` (5 s) para el de respaldo. Cada intento crea su `context.WithTimeout` a partir del **contexto de la petición**, nunca del contexto del intento anterior, que puede haber vencido ya. Un plazo compartido dejaría sin tiempo al respaldo justo cuando Bible API se cuelga. Peor caso ≈ 10 s con los valores por defecto (`BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT`); el operador lo acota bajando cualquiera de los dos. Caso actual ≈ 1–1,5 s. El `http.Server` no tiene `WriteTimeout`, así que 10 s no cortan la respuesta. |
| D6 | Fallo de ambos | Gana el **error de Bible API** (estado, `code`, `message`, `details.reason`/`upstreamStatus`/`timeout`, igual que E8–E11 sin respaldo) y se añade `details.fallback` con el resultado de bolls.life (contrato §5). Motivo: el respaldo sólo convierte fallos en éxitos y nunca cambia el estado ni el `code` de un fallo, así que los clientes que ya tratan E8–E11 no cambian. Con `FALLBACK_ENABLED=false` no hay `details.fallback`. |
| D7 | Transparencia | Campo de nivel superior `provider` en toda respuesta `200` de `GET /topics/{id}/verses`, después de `version`. No va dentro de cada versículo, para que un versículo se pueda seguir guardando como favorito tal cual (contrato §2.3 y §3). Logs `WARN` sin texto bíblico: `provider fallback used` (tema, versión, clase y referencia del fallo principal) y `provider fallback failed` (clases de ambos fallos). |
| D8 | Configuración | `FALLBACK_ENABLED` (`true`), `FALLBACK_BASE_URL` (`https://bolls.life`) y `FALLBACK_TIMEOUT` (`5s`). Los nombres describen la función y no la marca, porque en las demos el respaldo apunta al proveedor falso. Validación en el contrato §6. |
| D9 | Proveedor falso | Emula también bolls.life en el mismo proceso y puerto (`POST /get-paralel-verses/`), con texto de marcador que reproduce P1 y P2 y un aviso sintético de traducción retirada para `NVI`. Opciones nuevas: `FAKE_PROVIDER_EMPTY` (Bible API responde `200 []`, como hoy), `FAKE_BOLLS_DELAY` y `FAKE_BOLLS_FAIL_STATUS`. Así el respaldo se puede demostrar sin red. |
| D10 | Libros | `bible.Book` gana `Number` (1–66), explícito en cada entrada del registro: columna `#` de §4.1 = `bookid` de bolls.life. Vive en `internal/bible/books.go` porque es un metadato bíblico general, no algo propio de bolls.life. |
| D11 | Redirecciones | El cliente bolls **no sigue redirecciones** (`CheckRedirect` devuelve `http.ErrUseLastResponse`): un `3xx` es `upstream_status`. Con un `POST`, seguir un `301` lo convertiría en un `GET` sin cuerpo y el error sería más confuso. |
| D12 | Derechos de autor | Sin cambios: el servicio retransmite el texto en cada petición y no lo guarda. Fixtures, proveedor falso y documentación usan sólo texto de marcador; las pruebas en vivo no imprimen texto, sólo referencias, cantidades y longitudes. |

**Actualización 2026-12-10 (T-10):** las decisiones D13–D17 están en §11.3.3. Matizan tres de las anteriores:
- D3: el tema completo se pide en **una sola** petición.
- D9: el proveedor falso emula `POST /get-verses/` en lugar de `get-paralel-verses`.
- D12: el texto de bolls.life puede quedarse **en memoria** hasta `FALLBACK_CACHE_TTL`, pero nunca en disco ni en logs.

**Actualización 2026-12-15:** las decisiones D18–D31 están en §12.3. Amplían estas:
- D1: un tercer proveedor, `"youversion"`, sólo para `nvi`.
- D2 y D4: cada versión tiene su respaldo. `nvi` va a YouVersion si está activo, y sigue sin entrada en el mapa de bolls.life.
- D6: `details.fallback` describe el respaldo de la versión y, tras un `429` de YouVersion, puede llevar `retryAfter`.
- D7: `attribution` acompaña a `provider` cuando sirve YouVersion.
- D8: `FALLBACK_ENABLED` es el interruptor de todos los respaldos.
- D9: el proveedor falso emula también YouVersion.
- D11: tampoco el cliente de YouVersion sigue redirecciones.
- D12: la caché de YouVersion sigue el `Cache-Control` de cada respuesta.

**Actualización 2026-12-18:** las decisiones D32–D42 están en §14.3. Amplían estas:
- D1: un cuarto proveedor, `"spanish-bible-api"`, sólo para `nvi`.
- D2 y D6: `nvi` tiene dos respaldos, que se prueban en orden. `details.fallback` describe el último que se intentó.
- D7: `attribution` acompaña a toda respuesta `nvi`, la sirva quien la sirva.
- D9: el proveedor falso emula también API Biblia en español, y las demos usan `fake.env`.
- D11: tampoco el cliente nuevo sigue redirecciones.
- D12: su caché, como la de YouVersion, sigue el `Cache-Control` de cada respuesta.

### 10.4 Diseño

**Actualización 2026-12-10 (T-08, T-10):** la ruta `POST /get-verses/` con una petición por tema, `topics.BatchProvider`, la caché del respaldo y `FALLBACK_CACHE_TTL` se describen en §11.3.4. Donde difiera de §10.4.1–§10.4.7, manda §11.3.4.

**Actualización 2026-12-15:** `NewService(catalog, primary, fallbacks ...Source)`, `Attributor`, `Result.Attribution`, `Error.RetryAfter` y el cliente `youversion` están en §12.4. Donde difiera de §10.4 o de §11.3.4, manda §12.4.

**Actualización 2026-12-18:** el servicio prueba todos los respaldos que sirven la versión, y el cliente `spanishbible` sirve `nvi` sin clave (§14.4). Donde difiera de §10.4, de §11.3.4 o de §12.4, manda §14.4.

#### 10.4.1 Paquetes nuevos y cambiados

```
internal/provider/provider.go    // NUEVO: Verse, Kind, Error (con Provider) y los nombres "bible-api" / "bolls.life"
internal/bolls/client.go         // NUEVO: cliente bolls.life (POST /get-paralel-verses/) y mapa de versiones
internal/bolls/clean.go          // NUEVO: limpieza del HTML de text (§10.5)
internal/bible/books.go          // Book.Number y BookByNumber
internal/bibleapi/client.go      // usa provider.*; Passage recibe bible.Book (comportamiento de §5.3 intacto)
internal/topics/service.go       // fuente principal + respaldo opcional; Result con Provider
internal/topics/handler.go       // campo "provider" en la respuesta
internal/apierr/apierr.go        // forma de añadir details.fallback a ProviderError/ProviderTimeout
internal/config/config.go        // FALLBACK_*; nuevo defecto de BIBLE_API_BASE_URL
internal/fakeprovider/handler.go // + POST /get-paralel-verses/, Empty, BollsDelay, BollsFailStatus
cmd/api/main.go                  // crea el cliente bolls si FALLBACK_ENABLED; registra la configuración
```

Dependencias: `topics` → `provider`, `bible`; `bibleapi` y `bolls` → `provider`, `bible`; `cmd/api` lo une todo. `topics` no importa ningún cliente concreto, así que no hay ciclos (los tests en vivo de `bolls` pueden importar `topics` para recorrer el catálogo). `favorites` sigue sin importar `bibleapi`, `bolls` ni `provider`, de modo que la garantía de [`../favorites/plan.md`](../favorites/plan.md) (guardar, listar y borrar no pueden llamar a ningún proveedor) se mantiene por construcción; por eso ese plan no cambia.

#### 10.4.2 Tipos

```go
// internal/provider (nuevo)
const (
    NameBibleAPI = "bible-api"
    NameBolls    = "bolls.life"
)
type Verse struct { Number int; Text string }
type Kind string // "upstream_status" | "invalid_payload" | "network" | "timeout"
type Error struct { Provider string; Kind Kind; UpstreamStatus int; Ref string; Err error }
func (e *Error) Error() string; func (e *Error) Unwrap() error

// internal/bible (cambia Book)
type Book struct { Number int; Slug, Name string; Chapters int } // Number = columna # de §4.1
func BookByNumber(n int) (Book, bool)                          // lo usa el proveedor falso

// internal/bibleapi (cambia la firma; puede conservar alias: type Verse = provider.Verse, etc.)
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) // usa book.Slug

// internal/bolls (nuevo)
func NewClient(baseURL string, hc *http.Client) *Client // hc nil → &http.Client{CheckRedirect: … http.ErrUseLastResponse}
func (c *Client) Supports(v bible.Version) bool         // true sólo para rv1960
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) // usa book.Number
var ErrUnsupportedVersion = errors.New("bolls: version not served") // Passage con nvi: ninguna petición HTTP

// internal/topics (cambian VerseProvider, NewService y Verses)
type VerseProvider interface {
    Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
}
type Source struct {
    Name     string                   // provider.NameBibleAPI | provider.NameBolls
    Provider VerseProvider
    Timeout  time.Duration
    Supports func(bible.Version) bool // nil = todas las versiones
}
func NewService(catalog *Catalog, primary Source, fallback *Source) *Service // fallback nil = respaldo desactivado
type Result struct { Topic Topic; Provider string; Verses []VerseDTO }
func (s *Service) Verses(ctx context.Context, topicID string, v bible.Version) (Result, error)
```

`bibleapi` rellena `Error.Provider = "bible-api"`, y `bolls`, `"bolls.life"`. Si se conservan alias en `bibleapi` para reducir el cambio, U-API-1…U-API-9 sólo cambian la llamada (un `bible.Book` en lugar del slug).

#### 10.4.3 Algoritmo de `Service.Verses`

1. `catalog.Get(topicID)`; si no existe → 404 `TOPIC_NOT_FOUND` (como hoy).
2. `res, err := s.attempt(ctx, s.primary, topic, v)`. `attempt` es el código actual de §5.4, pasos 3–5: `context.WithTimeout(ctx, src.Timeout)`, `errgroup`, una goroutine por referencia, todo-o-nada y aplanado en orden de catálogo.
3. Sin error → `Result{Provider: s.primary.Name}`.
4. Con error, se devuelve el error del principal (mapeado como en §5.4, paso 4, con `s.primary.Timeout`) **sin intentar el respaldo** si:
   - `s.fallback == nil` → sin `details.fallback`;
   - `ctx.Err() != nil` (el cliente canceló la petición) → sin `details.fallback`;
   - `s.fallback.Supports` existe y devuelve `false` para `v` → con `details.fallback = {provider, reason:"unsupported_version"}`.
5. `res2, err2 := s.attempt(ctx, *s.fallback, topic, v)`, con un plazo **nuevo** derivado de `ctx`. Sin error → `slog.Warn("provider fallback used", …)` y `Result{Provider: s.fallback.Name}`. Lo que devolvió el paso 2 no se usa.
6. Con error → `slog.Warn("provider fallback failed", …)` y error del principal + `details.fallback = {provider, reason: clase}`, más `upstreamStatus` si la clase es `upstream_status`, o `timeout: s.fallback.Timeout.String()` si venció el plazo del respaldo (misma regla que E11: vencido el plazo del intento, `timeout` gana sobre el primer error).

El mapeo del error de un intento se factoriza en una función que recibe el contexto del intento, el error y el plazo, y devuelve la clase y el `upstreamStatus`. Sirve igual para el principal (→ `apierr`) y para el respaldo (→ `details.fallback`). El handler escribe el error tal cual con `apierr.Write`.

#### 10.4.4 Cliente `bolls`

- Petición: `POST {base}/get-paralel-verses/` (barra final obligatoria), `Content-Type: application/json`, `Accept: application/json`, `User-Agent: innovasis-bible-api`. Cuerpo: `{"translations":[CODE],"verses":[from, from+1, …, to],"book":book.Number,"chapter":chapter}`, con `CODE` del mapa de D4. Se usa `http.NewRequestWithContext`; el `http.Client` no lleva `Timeout` propio, porque el plazo lo pone el servicio.
- Errores, con las mismas clases que `bibleapi` (§5.3): fallo de `Do` con el plazo vencido → `timeout`; otro fallo de `Do` → `network`; estado fuera de 200–299, incluidos los `3xx` (D11) → `upstream_status`, tras drenar y cerrar el cuerpo; el cuerpo se lee con `io.LimitReader(…, 1<<20)`, y un fallo de lectura por plazo → `timeout`. `Ref` para los logs: `"RV1960 46 11:23-26"`.
- Decodificación y validación (cualquier violación → `invalid_payload`):
  1. Tras recortar espacios, el cuerpo es un array JSON con **exactamente un** elemento (se pidió una traducción), y ese elemento es un array.
  2. Cada objeto del array interior trae `verse` (entero), `text` (cadena), `book` (entero), `chapter` (entero) y `translation` (cadena). Se decodifica a campos puntero para distinguir «ausente» de «cero». El marcador de ausencia de bolls.life (`{"translation":"RV1960"}`, sin `verse` ni `text`) es inválido. `pk`, `comment` y cualquier otro campo se ignoran.
  3. `translation == CODE`, `book == book.Number` y `chapter == chapter`.
  4. **Rango exacto (T-01)**: cada `verse` en `[from, to]`, sin repetidos, y exactamente `to - from + 1` objetos.
  5. `text` se limpia según §10.5. Un versículo con marcado no permitido, o vacío tras la limpieza, es inválido.
  6. El resultado se ordena por número de versículo (bolls.life respeta el orden pedido, pero no se confía en ello).
- `Passage` con una versión sin entrada en el mapa devuelve `ErrUnsupportedVersion` sin hacer ninguna petición. El servicio nunca lo llama así; es una protección.

#### 10.4.5 Handler y respuesta

`versesResponse` gana ``Provider string `json:"provider"` `` entre `Version` y `Verses`, y el handler usa `Result`. El orden de validación (E6 → E5) y el resto de la forma no cambian (contrato §2.3).

#### 10.4.6 Configuración, `main` y compose

- `config.Config` gana `FallbackEnabled bool`, `FallbackBaseURL string` y `FallbackTimeout time.Duration`. Constantes: `DefaultBibleAPIBaseURL = "https://bibleapi.atticus64.deno.net"`, `DefaultFallbackBaseURL = "https://bolls.life"`, `DefaultFallbackTimeout = 5 * time.Second`. Parseo y validación según el contrato §6: `strconv.ParseBool` para `FALLBACK_ENABLED`, la misma función de validación de URL para las dos bases, y las dos URLs y los dos plazos se validan siempre.
- `cmd/api/main.go`: `primary := topics.Source{Name: provider.NameBibleAPI, Provider: bibleapi.NewClient(…), Timeout: cfg.BibleAPITimeout}`. Si `cfg.FallbackEnabled`: `fb := bolls.NewClient(cfg.FallbackBaseURL, nil)` y `&topics.Source{Name: provider.NameBolls, Provider: fb, Timeout: cfg.FallbackTimeout, Supports: fb.Supports}`; si no, `nil`. El log de arranque añade `fallbackEnabled`, `fallbackBaseUrl` y `fallbackTimeout`.
- `docker-compose.yml`, servicio `api`: `BIBLE_API_BASE_URL: ${BIBLE_API_BASE_URL:-https://bibleapi.atticus64.deno.net}`, `FALLBACK_ENABLED: ${FALLBACK_ENABLED:-true}`, `FALLBACK_BASE_URL: ${FALLBACK_BASE_URL:-https://bolls.life}`, `FALLBACK_TIMEOUT: ${FALLBACK_TIMEOUT:-5s}`. Servicio `fakeprovider`: `FAKE_PROVIDER_EMPTY: ${FAKE_PROVIDER_EMPTY:-false}`, `FAKE_BOLLS_DELAY: ${FAKE_BOLLS_DELAY:-0s}`, `FAKE_BOLLS_FAIL_STATUS: ${FAKE_BOLLS_FAIL_STATUS:-}`.

#### 10.4.7 Proveedor falso

`Options` gana `Empty bool`, `BollsDelay time.Duration` y `BollsFailStatus int`. `ConfigFromEnv` lee `FAKE_PROVIDER_EMPTY` (`strconv.ParseBool`), `FAKE_BOLLS_DELAY` (≥ 0) y `FAKE_BOLLS_FAIL_STATUS` (100–599).

- `GET /api/read/…` (Bible API): `Delay` → `FailStatus` → si `Empty`, `200 []` → comportamiento de §5.6. `Delay`, `FailStatus` y `Empty` sólo afectan a esta ruta.
- `POST /get-paralel-verses/` (bolls.life): `BollsDelay` (respetando la cancelación) → `BollsFailStatus` → decodificar `{"translations":[…],"verses":[…],"book":n,"chapter":n}`. Si el cuerpo no es JSON válido o le falta un campo → `400` con `Content-Type: text/html; charset=utf-8` y cuerpo `Body json is incorrect`. Respuesta: un array interior por traducción, en orden, y en cada uno un objeto por número de `verses`, en el orden pedido:
  - `RV1960`, libro 1–66, `1 ≤ chapter ≤ Chapters` y `1 ≤ verse ≤ 176` (máximo de versículos de un capítulo, Salmos 119) → `{"pk": book*1000000 + chapter*1000 + verse, "translation":"RV1960", "book", "chapter", "verse", "text": T}`, con el texto **crudo** de marcador `T = "[RV1960] " + book.Name + " " + chapter + ":" + verse + " —  texto de prueba,<br>respaldo bolls"`. Reproduce P1 (dos espacios) y P2 (`<br>` sin espacio detrás). Limpio queda, por ejemplo, `"[RV1960] Juan 15:16 — texto de prueba, respaldo bolls"`.
  - `NVI` con una referencia válida → el mismo objeto con el **aviso sintético** `BollsNotice = "Aviso de marcador: traducción retirada por el operador.<br><br>Más información en <a href=\"https://example.invalid/\">example.invalid</a>"`, que emula el hallazgo 6.
  - Cualquier otra traducción, o libro, capítulo o versículo fuera de rango → `{"translation": "<código recibido>"}`, como el real.
- Sigue prohibido incluir texto bíblico real.
- Para los payloads inválidos del respaldo, los tests usan servidores `httptest` ad hoc, igual que con Bible API.

#### 10.4.8 README (lo actualiza el Worker)

- Aviso del proveedor (2026-12-09): host nuevo sin datos; respaldo bolls.life sólo para `rv1960`; `nvi` → `502` mientras Bible API no recargue; campo `provider`; la desviación consciente y cómo desactivarla (`FALLBACK_ENABLED=false`).
- Tabla de variables = contrato §6, incluido el proveedor falso.
- Demo sin red: las dos URLs al proveedor falso (§7.3). Demo del respaldo sin red: añadir `FAKE_PROVIDER_EMPTY=true` (M-T-14). Variantes bash y PowerShell.
- En PowerShell, la lista de `Remove-Item Env:` (patrón de T-05) incluye `FALLBACK_ENABLED`, `FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT`, `FAKE_PROVIDER_EMPTY`, `FAKE_BOLLS_DELAY` y `FAKE_BOLLS_FAIL_STATUS`.
- Sección «Pruebas en vivo (opcionales)» con el comando de §10.7.3 y el aviso de que usan la red y no forman parte de `go test ./...`.
- Guía manual: M-T-7 nueva, M-T-8/M-T-9 con `FALLBACK_ENABLED=false` y M-T-13…M-T-16.

### 10.5 Reglas de limpieza del texto de bolls.life

Se aplican **sólo** al campo `text` de cada versículo y en este orden. Son deterministas y no dependen de la traducción.

**Actualización 2026-12-15:** L5–L7 pasan a una función compartida, `provider.PlainText`, que también usa YouVersion (§12.3, D26). Para bolls.life no cambia nada.

| # | Regla |
|---|---|
| L1 | Sólo se usa `text`. `comment` (notas y referencias del traductor), `pk` y cualquier otro campo se ignoran: nunca se añaden al texto. |
| L2 | Las etiquetas se buscan con la expresión `<[^>]*>`. Permitidas, sin distinguir mayúsculas: los saltos de línea `<br>`, `<br/>`, `<br />` y `</br>`, que **se sustituyen por un espacio**; y la cursiva `<i>` y `</i>`, que se eliminan conservando su contenido (la documentación de bolls.life avisa de que pueden aparecer). |
| L3 | Cualquier otra etiqueta (`<a …>`, `<sup>`, `<S>`, `<span>`, `<p>`…) **invalida el versículo** → `invalid_payload`; el log `WARN` registra el nombre de la etiqueta, nunca el texto. Motivo: su contenido puede no ser texto del versículo (enlaces, números de nota, números Strong), y es preferible un `502` visible a servir texto contaminado. Esta regla rechaza el aviso de traducción retirada (hallazgo 6) aunque bolls.life lo pusiera algún día en `RV1960`. |
| L4 | Se decodifican las entidades HTML con `html.UnescapeString` (`&amp;`, `&quot;`, `&#39;`, `&nbsp;`, numéricas…). Hoy no aparecen (P3), pero `text` es HTML según la documentación. Se aplica después de L2–L3, así que `&lt;i&gt;` no se toma por una etiqueta permitida; el `<i>` literal que produce lo rechaza L7 (cambio del 2026-12-10, T-08: antes quedaba en el texto). |
| L5 | Cada secuencia de espacios en blanco Unicode (`unicode.IsSpace`, que incluye el U+00A0 de `&nbsp;`, `\n` y `\t`) se colapsa en un solo espacio y se recortan los extremos: `strings.Join(strings.Fields(s), " ")`, como en `bibleapi`. |
| L6 | Si el resultado queda vacío → `invalid_payload`. |
| L7 | (2026-12-10, T-08; precisada el 2026-12-13, T-11) **Garantía final**: si el resultado contiene `<`, `>` o un `&` seguido de una letra ASCII o de `#` (expresión `&[A-Za-z#]`) → `invalid_payload`. Lo último abarca cualquier referencia de carácter HTML, conocida o no, con o sin `;`: `&lt;`, `&lt`, `&#60`, `&#x3c`, `&foo`. Da igual de dónde venga: una etiqueta sin cerrar (`<br`), un `<` o `>` suelto, una entidad decodificada por L4 (`&lt;…&gt;`, `&#60;`, `&lt` sin `;`) o una doble codificación, con o sin `;` (`&amp;lt;` deja `&lt;` y `&amp;lt` deja `&lt`). Un `&` seguido de un espacio, un signo, una cifra o el final del texto sí se acepta. El error es un mensaje fijo, sin texto del versículo. Con L5 y L6, define «limpio», lo mismo que exigen LT-1 y M-T-7: sin `<`, `>`, referencias de carácter, dobles espacios ni espacios en los extremos, y no vacío. Motivos en §11.1 y §11.7. |

No se hace nada más: ni normalización Unicode, ni cambios de comillas o signos (`¿` y `¡` se conservan), ni recortes de longitud.

Ejemplos (texto de marcador):

| `text` crudo | Resultado |
|---|---|
| `"Texto A,  texto B;  texto C."` (P1) | `"Texto A, texto B; texto C."` |
| `"Texto A,<br> texto B;<br>texto C?"` (P2, con y sin espacio tras `<br>`) | `"Texto A, texto B; texto C?"` |
| `"Texto A<BR/>texto B</br> texto C"` | `"Texto A texto B texto C"` |
| `"Texto <i>A</i>  B"` | `"Texto A B"` |
| `"Texto A &amp; B&nbsp; C\n"` | `"Texto A & B C"` |
| `"Aviso.<br><br>Más en <a href=\"https://example.invalid/\">enlace</a>"` (hallazgo 6) | `invalid_payload` (etiqueta `a`) |
| `"Texto A<sup>1</sup> texto B"` | `invalid_payload` (etiqueta `sup`) |
| `" <br> <i></i> "` | `invalid_payload` (vacío) |
| `"Texto A<br"` y `"Texto A < B"` (2026-12-10) | `invalid_payload` (L7: etiqueta sin cerrar; `<` suelto) |
| `"Texto &lt;i&gt;A&lt;/i&gt;"` (2026-12-10; antes daba `"Texto <i>A</i>"`) | `invalid_payload` (L7: `<` y `>` tras decodificar) |
| `"Texto A &amp;lt;br&amp;gt; B"` (2026-12-10) | `invalid_payload` (L7: tras una decodificación queda la entidad `&lt;`) |
| `"Texto A &amp;lt B"` (2026-12-13) | `invalid_payload` (L7: tras una decodificación queda `&lt`, sin `;`) |
| `"Texto A&B"` (2026-12-13) | `invalid_payload` (L7: `&` seguido de una letra; falso positivo aceptado, §11.7) |
| `"Texto A &, B"` (2026-12-13) | `"Texto A &, B"` (un `&` seguido de un signo no es una referencia) |

### 10.6 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`. Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

16. `feat(bible): canonical book numbers` — `Book.Number` explícito en las 66 entradas (columna `#` de §4.1) y `BookByNumber`; U-BIB-4.
17. `chore(provider): shared provider types and Book-based Passage` — `internal/provider`; `bibleapi` adopta `provider.*` y la firma con `bible.Book`; `topics` se adapta con una sola fuente. Sin cambios de comportamiento: U-API-1…9, U-SVC-1…5 y los I-T-* siguen pasando; U-API-10.
18. `feat(config): new Bible API host and fallback settings` — defaults y validación (contrato §6) y servicio `api` de compose; U-CFG-1 actualizado y U-CFG-4.
19. `feat(bolls): bolls.life client with HTML cleaning` — §10.4.4 y §10.5; U-BOL-1…10.
20. `feat(fakeprovider): emulate bolls.life and an empty Bible API` — §10.4.7, `cmd/fakeprovider` y servicio `fakeprovider` de compose; U-FAKE-4…6.
21. `feat(topics): fall back to bolls.life and expose provider` — §10.4.3, §10.4.5, `details.fallback` en `apierr` y cableado en `main`; U-SVC-6…13, I-T-3…5 actualizados e I-T-21…28. El helper de integración recibe la configuración del respaldo, **desactivado por defecto**, para que I-T-10…I-T-14, I-T-18 e I-T-19 conserven sus expectativas. Ningún test automático construye clientes desde `config.Load()` ni usa las URLs reales.
22. `test(live): opt-in checks against the real providers` — LT-1…LT-4 con la etiqueta de compilación `live` (§10.7.3); resultado de una ejecución en `docs/topics/worker-notes.md`, sin texto bíblico.
23. `docs(readme): provider move, bolls.life fallback and live tests` — §10.4.8; verificar M-T-7 y M-T-13…M-T-16.

### 10.7 Plan de pruebas

Convenciones de §7: tablas, `t.Parallel()` donde se pueda, sólo `httptest` (salvo §10.7.3) y aserciones sobre estado HTTP, `error.code` y `details`, nunca sobre `message`. Los fixtures son texto de marcador que reproduce P1, P2 y el hallazgo 6.

**Actualización 2026-12-10:** §11.5 cambia o sustituye estos tests: U-BOL-1…U-BOL-3, U-BOL-5…U-BOL-10, U-SVC-12, U-FAKE-4, U-FAKE-5, I-T-3…I-T-5, I-T-21, I-T-22, I-T-24…I-T-26, LT-1, LT-2, LT-4 y M-T-7. Añade U-CFG-5, U-BOL-11, U-BOL-12, U-SVC-14…U-SVC-18, I-T-29…I-T-31, M-T-17 y M-T-18. Los tests con tiempo siguen las reglas R1–R4 de §11.2.

**Actualización 2026-12-15:** §12.6 actualiza U-CFG-1, U-SVC-1…U-SVC-18, I-T-17, LT-4 y M-T-7. Añade U-CFG-6…U-CFG-8, U-BIB-5, U-PRV-1, U-SEC-1, U-YV-1…U-YV-10, U-SVC-19…U-SVC-22, U-FAKE-7…U-FAKE-9, I-T-32…I-T-41, LT-5 y M-T-19…M-T-24. I-T-22 y U-SVC-10 siguen valiendo tal cual, porque el helper deja YouVersion inactivo por defecto.

**Actualización 2026-12-18 (T-12):** U-BOL-9 provoca el error de red según la regla R5 (§13.1).

**Actualización 2026-12-18:** §14.6 actualiza U-CFG-1, U-SVC-20, I-T-5, I-T-17, I-T-33, I-T-39, LT-4, M-T-7 y M-T-19…M-T-23. Añade U-CFG-9, U-BIB-6, U-BIB-7, U-UP-1, U-UP-2, U-SB-1…U-SB-13, U-SVC-23…U-SVC-26, U-FAKE-10…U-FAKE-12, I-T-42…I-T-49, LT-6 y M-T-25…M-T-29. Las demos con el proveedor falso, M-T-14…M-T-18 incluidas, usan `fake.env` (§14.6.4).

**Actualización 2026-12-20 (T-15, T-16 y T-17):** §15.6 actualiza U-CFG-1, U-SB-1…U-SB-7, U-SB-9, U-SB-11 y U-SB-12. Añade U-SB-14 e I-T-50.

#### 10.7.1 Tests unitarios

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 (act.) | config | defaults sin env | además de §7.1: `BibleAPIBaseURL = https://bibleapi.atticus64.deno.net`, `FallbackEnabled = true`, `FallbackBaseURL = https://bolls.life`, `FallbackTimeout = 5s` | AC5 |
| U-CFG-4 | config | variables del respaldo (tabla) | `FALLBACK_ENABLED`: `false`, `0`, `FALSE` → `false`; `true`, `1`, `True` → `true`; vacío → `true`; `si`, `yes`, `on` → error. `FALLBACK_TIMEOUT`: `0`, `-1s`, `abc` → error. `FALLBACK_BASE_URL`: `ftp://x` y `bolls.life` (sin esquema) → error; la `/` final se recorta. Con `FALLBACK_ENABLED=false`, una URL o un plazo inválidos siguen dando error | AC5 |
| U-BIB-4 | bible | números de libro | `Number == índice + 1` en los 66; `genesis` 1, `deuteronomio` 5, `salmos` 19, `eclesiastes` 21, `mateo` 40, `lucas` 42, `juan` 43, `hechos` 44, `romanos` 45, `1-corintios` 46, `efesios` 49, `colosenses` 51, `2-tesalonicenses` 53, `1-timoteo` 54, `1-pedro` 60, `apocalipsis` 66 (los 15 libros del catálogo y los extremos); `BookByNumber(0)` y `BookByNumber(67)` → `false` | AC1 |
| U-API-10 | bibleapi | proveedor en el error | todo `*provider.Error` de `bibleapi` lleva `Provider == "bible-api"`; la ruta pedida sigue usando `book.Slug` | AC3 |
| U-BOL-1 | bolls | petición | método `POST`, ruta exacta `/get-paralel-verses/`, `Content-Type: application/json`; cuerpo `{"translations":["RV1960"],"verses":[23,24,25,26],"book":46,"chapter":11}` para `1-corintios` 11:23-26 y `"verses":[16]` con `"book":43` para `juan` 15:16 | AC1 |
| U-BOL-2 | bolls | respuesta válida | array interior desordenado (`26,24,23,25`) → 23..26 ordenados; `pk` y `comment` se ignoran (un `comment` con texto de marcador no aparece en ningún `Text`); los errores llevan `Provider == "bolls.life"` | AC1 |
| U-BOL-3 | bolls | limpieza (tabla) | las cinco primeras filas de ejemplos de §10.5, más `<BR>` y `<br />` → resultado exacto | AC1 |
| U-BOL-4 | bolls | marcado no permitido | aviso sintético con `<a href>` (hallazgo 6), `<sup>1</sup>`, `<S>123</S>`, `<span>…</span>`, `<p>` → `Kind=invalid_payload` | AC1, AC3 |
| U-BOL-5 | bolls | forma inválida (tabla) | cuerpo vacío, `null`, `{}`, `[]`, `[[]]`, dos arrays interiores, interior que no es array, JSON roto, cuerpo HTML → `invalid_payload` | AC3 |
| U-BOL-6 | bolls | elemento inválido (tabla) | `{"translation":"RV1960"}` (marcador de ausencia de bolls.life), falta `text`, `verse:"16"`, `text:null`, `book` 45 cuando se pidió 46, `chapter` distinto, `translation:"NVI"` cuando se pidió `RV1960`, texto vacío tras limpiar → `invalid_payload` | AC3 |
| U-BOL-7 | bolls | rango inexacto (T-01, tabla) | para `23-26`: `[23,24,25]`, `[24,25,26]`, `[23,24,26]`, `[23,24,25,26,27]` y `[23,24,25,25,26]` → `invalid_payload`; para `16`: `[16,16]` y `[]` → `invalid_payload` | AC1, AC3 |
| U-BOL-8 | bolls | estado | `400` (con cuerpo `text/html`), `404`, `429`, `500`, `503` → `upstream_status` con su estado; `301` con `Location` → `upstream_status` 301 y **ninguna** petición a la URL de destino (D11) | AC3 |
| U-BOL-9 | bolls | red y plazo | servidor que cierra la conexión sin responder, y conexión rechazada → `network` (R5, §13.1); servidor que duerme 500 ms con un ctx de 50 ms → `timeout` en < 300 ms | AC3 |
| U-BOL-10 | bolls | versiones | `Supports(rv1960) == true`, `Supports(nvi) == false`; `Passage` con `nvi` → `ErrUnsupportedVersion` y 0 peticiones al servidor | AC1 |
| U-SVC-1…5 (act.) | topics | §7.1 | mismas expectativas con `NewService(cat, principal, nil)`; además, `Result.Provider == "bible-api"` | AC1, AC3 |
| U-SVC-6 | topics | principal sano | `Provider == "bible-api"`; el stub de respaldo recibe 0 llamadas | AC1 |
| U-SVC-7 | topics | disparador (tabla por clase) | el principal falla con `network`, `upstream_status`, `invalid_payload` y `timeout` → en los cuatro casos el respaldo recibe **todas** las referencias del tema y `Provider == "bolls.life"` | AC1, AC3 |
| U-SVC-8 | topics | sin mezcla | el principal responde bien 3 de 4 referencias y falla 1 (textos `P…` y `F…` distintos según el stub) → la salida sólo contiene textos `F…`, en orden de catálogo | AC1 |
| U-SVC-9 | topics | fallan ambos (tabla) | principal `invalid_payload` + respaldo `timeout` → 502 `reason:"invalid_payload"` y `fallback = {provider:"bolls.life", reason:"timeout", timeout:<FALLBACK_TIMEOUT>}`; principal `timeout` + respaldo `upstream_status` 503 → 504 `timeout:<BIBLE_API_TIMEOUT>` y `fallback = {…, reason:"upstream_status", upstreamStatus:503}`; principal `network` + respaldo `invalid_payload` → 502 `network` y `fallback.reason:"invalid_payload"` | AC3 |
| U-SVC-10 | topics | versión no servida | `nvi` con el principal fallando → 0 llamadas al respaldo; error del principal + `fallback = {provider:"bolls.life", reason:"unsupported_version"}` | AC1, AC3 |
| U-SVC-11 | topics | respaldo desactivado | `fallback == nil` y principal con `invalid_payload` → el mismo `*apierr.Error` que antes del cambio, sin la clave `fallback` en `details` | AC3 |
| U-SVC-12 | topics | plazos separados | principal que bloquea hasta su ctx (plazo 50 ms) y respaldo que responde en 10 ms (plazo 200 ms) → éxito `bolls.life` en < 200 ms: el ctx del respaldo no hereda el plazo vencido. Si el respaldo también bloquea (plazo 50 ms) → error en < 250 ms (peor caso = suma de plazos) | AC3 |
| U-SVC-13 | topics | cancelación y todo-o-nada del respaldo | ctx padre cancelado durante el principal → 0 llamadas al respaldo. Respaldo que falla en 1 de 4 referencias → error del principal + `fallback.reason` del respaldo, sin versículos | AC3 |
| U-FAKE-4 | fakeprovider | `POST /get-paralel-verses/` | forma `[[…]]`, un interior por traducción y en el orden pedido; texto crudo con `" —  "` y `"<br>"` y con `[RV1960]`; `NVI` → `BollsNotice` (contiene `<a `); traducción `XX`, libro 67 o versículo 177 → `{"translation":…}` sin `text`; cuerpo `{}` o roto → `400 text/html` | AC1, AC3 |
| U-FAKE-5 | fakeprovider | opciones | `Empty` → `/api/read/…` responde `200 []` (también el versículo único); `BollsFailStatus=503` y `BollsDelay` sólo afectan a la ruta de bolls; `FailStatus`, `Delay` y `Empty` no la afectan | AC3 |
| U-FAKE-6 | fakeprovider | `ConfigFromEnv` | `FAKE_PROVIDER_EMPTY` (`true`/`false`; inválido → error), `FAKE_BOLLS_DELAY` (`-1s` → error), `FAKE_BOLLS_FAIL_STATUS` (`99`, `600`, `abc` → error) | AC5 |

#### 10.7.2 Tests de integración (router completo + proveedor falso `httptest` con las dos rutas)

El helper de §7.2 recibe además si el respaldo está activo, su plazo y su URL (por defecto, el mismo proveedor falso). El contador del `Hook` distingue las rutas por prefijo (`/api/read/` frente a `/get-paralel-verses/`).

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-3…5 (act.) | §7.2, proveedor falso sano, respaldo activo apuntando al mismo falso | además: `"provider":"bible-api"` y 0 peticiones a `/get-paralel-verses/` | AC1 |
| I-T-21 | `Empty=true`, respaldo activo; los 5 temas sin `version` | 200, `"provider":"bolls.life"`, `version:"rv1960"`, totales de §4.2 y las mismas tuplas `(book, chapter, verse)` que I-T-3; cada `text` = `"[RV1960] {Libro} {c}:{v} — texto de prueba, respaldo bolls"` (sin `<br>` ni dobles espacios); por tema, tantas peticiones a cada ruta como referencias | AC1 |
| I-T-22 | `Empty=true` + `?version=nvi` | 502 `PROVIDER_ERROR`, `reason:"invalid_payload"`, `details.fallback == {"provider":"bolls.life","reason":"unsupported_version"}`, 0 peticiones a `/get-paralel-verses/` | AC1, AC3 |
| I-T-23 | `FailStatus=500` + `BollsFailStatus=503` | 502, `reason:"upstream_status"`, `upstreamStatus:500`, `details.fallback == {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":503}` | AC3 |
| I-T-24 | `Delay=300ms`, `BIBLE_API_TIMEOUT=50ms`, respaldo sano | 200 `"provider":"bolls.life"` en < 250 ms | AC1, AC3 |
| I-T-25 | `Delay=300ms` + `BollsDelay=300ms`, plazos de 50 ms | 504 `PROVIDER_TIMEOUT`, `details.timeout:"50ms"`, `details.fallback == {"provider":"bolls.life","reason":"timeout","timeout":"50ms"}`, en < 300 ms | AC3 |
| I-T-26 | Respaldo desactivado + `Empty=true` | 502 `invalid_payload` sin `details.fallback`; 0 peticiones a `/get-paralel-verses/` | AC3 |
| I-T-27 | Respaldo ad hoc que responde el aviso sintético para `RV1960` (como si bolls.life retirara también esa traducción) + `Empty=true` | 502 `invalid_payload` con `details.fallback.reason:"invalid_payload"`; el aviso nunca aparece en una respuesta `200` | AC1, AC3 |
| I-T-28 | Respaldo ad hoc que omite el último versículo de cada rango + `Empty=true` | los temas con algún rango → 502 con `fallback.reason:"invalid_payload"` (T-01 también en el respaldo) | AC1, AC3 |
| I-T-17 (act.) | — | las respuestas de error de I-T-21…I-T-28 también validan contra el esquema del sobre | AC3, AC5 |

#### 10.7.3 Pruebas en vivo (opcionales, con red)

Archivos con la etiqueta de compilación `//go:build live` y tests con nombre `TestLive…`. No se compilan con `go test ./...`, así que nunca corren por defecto ni en la verificación del Reviewer, salvo que se pidan expresamente. Comando: `go test -tags live -run Live -count=1 -v ./...`; sin Go local, `docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -tags live -run Live -count=1 -v ./...`. Usan `BIBLE_API_BASE_URL` y `FALLBACK_BASE_URL` si están definidas y, si no, los valores por defecto. Recorren el catálogo con `topics.LoadCatalog()`, en serie, con una pausa de 250 ms entre referencias (LT-1…LT-3) o entre temas (LT-4): como mucho unas 140 peticiones, unas 60 a bolls.life. **Nunca imprimen texto bíblico**: sólo la referencia, la cantidad de versículos y las longitudes.

| ID | Archivo | Verifica | AC |
|---|---|---|---|
| LT-1 | `internal/bolls/live_test.go` | Las 20 referencias en `rv1960` con el cliente real: sin error, rango exacto y, en cada versículo, texto limpio no vacío, sin `<`, `>`, `&…;`, dobles espacios ni espacios en los extremos | AC1 |
| LT-2 | `internal/bolls/live_test.go` | Testigo de la NVI retirada: las 20 referencias pedidas con el código `NVI` (mediante la función interna del cliente, sin pasar por el mapa) → **todas** `invalid_payload` por la etiqueta `a`. Si alguna pasa, falla con el mensaje «bolls.life vuelve a servir NVI: revisar D4 de docs/topics/plan.md §10.3» | AC1, AC5 |
| LT-3 | `internal/bibleapi/live_test.go` | Las 20 referencias en `rv1960` y en `nvi`. Si **todas** fallan con `invalid_payload` por datos vacíos → `t.Skip("Bible API sin datos (situación del 2026-12-09)")`. Si no, todas deben pasar con rango exacto y texto limpio, y con las mismas tuplas en ambas versiones | AC1 |
| LT-4 | `internal/app/live_test.go` | De extremo a extremo con `config.Load()` y los clientes reales: los 5 temas sin `version` → 200, totales de §4.2 y `provider` ∈ {`bible-api`, `bolls.life`} (se registra cuál); con `nvi` → 200 con `provider:"bible-api"`, o 502 con `details.fallback.reason:"unsupported_version"` | AC1, AC3 |

#### 10.7.4 Pruebas manuales

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-7 | Ver §7.3 (actualizada): valores por defecto, sin perfil fake | `rv1960` → 200 `"provider":"bolls.life"` con texto real limpio; `nvi` → 502 con `fallback.reason:"unsupported_version"` | AC1, AC3, AC5 |
| M-T-13 | `FALLBACK_ENABLED=false docker compose up --build` y `curl -i localhost:8080/api/v1/topics/soul/verses` | 502 `PROVIDER_ERROR`, `reason:"invalid_payload"`, sin `details.fallback` (comportamiento estricto del enunciado) | AC3, AC5 |
| M-T-14 | `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build` y `curl -s localhost:8080/api/v1/topics/holy-supper/verses` | 200, `"provider":"bolls.life"`, 11 versículos `[RV1960] … — texto de prueba, respaldo bolls`, sin red | AC1, AC5 |
| M-T-15 | Como M-T-14, pero con `FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503` en lugar de `FAKE_PROVIDER_EMPTY` | 502 `upstream_status` 500 + `details.fallback` `upstream_status` 503 | AC3 |
| M-T-16 | Como M-T-14, pero con `FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s` | 504 `PROVIDER_TIMEOUT` tras ≈ 10 s (5 s + 5 s), `details.timeout:"5s"`, `details.fallback.reason:"timeout"` | AC3 |

### 10.8 Definición de terminado (adicional)

- [ ] `BIBLE_API_BASE_URL` por defecto = `https://bibleapi.atticus64.deno.net` en `config`, compose y README.
- [ ] Respaldo según el contrato §2.3: disparador, tema completo sin mezcla, sólo `rv1960`, plazos separados, error de Bible API + `details.fallback`, y `provider` en toda respuesta `200`.
- [ ] Cliente `bolls` según §10.4.4, con la limpieza exacta de §10.5 y el rango exacto (T-01).
- [ ] `Book.Number` = columna `#` de §4.1 (U-BIB-4).
- [ ] Los U-* e I-* de §10.7 pasan sin red; los tests existentes conservan sus expectativas (respaldo desactivado en su helper).
- [ ] LT-1…LT-4 existen con `//go:build live` y no se ejecutan con `go test ./...`; se ejecutaron una vez a mano y el resultado consta en `docs/topics/worker-notes.md`, sin texto bíblico.
- [ ] El proveedor falso emula bolls.life y `FAKE_PROVIDER_EMPTY`; M-T-14…M-T-16 funcionan sin red.
- [ ] M-T-7 y M-T-13 verificados a mano.
- [ ] README actualizado (§10.4.8); ningún archivo del repositorio contiene texto bíblico real.
- [ ] Cambios tras la revisión `c14d91f`: además, la lista de §11.6.

## 11. Cambios tras la revisión (c14d91f)

Revisión: [`review.md`](review.md) §6, veredicto «Aprobado con observaciones», sin bloqueantes: T-08 (sugerencia), T-09 y T-10 (no bloqueantes). Como en §9, también se corrigen los no bloqueantes. Contrato: §2.3, §6, §8 y §9. Donde §11 difiera de §3–§10, manda §11; §7.1, §7.2, §10.2, §10.3, §10.4, §10.5, §10.7 y §10.8 ya remiten aquí. §11.7 recoge T-11, de la re-verificación `a02f6f2` ([`review.md`](review.md) §7). §12 (2026-12-15) amplía §10 y §11 para servir `nvi` desde YouVersion, y §14 (2026-12-18), desde API Biblia en español.

| ID | Decisión | Dónde |
|---|---|---|
| T-08 | Regla L7: el texto final de un versículo de bolls.life no contiene `<`, `>` ni nada con forma de entidad HTML; si queda alguno → `invalid_payload`. «Limpio» significa lo mismo en el código, en los tests, en LT-1 y en M-T-7. | §10.5, §11.1, tarea 24; contrato §2.3 |
| T-09 | Reglas R1–R4 para los tests que dependen del tiempo: orden, paralelismo y cancelación con sincronización; el reloj, sólo para probar que un plazo corta un lado lento que bloquea hasta que lo cancelan, con márgenes amplios. Se rehacen los nueve tests con márgenes estrechos. | §11.2, tarea 25 |
| T-10 | Premisa corregida: bolls.life limita la tasa (`429`, sin `Retry-After`). Una petición por tema con `POST /get-verses/` (D13); caché en memoria de los éxitos del respaldo, consultada sólo cuando Bible API ya falló (`FALLBACK_CACHE_TTL`, defecto `24h`; D14); ningún reintento ante `429` (D15); pruebas en vivo con ≤ 7 peticiones a bolls.life, 5 s antes de cada una y `-p 1` (D16); nota en el README (D17). | §10.2, §11.3, tareas 26–31; contrato §2.3, §6, §8 |

### 11.1 T-08: ningún resto de marcado en el texto

**Causa** (revisión §6.8): L2 sólo reconoce etiquetas cerradas (`<[^>]*>`), así que en `Texto A<br`, `<br` o `Texto A<` L3 no ve ninguna etiqueta; y L4 decodifica después de L3, así que `&lt;script&gt;` sale como `<script>` sin que nada lo revise.

**Decisión: regla L7** (§10.5). Se aplica al resultado de L1–L6: si contiene `<`, `>` o una secuencia con forma de entidad HTML → `invalid_payload`. No intenta reconocer cada forma de marcado roto, sino que comprueba el resultado.

Motivos:
- **Garantía simple y comprobable:** el `text` de un `200` nunca contiene `<`, `>` ni entidades, venga de donde venga el carácter.
- **Una sola definición de «limpio»:** la que ya usaban LT-1, M-T-7 y la verificación del Worker con Docker. L5 y L6 cubren los espacios y el vacío; L7, lo demás.
- **Sin coste con los datos reales:** en `RV1960`, los únicos `<` y `>` son los de `<br>` (§10.2, P2–P3), que L2 sustituye antes. Rechazar también `A < B`, que la revisión veía razonable, es una pérdida teórica, y un `>` suelto suele ser el resto de una etiqueta partida (`…br>`). Si un versículo real llegara a necesitarlo, LT-1 lo detectaría y se revisaría la regla.
- **La alternativa de la revisión** (marcado = `<` seguido de letra, `/` o `!`) deja abierta la segunda pregunta, qué hacer con lo que produce L4, y necesita más casos.

L3 se mantiene, porque da el nombre de la etiqueta para el log, y L4 también (`&amp;`, `&quot;` y `&nbsp;` se siguen decodificando). Cambia un ejemplo: `&lt;i&gt;` ya no queda como texto literal, porque lo rechaza L7. Pruebas: U-BOL-11, U-BOL-3 (act.) e I-T-29 (§11.5).

**Precisión del 2026-12-13 (T-11, §11.7):** «forma de entidad HTML» significa ahora cualquier `&` seguido de una letra ASCII o de `#`, con o sin `;`. La expresión inicial (`&nombre;`, `&#número;`, `&#xhex;`) dejaba pasar una doble codificación sin `;`.

### 11.2 T-09: tests de tiempo deterministas

**Causa** (revisión §6.8): I-T-24 distingue con el reloj una diferencia de 200 ms (plazo de 50 ms, retardo de 300 ms, límite de 250 ms). Con `-race` y los paquetes en paralelo, la latencia del planificador y de `httptest` se come ese margen: 413,6 ms y 304,6 ms en 2 de 6 ejecuciones. Revisados todos los `time.Since` de los tests, otros ocho tienen márgenes igual de estrechos: I-T-14, I-T-25, U-API-8, U-BOL-9, U-SVC-3, U-SVC-4, U-SVC-5 y U-SVC-12. Los de `fakeprovider` (U-FAKE-3 y U-FAKE-5: retardo de 5 s, límite de 1 s) ya cumplen R2.

**Decisión: reglas para todo test que dependa del tiempo.**

| # | Regla |
|---|---|
| R1 | El orden, el paralelismo y la cancelación se comprueban **con sincronización, no con el reloj**. Orden: eventos registrados (con mutex o canales). Paralelismo: una cita, en la que cada llamada espera a que hayan empezado todas. Cancelación: la causa que observa el stub (`ctx.Err()`: `context.Canceled` frente a `context.DeadlineExceeded`). |
| R2 | El reloj sólo sirve para probar que **un plazo corta a un lado lento**, y entonces: (a) el lado lento bloquea hasta que lo cancelan (stub con `<-ctx.Done()`; proveedor falso con `Delay`/`BollsDelay` de 10 s, que respetan la cancelación), nunca con un retardo corto fijo; (b) el límite superior es ≥ 1 s, ≥ 10 veces la duración esperada y ≤ la mitad del retardo del lado lento. Se permiten los límites inferiores que se deducen de los plazos (p. ej., ≥ la suma de dos plazos secuenciales), porque un temporizador de Go nunca vence antes de tiempo. |
| R3 | Un test que se quedaría colgado si el código fallara tiene un vigilante (`select` con `time.After(5 * time.Second)` → `t.Fatal`), en lugar de esperar al plazo de 10 min de `go test`. |
| R4 | Aceptación, sin ningún fallo: 10 ejecuciones completas de `go test -race -count=1 ./...`, 5 de ellas con otra suite corriendo a la vez (las condiciones de la revisión), y `go test -race -count=20 ./internal/topics ./internal/app ./internal/bolls ./internal/bibleapi`. El resultado consta en `docs/topics/worker-notes.md`. |

**Actualización 2026-12-18 (T-12):** la regla R5, para los tests de errores de red, está en §13.1.

| ID | Antes | Después |
|---|---|---|
| I-T-14 | `Delay=300ms`, plazo 50 ms; < 250 ms | `Delay=10s`, plazo 50 ms → 504 con `timeout:"50ms"`, en < 2 s |
| I-T-24 | `Delay=300ms`, plazos de 50 ms y 1 s; < 250 ms | `Delay=10s`, `BIBLE_API_TIMEOUT=50ms`, `FALLBACK_TIMEOUT=5s`, respaldo sano → 200 `provider:"bolls.life"` con los totales de §4.2, en < 2 s. Con ese retardo, el principal sólo pudo fallar por el plazo; el límite sólo prueba que nadie esperó los 10 s |
| I-T-25 | `Delay` y `BollsDelay` de 300 ms, plazos de 50 ms; < 300 ms | `Delay` y `BollsDelay` de 10 s, plazos de 50 ms → 504 con los mismos `details`, en ≥ 100 ms (plazos separados y secuenciales: con el plazo heredado serían ≈ 50 ms) y < 2 s |
| U-API-8 y U-BOL-9 | servidor que duerme 500 ms, ctx de 50 ms; < 300 ms | servidor que bloquea hasta que se cancela la petición (tope de 10 s), ctx de 50 ms → `timeout`, en < 2 s |
| U-SVC-3 | 4 llamadas de 100 ms; < 300 ms | cita: cada llamada espera, con su ctx, a que hayan empezado las 4. Plazo del intento: 5 s, con vigilante. En serie, la primera llamada nunca vería a las demás y el intento acabaría en 504: el fallo es determinista. Sin límite de tiempo |
| U-SVC-4 | las otras llamadas esperan 2 s o la cancelación; < 1 s | las otras llamadas bloquean hasta `ctx.Done()` y registran `ctx.Err()`: todas deben ver `context.Canceled` (las canceló el primer fallo), no `DeadlineExceeded` (plazo del intento: 5 s). Sin límite de tiempo; con vigilante |
| U-SVC-5 | bloquea hasta `ctx.Done()`, plazo 50 ms; < 500 ms | igual, con un límite de < 2 s |
| U-SVC-12 | éxito en < 200 ms; al respaldo le quedan ≥ 100 ms; si bloquean los dos, entre 100 y 250 ms | Parte 1: principal que bloquea (plazo 50 ms) y respaldo con plazo de 5 s que responde enseguida. Cada stub registra el *deadline* de su ctx, y el del respaldo, también el momento de la llamada. Se exige *deadline* del respaldo ≥ *deadline* del principal + 5 s (plazo nuevo, no heredado) y *deadline* del respaldo − momento de la llamada ≤ 5 s; las dos comparaciones son deterministas. Parte 2: bloquean los dos (50 ms cada uno) → 504 con los dos `timeout`, en ≥ 100 ms y < 2 s |

### 11.3 T-10: el límite de tasa de bolls.life

#### 11.3.1 Premisa corregida

§10.2, hallazgo 1, ya está corregido. En resumen: bolls.life responde `429`, sin `Retry-After` ni cabeceras que indiquen el límite. Lo observado es mucho más estricto que su configuración pública de nginx, y la de producción puede ser otra, así que no se puede calcular una tasa segura. Con el diseño del 2026-12-09, cada tema costaba 2–4 peticiones paralelas, y con el todo-o-nada bastaba un `429` para perder el tema entero. Las pruebas en vivo seguidas de M-T-3 o M-T-7 bastaban para provocarlo.

#### 11.3.2 Verificación de `POST /get-verses/` (2026-12-10)

Fuentes, de menos a más carga para bolls.life:
1. `docs/API.md` de `github.com/Bolls-Bible/bain`, sección «Fetch any verses», disponible desde el 28 de junio de 2022.
2. El código del servidor en el mismo repositorio:
   - `django/bolls/urls.py`: ruta `get-verses/` → `views.get_verses`. La ruta que se usaba hasta ahora, `get-paralel-verses/`, está marcada como errata obsoleta («typo, DEPRECATED») y la sustituye `get-parallel-verses/`.
   - `django/bolls/views.py`: la implementación.
3. **Una sola** petición real con las 20 referencias del catálogo en `RV1960` y dos elementos de prueba: un versículo existente junto a uno inexistente, y un libro inexistente. La respuesta se analizó fuera del repositorio, sin imprimir el texto.

| Aspecto | Comportamiento |
|---|---|
| Petición | `POST {base}/get-verses/`, con barra final y `Content-Type: application/json`. Cuerpo: un array con un elemento por referencia, `{"translation":"RV1960","book":46,"chapter":11,"verses":[23,24,25,26]}`. `book`, `chapter` y `verses` deben ser enteros: el servidor compara con `==`, así que `"46"` no encontraría nada. |
| Respuesta `200` | `application/json`: un array exterior con **un array interior por elemento pedido, en el mismo orden**. Cada interior trae los versículos encontrados en el orden de `verses`, con `pk`, `translation`, `book`, `chapter`, `verse` y `text`. Medido: 22 elementos → 22 arrays, cada uno con los números pedidos y la traducción, el libro y el capítulo de su elemento; 8 276 bytes en 0,71 s; sin cabeceras de límite de tasa. |
| Ausencias | Un versículo inexistente **se omite**, sin el marcador `{"translation":…}` de `get-paralel-verses`: `[7, 99]` de Génesis 2 → un solo objeto. Un libro inexistente → interior `[]`. |
| Errores | Según el código, sin probarlos: un cuerpo vacío, que no es un array JSON o con un elemento al que le falta un campo → `400 text/html`. Sin barra final, Django redirige, como con `get-paralel-verses` (D11: no se sigue). |
| Marcado | El de §10.2, P1–P3: `<br>` sólo en Salmos 42:1–2, dobles espacios, ninguna entidad. |

T-01 se sigue pudiendo comprobar. El interior `i` corresponde a la referencia `i`, y cada objeto repite `translation`, `book`, `chapter` y `verse`. Como una ausencia se omite, la cuenta la detecta: hacen falta exactamente `to − from + 1` números distintos dentro del rango.

#### 11.3.3 Decisiones

| # | Tema | Decisión |
|---|---|---|
| D13 | Una petición por tema | El respaldo pide **todas las referencias del tema en una sola petición** `POST /get-verses/`, en orden de catálogo, y deja la ruta obsoleta `get-paralel-verses`. La validación es la de §10.4.4, ahora por elemento: un array interior por referencia, con su traducción, libro y capítulo; el rango exacto (T-01); y L1–L7. Cualquier fallo invalida el lote entero (todo-o-nada, como hasta ahora). Efectos: 1 petición por tema en lugar de 2–4, sin ráfagas paralelas; ≈ 0,7 s por tema; un `429` ya no se multiplica por el todo-o-nada. Bible API no cambia: no tiene ruta de lotes y sigue con una petición por referencia, en paralelo. |
| D14 | Caché | **En memoria**, sólo para los **éxitos de bolls.life**, por `(tema, versión)`, durante `FALLBACK_CACHE_TTL` (defecto `24h`; `0` la desactiva). Se consulta sólo cuando el intento con Bible API ya falló y el respaldo aplica (activado, cliente conectado, versión servida). Así, Bible API se sigue consultando primero en **cada** petición, y si vuelve a responder bien, su texto gana. Un acierto responde lo mismo que un intento nuevo: `200`, `"provider":"bolls.life"` y los mismos versículos. No guarda errores ni respuestas de Bible API, no escribe nada en disco, es de cada proceso y se pierde al reiniciar. Tiene como mucho 5 entradas (temas × versiones que sirve el respaldo), así que no necesita límite de tamaño ni limpieza: una entrada vencida se sustituye con el siguiente éxito. Log `provider fallback used` con `cache` = `hit`, `miss` u `off`. Efecto: mientras Bible API siga sin datos, el catálogo completo cuesta 5 peticiones a bolls.life por proceso y por TTL. Matiza D12: el texto sólo vive en memoria y nunca llega a disco ni a logs. Se elige `24h` porque el texto bíblico no cambia, y un día basta para recoger una corrección de bolls.life sin depender de un reinicio. |
| D15 | Ningún reintento, tampoco ante `429` | Un reintento cabría en el plazo (≈ 0,7 s por petición frente a los 5 s de `FALLBACK_TIMEOUT`), pero no serviría. bolls.life no envía `Retry-After`, y lo observado indica que el bloqueo dura minutos, no segundos: un reintento inmediato recibiría otro `429` y añadiría carga justo cuando el servidor pide menos. `details` no cambia: es el error de Bible API con `fallback = {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}` (contrato §5), y el mensaje ya dice «inténtelo más tarde». No se inventa un `retryAfter` que bolls.life no da. El error no se guarda en la caché. |
| D16 | Pruebas en vivo | Pocas peticiones, en serie y espaciadas. LT-1: **1 petición** (un lote con las 20 referencias en `rv1960`). LT-2: **1 petición** (el mismo lote en `NVI`). LT-4: como mucho **5** (una por tema; `nvi` no llama a bolls.life). LT-3 sólo usa Bible API y no cambia. Total: ≤ 7 peticiones a bolls.life por ejecución, frente a ≈ 60 antes, y ≈ 50 a Bible API. Hay una pausa de **5 s antes de cada petición a bolls.life**, el ritmo que en la revisión dio 5/5 `200`; ≈ 35 s en total. Ningún `t.Parallel()`. El comando lleva **`-p 1`**, para que los paquetes vayan de uno en uno: `go test -tags live -run Live -count=1 -p 1 -v ./...`, también en las variantes con Docker. Un `429` de bolls.life (en LT-4, un `502` con `fallback.upstreamStatus: 429`) es una condición externa, no una regresión: `t.Skip` con «bolls.life limita la tasa (429): espere unos 5 minutos y repita», y las pruebas siguientes del paquete se saltan sin hacer peticiones. |
| D17 | README y guía manual | Nota del límite en el aviso del proveedor, con el síntoma (`502` con `details.fallback.upstreamStatus: 429`), qué hacer (esperar unos 5 minutos; no lanzar M-T-7 justo después de las pruebas en vivo) y qué lo evita (una petición por tema y la caché: un tema ya servido no vuelve a llamar a bolls.life durante `FALLBACK_CACHE_TTL` mientras el proceso siga vivo). «`rv1960` responde `200`» pasa a decir «salvo cuando bolls.life limita la tasa». La tabla de variables y las pruebas en vivo cambian según D14 y D16. M-T-7 se actualiza; M-T-17 y M-T-18 son nuevas (§11.5.4). |

Descartadas:

| Alternativa | Por qué no |
|---|---|
| Pedir en serie las referencias de un tema (sugerencia de la revisión) | Evita la ráfaga, pero sigue costando 2–4 peticiones por tema y suma latencias (2–4 × ≈ 0,55 s). `/get-verses/` cuesta una y conserva la validación. |
| Todo el catálogo en una sola petición | Una petición en lugar de cinco, pero acopla los temas (un versículo inválido de otro tema haría fallar éste) y rompe el alcance por tema de D3. Con la caché, el catálogo ya cuesta 5 peticiones por TTL. |
| Reintentar tras un `429` | Ver D15. |
| Pausa tras un `429`: no llamar a bolls.life durante un tiempo (*circuit breaker*) | Más estado y más casos para poco. Según la configuración pública (`limit_req`), una petición rechazada no consume cupo, así que insistir no alarga el bloqueo. Y con D13 y D14 el ritmo ya es, como mucho, una petición por tema y por TTL. |
| Agrupar peticiones simultáneas del mismo tema (`singleflight`) | Complica la cancelación (si se va el cliente que lanzó la petición compartida, los demás heredarían su error) para ahorrar unas pocas peticiones duplicadas mientras la caché se llena. |
| Precargar la caché al arrancar | Cinco peticiones en cada arranque, también en cada `docker compose up` de las pruebas, aunque nadie pida temas; y un arranque que depende de la red. |
| Caché en disco, o descargar la traducción completa (bolls.life la ofrece en JSON) | Guardaría texto con derechos de autor en un volumen o en el repositorio (D12). |
| Cachear también las respuestas de Bible API | El enunciado pide consultar Bible API, y no se le ha observado límite. Con la caché sólo en el respaldo, Bible API sigue respondiendo primero en cada petición. |
| Caché por referencia | Con D13, el tema es la unidad de petición, de validación y de todo-o-nada; por referencia sólo se añadirían claves. |

#### 11.3.4 Diseño

```go
// internal/provider (añadido; provider pasa a importar bible, que no importa ningún paquete interno)
type Ref struct { Book bible.Book; Chapter, From, To int } // una referencia del catálogo

// internal/bolls (cambia)
func (c *Client) Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error) // un POST /get-verses/; resultado i ↔ refs[i]
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) // = Passages con una referencia

// internal/topics (añadido y cambios)
type BatchProvider interface { // proveedor que sirve todas las referencias de un tema en una petición
    Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error)
}
type Source struct {
    Name     string
    Provider VerseProvider            // si además implementa BatchProvider, el intento hace una sola llamada
    Timeout  time.Duration
    Supports func(bible.Version) bool
    CacheTTL time.Duration            // sólo cuenta en la fuente de respaldo; 0 = sin caché
}
```

- **Intento** (§10.4.3, pasos 2 y 5). Si `src.Provider` implementa `BatchProvider`, `attempt` hace **una** llamada `Passages(actx, v, refs)` con las referencias del tema en orden de catálogo, dentro del mismo `context.WithTimeout(ctx, src.Timeout)`. Si el resultado no tiene una entrada por referencia → `invalid_payload`. Los errores se clasifican como hasta ahora (`classify`). Si no implementa `BatchProvider` (Bible API y los stubs actuales), sigue el camino de siempre: una goroutine por referencia.
- **Caché** (paso nuevo entre el 4 y el 5 de §10.4.3). Una vez comprobado que el respaldo aplica (existe, el ctx sigue vivo y la versión está servida), si `CacheTTL > 0` y hay una entrada `(topicID, v)` con `now < vence` → `Result{Provider: fallback.Name, Verses: copia}`, con el log `provider fallback used` y `cache=hit`. Si no, se hace el intento del paso 5; si sale bien y `CacheTTL > 0`, se guarda una copia con `vence = now + CacheTTL` (`cache=miss`; con `CacheTTL = 0`, `cache=off`). El paso 6 no cambia: los fallos no se guardan.
- **Tipo de la caché** (`internal/topics/cache.go`):
  - Un mapa protegido con `sync.Mutex`, con clave `{topicID, version}` y valor `{verses []VerseDTO, vence time.Time}`.
  - Guarda y devuelve copias.
  - Sin límite de tamaño ni goroutine de limpieza.
  - Reloj: el campo no exportado `Service.now` (por defecto `time.Now`), que los tests del paquete sustituyen; nunca `time.Sleep` para probar el TTL.
- **Cliente `bolls`.** `Passages`:
  - `len(refs) == 0` → error sin petición (no ocurre: el catálogo garantiza 2–4 referencias por tema). Una versión sin código → `ErrUnsupportedVersion`, también sin petición.
  - Petición: `POST {base}/get-verses/`, con las cabeceras de §10.4.4 y el cuerpo `[{"translation":CODE,"book":ref.Book.Number,"chapter":ref.Chapter,"verses":[from…to]}, …]` en el orden de `refs`.
  - Mismas clases de error que en §10.4.4, sin reintentos. `Ref` para los logs: la referencia del elemento que falla (`"RV1960 46 11:23-26"`); para un fallo de toda la petición (estado, red, plazo o forma exterior), la lista de referencias (`"RV1960 46 11:23-26, 42 22:19-20, …"`).
  - Validación: el cuerpo es un array con **exactamente** `len(refs)` elementos, todos arrays (pueden estar vacíos). El elemento `i` se valida contra `refs[i]` con los pasos 2–6 de §10.4.4: campos, traducción, libro y capítulo, rango exacto, L1–L7 y orden. Un versículo omitido aparece como un número que falta. Cualquier violación → `invalid_payload` para todo el lote.
  - `Passage` llama a `Passages` con una referencia. La función interna con la que LT-2 pide el código `NVI` sin pasar por el mapa también recibe un lote.
- **Configuración.**
  - `config.Config.FallbackCacheTTL`, con `DefaultFallbackCacheTTL = 24 * time.Hour`. Se parsea con `time.ParseDuration`: vacío → defecto; `0` → caché desactivada; negativo o no parseable → error al arrancar. Se valida siempre, aunque el respaldo esté desactivado (contrato §6).
  - `app.NewTopicsService` copia el valor en `fallback.CacheTTL`.
  - El log de arranque añade `fallbackCacheTtl`, y compose, `FALLBACK_CACHE_TTL: ${FALLBACK_CACHE_TTL:-24h}`.
  - El helper de los tests de integración lo pone a `0` salvo que el test pida otra cosa, para que no cambien los contadores de peticiones de los tests existentes.
- **Proveedor falso** (`POST /get-verses/{$}`):
  - Orden: `BollsDelay` (respetando la cancelación) → `BollsFailStatus` → decodificar.
  - El cuerpo debe ser un array JSON no vacío de objetos con `translation` (cadena), `book` y `chapter` (enteros) y `verses` (array de enteros). Si no → `400` con `Content-Type: text/html; charset=utf-8` y `Body json is incorrect`.
  - Respuesta: un interior por elemento, en orden. Para cada número pedido, en orden, el mismo objeto de §10.4.7: marcador `RV1960`, o `BollsNotice` para `NVI`. Cualquier otra traducción, o un libro, capítulo o versículo fuera de rango, **se omite**, como hace el real.
  - El `Hook` ve cada petición.
  - La ruta `/get-paralel-verses/` se retira en la tarea 27. El texto de marcador no cambia.

### 11.4 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`, que citan el ID del hallazgo (`AGENTS.md`). Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

24. `fix(bolls): reject markup left after cleaning (T-08)`: L7 en `cleanText` (§10.5); U-BOL-3 (act.), U-BOL-11 e I-T-29.
25. `fix(test): deterministic timing assertions (T-09)`: R1–R3 en los nueve tests de §11.2; R4, con el resultado en `worker-notes.md`.
26. `fix(fakeprovider): emulate POST /get-verses/ (T-10)`: la ruta nueva del falso (§11.3.4). Convive con `/get-paralel-verses/` hasta la tarea 27, para que cada commit quede en verde. U-FAKE-4 y U-FAKE-5 (act.) para la ruta nueva.
27. `fix(bolls): one POST /get-verses/ per topic (T-10)`: `provider.Ref`, `bolls.Client.Passages` y `topics.BatchProvider` en `attempt` (§11.3.4). Se retira `get-paralel-verses` del cliente, del falso y de sus tests. U-BOL-1, U-BOL-2, U-BOL-5…U-BOL-8 y U-BOL-10 (act.), U-BOL-12 y U-SVC-14; I-T-3…I-T-5, I-T-21, I-T-22 e I-T-26 (act.).
28. `fix(config): FALLBACK_CACHE_TTL (T-10)`: configuración, cableado, compose y log de arranque; U-CFG-1 (act.) y U-CFG-5.
29. `fix(topics): cache fallback results in memory (T-10)`: D14; U-SVC-15…U-SVC-18, I-T-30 e I-T-31.
30. `fix(test): fewer, paced live requests to bolls.life (T-10)`: D16; LT-1, LT-2 y LT-4 (act.). Una ejecución a mano, con el resultado en `worker-notes.md`: peticiones a bolls.life, estados y cantidades, sin texto.
31. `docs(readme): bolls.life rate limit, cache and live tests (T-10)`: D17; verificar M-T-7, M-T-14, M-T-17 y M-T-18.

### 11.5 Plan de pruebas

Convenciones de §7 y §10.7, más R1–R4 (§11.2). Los fixtures siguen siendo texto de marcador.

#### 11.5.1 Tests unitarios

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 (act.) | config | defaults sin env | además, `FallbackCacheTTL = 24h` | AC5 |
| U-CFG-5 | config | `FALLBACK_CACHE_TTL` (tabla) | `0` y `0s` → 0 (sin caché); `90m` → 90 min; vacío → `24h`; `-1s`, `abc` y `1` (sin unidad) → error; con `FALLBACK_ENABLED=false`, un valor inválido sigue dando error | AC5 |
| U-BOL-1 (act.) | bolls | petición | `POST` a la ruta exacta `/get-verses/`, con `Content-Type: application/json`. Para las 4 referencias de `holy-supper`, **una** petición con el cuerpo `[{"translation":"RV1960","book":46,"chapter":11,"verses":[23,24,25,26]},{"translation":"RV1960","book":42,"chapter":22,"verses":[19,20]},{"translation":"RV1960","book":40,"chapter":26,"verses":[26,27,28]},{"translation":"RV1960","book":46,"chapter":10,"verses":[16,17]}]`: el orden de las referencias, con `book`, `chapter` y `verses` enteros | AC1 |
| U-BOL-2 (act.) | bolls | respuesta válida | el resultado `i` corresponde a la referencia `i`; un interior desordenado (`26,24,23,25`) → 23..26 en orden; `pk` y `comment` se ignoran; los errores llevan `Provider == "bolls.life"` | AC1 |
| U-BOL-3 (act.) | bolls | limpieza (tabla) | sin el caso `"Texto &lt;i&gt;A&lt;/i&gt;"`, que pasa a U-BOL-11 como inválido | AC1 |
| U-BOL-5 (act.) | bolls | forma inválida (tabla) | cuerpo vacío, `null`, `{}`, `[]`, JSON roto o HTML; **menos o más arrays interiores que referencias**; un interior que no es un array → `invalid_payload` | AC3 |
| U-BOL-6 (act.) | bolls | elemento inválido (tabla) | los casos de §10.7.1 y, además, dos interiores intercambiados (cada uno con el libro o el capítulo de la otra referencia) → `invalid_payload` | AC3 |
| U-BOL-7 (act.) | bolls | rango inexacto (T-01, tabla) | por referencia, los casos de §10.7.1, con la ausencia **omitida** (como hace `get-verses`) y un interior `[]` (libro inexistente). Una referencia completa y otra incompleta en el mismo lote → error de todo el lote, con el `Ref` de la incompleta | AC1, AC3 |
| U-BOL-8 (act.) | bolls | estado | los casos de §10.7.1 en la ruta nueva; además, `429` → `upstream_status` 429 tras **exactamente una** petición (sin reintento), y un `301` desde `/get-verses/` no se sigue | AC3 |
| U-BOL-9 (act.) | bolls | red y plazo | `network`, según §13.1 (R5); el plazo, según §11.2 (R2) | AC3 |
| U-BOL-10 (act.) | bolls | versiones | `Passages` y `Passage` con `nvi` → `ErrUnsupportedVersion` y 0 peticiones | AC1 |
| U-BOL-11 | bolls | L7 (tabla, T-08) | `invalid_payload`: `"Texto A<br"`, `"<br"`, `"Texto A<"`, `"Texto A >"`, `"Texto A < B"`, `"Texto A > B"`, `"Texto A &lt;script&gt; B"`, `"Texto &lt;i&gt;A&lt;/i&gt;"`, `"Texto A &#60;br&#62; B"`, `"Texto A &lt B"` (L4 decodifica la entidad antigua sin `;`), `"Texto A &amp;lt;br&amp;gt; B"` y `"Texto A &foo; B"`. Válidos: `"Texto A & B"` y `"Texto A &amp; B"` → `"Texto A & B"`. Ningún mensaje de error contiene el texto (`Texto` no aparece en `err.Error()`) | AC1, AC3 |
| U-BOL-12 | bolls | una referencia | `Passage` hace un `POST /get-verses/` con un solo elemento: para `juan` 15:16, `[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]}]` | AC1 |
| U-API-8 (act.) | bibleapi | plazo | según §11.2 (R2) | AC3 |
| U-SVC-3…5 y U-SVC-12 (act.) | topics | §7.1 y §10.7.1 | rediseño de §11.2 | AC1, AC3 |
| U-SVC-14 | topics | lote | con un `BatchProvider`, **una** llamada por intento con todas las referencias en orden de catálogo y ninguna a `Passage`; la salida se aplana en orden; un resultado con otra longitud → `invalid_payload`. Con un proveedor sin lote, una llamada por referencia, como antes | AC1 |
| U-SVC-15 | topics | caché: acierto | principal que siempre falla (`invalid_payload`), respaldo que cuenta las llamadas, TTL de 1 h y reloj falso. Dos peticiones de `soul` → la misma respuesta con `provider:"bolls.life"`, 1 llamada al respaldo y 2 intentos del principal (Bible API va primero siempre). Otro tema → otra llamada (la clave es el tema) | AC1 |
| U-SVC-16 | topics | caché: TTL | con el reloj falso, a `TTL − 1ns` hay acierto; a `TTL` exacto no, y se vuelve a llamar al respaldo. Con `CacheTTL = 0`, cada petición llama al respaldo | AC1 |
| U-SVC-17 | topics | caché: qué no se guarda ni se sirve | respaldo con `upstream_status` 429 → la petición siguiente lo vuelve a llamar. Con una entrada guardada y el principal ya sano → `provider:"bible-api"`, sin consultar la caché. `nvi` y un ctx cancelado nunca leen la caché | AC1, AC3 |
| U-SVC-18 | topics | caché: copias y concurrencia | modificar los `Verses` devueltos no cambia el siguiente acierto; 20 goroutines × 5 temas con `-race` → sin carreras y con los resultados correctos | AC1 |
| U-FAKE-4 (act.) | fakeprovider | `POST /get-verses/` | un interior por elemento y en orden; dentro, los números pedidos en orden; texto crudo de marcador (`" —  "`, `"<br>"`, `[RV1960]`); `NVI` → `BollsNotice`. Traducción `XX`, libro 67, capítulo fuera de rango o versículo 177 → **omitidos** (interior `[]` si no queda ninguno). Cuerpo `{}`, `[]` o roto → `400 text/html` | AC1, AC3 |
| U-FAKE-5 (act.) | fakeprovider | opciones | `BollsFailStatus` (p. ej. `429`) y `BollsDelay` afectan a `/get-verses/` y sólo a ella | AC3 |

#### 11.5.2 Tests de integración

El contador del `Hook` distingue `/api/read/` de `/get-verses/`.

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-3…I-T-5 (act.) | como en §10.7.2 | 0 peticiones a `/get-verses/` | AC1 |
| I-T-14, I-T-24 e I-T-25 (act.) | §11.2 | §11.2 | AC1, AC3 |
| I-T-21 (act.) | como en §10.7.2 | las mismas respuestas; a `/get-verses/`, **exactamente una petición por tema**, con un elemento por referencia; a `/api/read/`, entre 1 y el número de referencias (R-D3 de `worker-notes.md`) | AC1 |
| I-T-22 e I-T-26 (act.) | como en §10.7.2 | 0 peticiones a `/get-verses/` | AC1, AC3 |
| I-T-29 | (T-08) `Empty=true` y un respaldo ad hoc, como el de I-T-27, que pone en el primer versículo de cada interior un texto terminado en un `<br` sin cerrar; en otra subprueba, uno con `&lt;script&gt;` | los 5 temas → 502 `invalid_payload` con `fallback.reason:"invalid_payload"`; nunca 200; ningún cuerpo de respuesta contiene `<` | AC1, AC3 |
| I-T-30 | (T-10) `Empty=true` y `FALLBACK_CACHE_TTL=1h`: los 5 temas, dos veces | 10 × 200, con el mismo cuerpo en las dos pasadas; 5 peticiones a `/get-verses/` en total; en la segunda pasada siguen llegando peticiones a `/api/read/` (Bible API va primero). Con `FALLBACK_CACHE_TTL=0`, 10 peticiones a `/get-verses/` | AC1 |
| I-T-31 | (T-10) `Empty=true`, `BollsFailStatus=429` y la caché activa | 502 con `details.fallback == {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}`; exactamente 1 petición a `/get-verses/` por petición (sin reintento); repetirla genera otra (el error no se guarda) | AC3 |
| I-T-17 (act.) | — | las respuestas de error de I-T-29 e I-T-31 también validan contra el esquema del sobre | AC3, AC5 |

#### 11.5.3 Pruebas en vivo

| ID | Archivo | Verifica | AC |
|---|---|---|---|
| LT-1 (act.) | `internal/bolls/live_test.go` | **1 petición**: un lote con las 20 referencias en `rv1960` (`Passages`). Las mismas comprobaciones de §10.7.3: rango exacto y texto limpio (L5–L7) | AC1 |
| LT-2 (act.) | `internal/bolls/live_test.go` | **1 petición**: el mismo lote con el código `NVI` (función interna) → `invalid_payload` por la etiqueta `a`. Si pasa, el mismo mensaje de §10.7.3 | AC1, AC5 |
| LT-3 | `internal/bibleapi/live_test.go` | sin cambios (sólo Bible API, con su pausa de 250 ms) | AC1 |
| LT-4 (act.) | `internal/app/live_test.go` | como en §10.7.3; como mucho 5 peticiones a bolls.life | AC1, AC3 |

Para todas (D16): 5 s de pausa antes de cada petición a bolls.life; sin `t.Parallel()`; ante un `429`, `t.Skip` con el aviso de D16, y el resto del paquete se salta sin hacer peticiones; el comando lleva `-p 1`. Presupuesto: ≤ 7 peticiones a bolls.life y ≈ 50 a Bible API, ≈ 1 min en total.

#### 11.5.4 Pruebas manuales

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-7 (act.) | como en §7.3; después, repetir `curl -s localhost:8080/api/v1/topics/soul/verses` y mirar `docker compose logs api` | lo de §7.3. Si la respuesta es `502` con `details.fallback.upstreamStatus: 429`, bolls.life está limitando la tasa: esperar unos 5 minutos y repetir (no lanzar M-T-7 justo después de las pruebas en vivo). En la repetición, la línea `provider fallback used` lleva `cache` = `hit` | AC1, AC3, AC5 |
| M-T-17 | Caché sin red: como M-T-14, pedir `soul` dos veces y mirar `docker compose logs api`. Después, lo mismo con `FALLBACK_CACHE_TTL=0` | la primera línea `provider fallback used` lleva `cache` = `miss` y la segunda, `hit`; con `FALLBACK_CACHE_TTL=0`, las dos llevan `off` | AC1, AC5 |
| M-T-18 | `429` sin red: como M-T-14, con `FAKE_BOLLS_FAIL_STATUS=429` | `502`, `reason:"invalid_payload"` y `details.fallback = {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}` | AC3 |

### 11.6 Definición de terminado (adicional)

Las listas de §8 y §10.8 siguen valiendo. Además:

- [ ] L7 implementada; U-BOL-11 e I-T-29 pasan; los ejemplos de §10.5 coinciden con U-BOL-3 y U-BOL-11.
- [ ] Ningún test con tiempo incumple R1–R3 (revisados todos los `time.Since` de los `_test.go`); R4 se cumple y consta en `worker-notes.md`.
- [ ] El respaldo hace una sola petición `POST /get-verses/` por tema; `get-paralel-verses` ya no aparece en el código ni en el proveedor falso.
- [ ] Caché según D14, con `FALLBACK_CACHE_TTL` en `config`, compose, log de arranque y README.
- [ ] Ningún reintento, ni ante `429` ni ante otro estado (U-BOL-8, I-T-31).
- [ ] Pruebas en vivo según D16, con una ejecución anotada en `worker-notes.md`, sin texto.
- [ ] README según D17; M-T-7, M-T-17 y M-T-18 verificados.
- [ ] Ningún archivo, test ni log contiene texto bíblico real.
- [ ] NVI desde YouVersion (2026-12-15): además, la lista de §12.7.
- [ ] NVI desde API Biblia en español (2026-12-18): además, la lista de §14.7.

### 11.7 T-11 (2026-12-13)

Re-verificación: [`review.md`](review.md) §7, commit `a02f6f2`. T-08, T-09 y T-10 quedan corregidos, y aparece T-11 (sugerencia).

**Causa.** L7 sólo reconocía referencias terminadas en `;` (`&nombre;`, `&#número;`, `&#xhex;`), y `entityPattern` (`internal/bolls/clean.go`) implementa exactamente eso. L4 decodifica una sola vez, así que una doble codificación sin `;` sobrevive: `&amp;lt` → `&lt`, `&amp;#60` → `&#60`, `&amp;#x3c` → `&#x3c` y `&amp;gt` → `&gt`. Un decodificador HTML expande esas referencias aunque no lleven `;` (las heredadas y las numéricas), así que en ese caso no se cumplía la garantía del contrato («ni entidades HTML»). Con los datos reales no ocurre.

**Decisión.** L7 rechaza el texto si contiene `<`, `>` o **un `&` seguido de una letra ASCII o de `#`** (`&[A-Za-z#]`); esta expresión sustituye a la anterior. Toda referencia de carácter HTML, con nombre o numérica, empieza así. Por eso la regla cubre las referencias con `;` y sin él, conocidas o no, tras cualquier número de codificaciones, sin depender de la tabla de ningún decodificador. Se acepta un `&` seguido de un espacio, un signo, una cifra o el final del texto (`Texto A & B`, `Texto A &, B`).

**Falsos positivos.** Un `&` pegado a una letra (`A&B`) o un `&foo` sin `;` invalidan el versículo, aunque un decodificador los dejara igual. Con los datos reales no pasa:
- 2026-12-13: **una** petición `POST /get-verses/` con las 20 referencias del catálogo en `RV1960` → `200`, 33 versículos, **ningún `&`**. Sólo se contaron caracteres: el texto no se imprimió ni entró en el repositorio.
- Los 20 capítulos completos descargados el 2026-12-09 (§10.2; 615 versículos), revisados sin peticiones nuevas: ningún `&`.
- El texto bíblico en español escribe «y». Si un versículo real llegara a traer `&` seguido de una letra, LT-1 lo señalaría, porque usa la misma definición, y se revisaría la regla.

**Descartadas.**
- `html.UnescapeString(s) != s` (sugerencia de la revisión): es exacta respecto del decodificador de Go, pero depende de su tabla y de sus reglas para las referencias sin `;` (deja `&foo`, pero expande `&ltx` a `<x`), y cuesta más enunciarla en el contrato y comprobarla desde fuera. `&[A-Za-z#]` abarca todo lo que cualquier decodificador podría expandir.
- Acotar el contrato a las secuencias `&…;`: debilitaría la garantía para ahorrar un cambio de una línea.

Contrato §2.3: la garantía de T-08 enuncia ahora la definición («ni referencias de carácter HTML, con o sin `;`: ningún `&` seguido de una letra o de `#`»).

**Tarea** (Worker; commit `fix:` que cita T-11):

32. `fix(bolls): reject character references without ';' (T-11)`:
    - `entityPattern` pasa a `&[A-Za-z#]` en `internal/bolls/clean.go`, con su comentario.
    - La misma expresión en los dos `cleanProblem` de las pruebas en vivo (`internal/bolls/live_test.go` e `internal/bibleapi/live_test.go`), para que «limpio» siga significando lo mismo en todas partes. No hace falta ejecutarlas, porque la comprobación con datos reales ya está hecha; basta `go vet -tags live ./...`.
    - README, viñeta «Texto»: «cualquier `<`, `>` o referencia de carácter HTML (un `&` seguido de una letra o de `#`, con o sin `;`)».
    - Los tests de la tabla siguiente.

| ID | Cambio |
|---|---|
| U-BOL-11 (act.) | Casos inválidos nuevos: `"Texto A &amp;lt B"`, `"Texto A &amp;#60 B"`, `"Texto A &amp;#x3c B"` y `"Texto A &amp;gt B"` (los cuatro de la revisión), `"Texto A &foo B"` (desconocida, sin `;`) y `"Texto A&B"` (falso positivo aceptado). Caso válido nuevo: `"Texto A &, B"` → `"Texto A &, B"`. Los demás casos no cambian, y ningún error cita el texto |
| I-T-29 (act.) | Subprueba nueva, «doble codificación sin `;`»: el texto del respaldo lleva `&amp;lt` → los 5 temas dan `502` `invalid_payload` con `fallback.reason:"invalid_payload"`; nunca `200` |
| Ejemplos de §10.5 | Tres filas nuevas (`&amp;lt`, `A&B` y `&,`), cubiertas por U-BOL-11 |

Definición de terminado:
- [ ] L7 con `&[A-Za-z#]` en `cleanText`, en los dos `cleanProblem` y en el README.
- [ ] U-BOL-11 e I-T-29 con los casos nuevos; `go test -race ./...` y `go vet -tags live ./...` en verde.
- [ ] Ningún archivo, test ni log contiene texto bíblico real.

## 12. NVI desde YouVersion Platform (2026-12-15)

Origen: [`docs/challenge.md`](../challenge.md), sección «Actualización del entorno (2026-12-15)» (commit `461c114`). Contrato: [`docs/contract.md`](../contract.md):
- §1, §2 y §8;
- §2.3, con la subsección «Proveedor de respaldo de `nvi`: YouVersion Platform»;
- §5: `details.fallback` y precedencia;
- §6 y §9.

Donde §12 difiera de §3–§11, manda §12. §3, §4, §5.4, §5.7, §7.3, §10, §10.1, §10.3, §10.4, §10.5, §10.7, §11 y §11.6 ya remiten aquí. §13 (2026-12-18) recoge los cambios tras la revisión de esta sección. §14 (2026-12-18) añade detrás de YouVersion otro respaldo de `nvi`, API Biblia en español, que no necesita clave: donde difiera de esta sección, manda §14. §16 (2026-12-22) retira YouVersion del proyecto: esta sección queda como historial.

Criterios cubiertos:
- **AC1:** texto NVI real para los cinco temas, con clave y licencia.
- **AC3:** errores de YouVersion en `details.fallback`.
- **AC5:** contrato, README, Docker y configuración coherentes; la clave nunca sale del servidor.

### 12.1 Contexto

- **Bible API sigue sin datos** (re-verificado por el orquestador el 2026-12-15), y bolls.life retiró la NVI (§10.2, hallazgo 6). Hasta ahora, `nvi` sólo podía responder `502`.
- **Proveedores con NVI.** API.Bible la lista con «Unique License», que exige un acuerdo directo con Biblica: no es viable. **YouVersion Platform** la tiene en su catálogo, publicada por Biblica, con una App Key gratuita. Pero la clave sólo lee una edición después de que el desarrollador acepte en el Platform Portal la licencia de su editorial; hasta entonces, la API responde `403`.
- **Decisión del usuario (fija, no se revisa):**
  1. YouVersion sirve `nvi` cuando Bible API falla. Bible API sigue siendo la fuente principal de las dos versiones, y bolls.life, el respaldo de `rv1960`. Nunca se entrega otra traducción con la etiqueta `nvi`.
  2. La clave sólo sale del entorno (`YOUVERSION_APP_KEY`) y nunca aparece en el repositorio, los logs, los errores ni las respuestas. Sin clave, `nvi` mantiene el `502` documentado.
  3. La respuesta muestra la atribución de la versión, y la caché sigue las reglas de YouVersion.
  4. Ningún texto bíblico real en el repositorio: el proveedor falso y los fixtures usan texto de marcador.
- **Estado al escribir este plan:** la clave del usuario ya lista las tres ediciones de la NVI, pero aún no puede leerlas, porque falta aceptar la licencia de Biblica. Hasta entonces, con su clave, `nvi` responde `502` con `details.fallback.upstreamStatus: 403`. Es lo esperado, y las pruebas en vivo lo tratan como `skip`. **Actualización 2026-12-18:** con esa clave, `nvi` ya responde `200`, desde API Biblia en español (§14).
- **La desviación consciente se amplía:** un segundo proveedor distinto de Bible API, con los mismos límites que bolls.life (§10.1):
  - Bible API se consulta siempre primero.
  - Cada `200` declara en `provider` quién sirvió el texto.
  - `FALLBACK_ENABLED=false` restaura el comportamiento estricto del enunciado.

### 12.2 Hallazgos sobre YouVersion Platform (2026-12-15)

Fuentes:
- Los hechos que verificó el orquestador con la documentación oficial y con peticiones reales hechas con la clave del usuario.
- La documentación pública de `developers.youversion.com`, leída por el Planner sin clave y sin ninguna petición a la API: la referencia de Bibles (`/api/bibles`), *Error Codes*, *Caching responses*, *Display Bible HTML*, *Copyright & Attribution* (SDK de JavaScript), *USFM Reference* y *API Usage*.

| Aspecto | Comportamiento |
|---|---|
| Base y autenticación | `https://api.youversion.com`, con las rutas bajo `/v1`. Cabecera `X-YVP-App-Key: <clave>` en cada petición. Sin clave, o con una clave no válida, `401`. |
| Metadatos de una edición | `GET /v1/bibles/{bible_id}` → un objeto con `id` (entero), `abbreviation`, `title`, `language_tag`, `publisher_name`, `publisher_url`, `copyright` (atribución corta del editor), `promotional_content` (texto más largo o un enlace del editor), `info`… La documentación no dice si `copyright` y `promotional_content` son texto o HTML; sus ejemplos son texto. Si la licencia no está aceptada, `403 {"message":"Forbidden"}`, también aquí. |
| Pasaje | `GET /v1/bibles/{bible_id}/passages/{passage_id}`. `passage_id` va en USFM: un versículo (`JHN.3.16`), un rango dentro de un capítulo (`JHN.3.16-18`) o un capítulo (`JHN.3`). Un rango entre capítulos → `404`. `format=text` (por defecto) o `html`; `include_headings` e `include_notes` sólo cuentan con `html`, así que el texto no trae encabezados ni notas. Respuesta: `{"id":"MAT.1.1","content":"…","reference":"Matthew 1:1"}`; `id` es la forma canónica del pasaje devuelto. Un rango llega como **una sola cadena**: el formato texto no marca dónde empieza cada versículo. En HTML, según la guía, localizar cada versículo requiere la transformación que aplican los SDK, y el HTML de REST llega sin ella. |
| Catálogo | `GET /v1/bibles?language_ranges[]=es` lista las ediciones que la clave puede usar; con `all_available=true`, todo el catálogo. Sin `language_ranges[]` → `422`, sin decir qué parámetro falta. Pagina con `page_size` (1–99) y `page_token`/`next_page_token`. Las NVI de Biblica: `128` («Nueva Versión Internacional 2025», `NVI-S`, `es`), `2664` («Nueva Versión Internacional (Spanish New International Version) 2015», `NVI-S`, `es`) y `1637` («Spanish NVI», `NVIC`, `es-ES`). El servicio no usa este endpoint. |
| Estados | `204`: éxito sin datos, sin cuerpo. `301`/`308`: la guía pide seguir `Location`. `401`: un envoltorio JSON `fault`. `403`: `{"message":"Forbidden"}`. `404`: `{"message":"Not Found"}`. `412`: app archivada. `422`: `{"message":"Request validation failed"}`, sin nombrar el parámetro. `429`: `text/plain` («Rate limit exceeded.») con `Retry-After` en **segundos**. Los límites son por clave, sin cifras publicadas, y la guía pide respetar `Retry-After` en lugar de reintentar enseguida. `5xx`: reintentar con esperas crecientes. |
| Atribución | Hay que mostrar siempre la atribución de la versión, según su licencia. La lógica que da la guía (ejemplo REST y SDK) es: `copyright` recortado o, si está vacío, `promotional_content` recortado; si ninguno trae texto, la llamada falla y no se muestra la versión. Es **texto** y se muestra junto al contenido. El SDK pide los metadatos en cada llamada, para que la atribución esté al día. |
| Caché | Reutilizar una respuesta sólo mientras su `Cache-Control` lo permita, y después pedirla de nuevo, sin fijar una vida propia. Sin `Cache-Control` o sin `max-age`, no se reutiliza; `Age` se descuenta. `public`: puede guardarla cualquier caché, también la compartida de un servidor. `private`: nunca en una caché que lean otros usuarios. `no-cache` y `no-store`: pedir cada vez. Hay que respetar `Vary`. Cada URL, con su consulta, es una entrada distinta. Nunca se guarda un `5xx`. El texto bíblico se licencia para mostrarlo, no para descargarlo: nada de descargas en bloque ni de copias permanentes. |
| Libros | Códigos USFM estándar, de 3 caracteres, en el orden de la columna `#` de §4.1: `GEN`, `EXO`, `LEV`, `NUM`, `DEU`, `JOS`, `JDG`, `RUT`, `1SA`, `2SA`, `1KI`, `2KI`, `1CH`, `2CH`, `EZR`, `NEH`, `EST`, `JOB`, `PSA`, `PRO`, `ECC`, `SNG`, `ISA`, `JER`, `LAM`, `EZK`, `DAN`, `HOS`, `JOL`, `AMO`, `OBA`, `JON`, `MIC`, `NAM`, `HAB`, `ZEP`, `HAG`, `ZEC`, `MAL`, `MAT`, `MRK`, `LUK`, `JHN`, `ACT`, `ROM`, `1CO`, `2CO`, `GAL`, `EPH`, `PHP`, `COL`, `1TH`, `2TH`, `1TI`, `2TI`, `TIT`, `PHM`, `HEB`, `JAS`, `1PE`, `2PE`, `1JN`, `2JN`, `3JN`, `JUD` y `REV`. |
| Repositorio | `.gitignore` ya ignora `.env`, pero `.dockerignore` no. Como la etapa de compilación hace `COPY . .`, un `.env` local entra en la caché de construcción local, aunque no en la imagen final. La copia de trabajo ya tiene un `.env` con la clave del usuario, así que cualquier `docker compose up` en ella la usa sin pedirla. |

### 12.3 Decisiones

| # | Tema | Decisión |
|---|---|---|
| D18 | Edición | `YOUVERSION_BIBLE_ID`, por defecto **`128`**. Motivos: es la edición que YouVersion presenta como la NVI actual; es español general (`es`), como el resto de la API, mientras que `1637` usa formas del castellano peninsular; y `2664` (2015) queda como alternativa configurable. Sólo se admiten `128`, `2664` y `1637`, las tres ediciones NVI de Biblica del catálogo al 2026-12-15. Con cualquier otro valor el proceso no arranca, porque con el id de otra traducción el servicio la serviría como `nvi`. En tiempo de ejecución, los metadatos deben repetir el id configurado. Una edición NVI nueva exige ampliar la lista, con cambio de plan y de código, como D4. |
| D19 | Respaldo por versión | Bible API sigue siendo el principal de las dos versiones, y cada versión tiene a lo sumo un respaldo: bolls.life para `rv1960` y YouVersion para `nvi`. El servicio recibe una lista ordenada de respaldos (bolls.life primero) y usa el primero cuyo `Supports` acepte la versión. Si ninguno la acepta, devuelve el error de Bible API con `details.fallback = {provider: <primer respaldo de la lista>, reason: "unsupported_version"}`, sin llamar a nadie; con la lista vacía, sin `details.fallback`. Alcance (tema completo, sin mezcla), disparador y «Fallo de ambos» no cambian (D2, D3, D6). `FALLBACK_ENABLED` es el **interruptor general**: con `false` no hay ningún respaldo y el servicio vuelve al comportamiento estricto del enunciado. **Actualización 2026-12-18:** `nvi` tiene dos respaldos, YouVersion y API Biblia en español, y el servicio prueba en orden todos los que sirven la versión (D33). |
| D20 | Activación y estado sin clave | YouVersion está activo sólo con `FALLBACK_ENABLED=true`, `YOUVERSION_ENABLED=true` (por defecto) y `YOUVERSION_APP_KEY` no vacía. Si no, no se construye su cliente y `nvi` responde **exactamente** el `502` de hoy: `details.fallback = {"provider":"bolls.life","reason":"unsupported_version"}`, o nada con `FALLBACK_ENABLED=false`. No se añade una razón nueva (`not_configured`): el usuario decidió mantener el error documentado, y el README explica cómo obtener la clave. Sin clave el proceso arranca igual, y el log de arranque dice `youversion=off` y por qué. `YOUVERSION_ENABLED=false` lo desactiva sin tocar el `.env`: sirve, por ejemplo, para probar «sin clave» en una copia que ya tiene uno. **Actualización 2026-12-18:** si YouVersion está inactivo, la NVI llega de API Biblia en español (D32). Ese `502` sólo queda si ésta también está inactiva. |
| D21 | Peticiones | Una petición **por versículo**: `GET /v1/bibles/{id}/passages/{USFM}.{cap}.{vers}?format=text`. Es la única forma de obtener cada versículo por separado sin analizar HTML, porque un rango en formato texto llega sin límites entre versículos. El cliente implementa `Passage` y pide los versículos de una referencia **en serie**, parando en el primer fallo. El servicio lanza las referencias en paralelo, como con Bible API (§5.4): como mucho 4 peticiones a la vez, porque el catálogo tiene 2–4 referencias por tema (U-CAT-2). Antes de los versículos va **una** petición de metadatos (D22), que hace de puerta: con la licencia sin aceptar (`403`, el caso de hoy), el intento cuesta una sola petición. El rango exacto (T-01) se cumple por construcción: se piden exactamente `from..to`, y cada respuesta debe repetir en `id` el pasaje pedido. Coste en la tabla siguiente. |
| D22 | Atribución y forma de la respuesta | Los metadatos (`GET /v1/bibles/{id}`) se piden en **cada intento**, como hace el SDK, salvo que la caché esté vigente (D25). Atribución = `copyright` recortado; si está vacío, ausente o es `null`, `promotional_content` recortado; si tampoco trae texto → `invalid_payload`, sin pedir ningún versículo («no mostrar la versión»). La atribución elegida pasa L5–L7 (D26). Si tiene marcado → `invalid_payload`, sin bajar a `promotional_content`: la regla de YouVersion sólo baja al segundo campo cuando el primero está vacío. Se devuelve en **`attribution`**, una cadena de nivel superior colocada después de `provider` y presente si y sólo si `"provider":"youversion"`. El versículo conserva la forma de favorito (contrato §2.3 y §3), y las respuestas de Bible API y bolls.life no cambian ni un byte. Valor de `provider`: **`"youversion"`** (`provider.NameYouVersion`). **Actualización 2026-12-18:** `attribution` pasa a estar en toda respuesta `nvi` (D36). |
| D23 | Errores | Las mismas clases que los otros clientes (§5.3, §10.4.4), sin reintentos. Todo estado fuera de 200–299 → `upstream_status` con ese estado: `401` (clave no válida), `403` (licencia sin aceptar), `404`, `412`, `422`, `5xx`… y también los `3xx`. **No se siguen redirecciones**, aunque la guía lo recomiende para `301`/`308`: Go reenvía las cabeceras propias, `X-YVP-App-Key` incluida, al destino de una redirección, aunque esté en otro host. Las rutas que usamos no redirigen. Son `invalid_payload`: un `2xx` sin cuerpo (`204` incluido), JSON roto u otra forma, un `id` distinto del pedido, un `content` que no es cadena o queda vacío o con marcado, y unos metadatos sin atribución utilizable. Red → `network`; plazo vencido → `timeout` (`YOUVERSION_TIMEOUT`). El cuerpo de una respuesta de error se drena y se descarta: nunca llega a un error, a un log ni a una respuesta. |
| D24 | `429` y `Retry-After` | La guía pide respetar `Retry-After`, y el límite es por clave: todas las peticiones del servicio cuentan juntas. Por eso, un `429` con `Retry-After` válido (entero de segundos ≥ 1, limitado a 86 400) abre una **pausa** en el cliente. Mientras dure, no sale ninguna petición hacia YouVersion: cada intento que necesite la red falla al momento con `upstream_status` 429 y el tiempo restante. `details.fallback.retryAfter` = los segundos restantes, redondeados hacia arriba (entero ≥ 1). Un `429` sin `Retry-After`, o con otro formato (fecha, decimales, negativo), no abre pausa ni lleva `retryAfter`. Lo que esté en la caché se sigue sirviendo durante la pausa, porque no hace ninguna petición. La pausa vive en memoria y se pierde al reiniciar. No se añade cabecera `Retry-After` a nuestra respuesta, que es el `502`/`504` de Bible API. |
| D25 | Caché | **Por respuesta**, dentro del cliente, con las reglas de YouVersion (C1–C7, §12.4.5). La caché por tema de D14 no se aplica a YouVersion (`CacheTTL = 0`), porque su vida fija de 24 h superaría la que marque YouVersion. No hay una vida propia configurable: la guía pide no fijarla, y sin `max-age` no se guarda nada. |
| D26 | Limpieza | Del pasaje sólo se usa `content` (L1). Se aplican **L5, L6 y L7** de §10.5, y no L2–L4: en formato texto no hay ninguna etiqueta ni entidad legítima, así que cualquier `<`, `>` o referencia de carácter se queda en el texto y L7 la rechaza, `&amp;` incluido, porque no se decodifica. L5–L7 pasan a una función compartida, `provider.PlainText`, que bolls.life también usa tras L2–L4, sin cambiar su comportamiento. Así «limpio» significa lo mismo con los dos respaldos. La atribución pasa por la misma función. |
| D27 | La clave | Sólo se lee de `YOUVERSION_APP_KEY`; el servicio nunca lee archivos `.env`. Vive en un tipo `secret.Secret` que imprime `[REDACTED]` con cualquier verbo de `fmt`, con `slog` y con `encoding/json`. El valor sólo se obtiene con `Value()` y está detrás de un puntero, así que ni `%+v` de un struct que lo guarde en un campo no exportado lo muestra. Se envía sólo en `X-YVP-App-Key`, nunca en la URL, y sólo a `YOUVERSION_BASE_URL`. Esa URL es `https`, salvo hacia la máquina local o un servicio de Compose (contrato §6; regla exacta y sus límites en §13.3), y nunca se siguen redirecciones (D23). Los clientes de Bible API y bolls.life no la reciben. Ningún error ni log contiene cabeceras de petición ni cuerpos de respuesta, y un error de validación de la variable no muestra su valor. El log de arranque sólo dice si YouVersion está activo. |
| D28 | Configuración y Docker | Variables, con su valor por defecto: `YOUVERSION_APP_KEY` (vacía), `YOUVERSION_ENABLED` (`true`), `YOUVERSION_BASE_URL` (`https://api.youversion.com`), `YOUVERSION_BIBLE_ID` (`128`) y `YOUVERSION_TIMEOUT` (`5s`). La URL va sin ruta, porque el cliente añade `/v1`, igual que los otros clientes añaden sus rutas; así, una sola URL del proveedor falso sirve a los tres. La validación está en el contrato §6. Se pasan por `docker-compose.yml` como las demás (`${VAR:-defecto}`), y Compose las rellena desde el `.env`. `.dockerignore` gana `.env` y `.env.*` (en cualquier carpeta: §13.2). El repositorio gana `.env.example`, con `YOUVERSION_APP_KEY=` vacía y un comentario. |
| D29 | Proveedor falso | Emula también YouVersion en el mismo puerto: los metadatos y el pasaje de un versículo, con texto de marcador. Exige la cabecera de la clave, pero acepta cualquier valor. Opciones: `FAKE_YV_DELAY`, `FAKE_YV_FAIL_STATUS` (con cuerpos de la misma forma que los de YouVersion para `401`, `403`, `404`, `422` y `429`, y `Retry-After: 30` en el `429`) y `FAKE_YV_CACHE_CONTROL`. `cmd/fakeprovider` escribe una línea de log por petición, con método, ruta y estado (nunca cabeceras ni cuerpos), para poder contar peticiones en las pruebas manuales. |
| D30 | Pruebas en vivo | Opcionales (`-tags live`), con un presupuesto de **≤ 40 peticiones a YouVersion** por ejecución. LT-5 hace 2 peticiones (metadatos y un versículo) y anota las cabeceras de caché y la latencia. LT-4 (act.) recorre los 5 temas en `nvi` de extremo a extremo: ≤ 38 peticiones a YouVersion, con 1 s entre temas. Se saltan (`t.Skip`) sin clave, ante un `403` (licencia sin aceptar, el caso de hoy) y ante un `429`, indicando `retryAfter`. Un `401` es un fallo, con un mensaje que no muestra la clave. Nunca imprimen texto bíblico, la atribución ni la clave. **Actualización 2026-12-18:** LT-4 ya no necesita clave ni se salta por un `403` de YouVersion (D40). |
| D31 | README | Sección nueva «NVI con YouVersion (opcional)»: cómo obtener la clave gratuita, aceptar la licencia de Biblica, dónde poner la clave y qué pasa sin ella, qué significa cada `upstreamStatus`, la obligación de mostrar `attribution` y los cuidados con la clave. También cambian las tablas de variables, las demos sin red y las pruebas en vivo (§12.4.8). **Actualización 2026-12-18:** la NVI ya no necesita clave; la sección cambia según D41. |

Coste por tema (D21), en peticiones a YouVersion:

| Tema | Versículos por referencia | Peticiones sin caché (metadatos + una por versículo) | Viajes en serie (metadatos + la referencia más larga) |
|---|---|---|---|
| `soul` | 1, 1, 2, 1 | 6 | 3 |
| `election` | 2, 2, 1, 1 | 7 | 3 |
| `baptism` | 1, 1, 2, 1 | 6 | 3 |
| `holy-supper` | 4, 2, 3, 2 | 12 | 5 |
| `clothing` | 2, 2, 1, 1 | 7 | 3 |
| Catálogo | 33 versículos en 20 referencias | 38 | — |

- Antes de YouVersion, cada petición `nvi` hace además sus 4 peticiones a Bible API, una por referencia.
- Con la licencia sin aceptar, el intento con YouVersion cuesta 1 petición por tema, porque los metadatos ya dan `403`.
- Con la caché vigente, repetir un tema no cuesta ninguna.
- Con `YOUVERSION_TIMEOUT=5s`, `holy-supper` deja ≈ 1 s para cada viaje. LT-5 y LT-4 miden la latencia real; si no basta, se sube el plazo por defecto, con un cambio de plan.

Descartadas:

| Alternativa | Por qué no |
|---|---|
| Un rango por referencia, en formato texto | Llega como una sola cadena, sin límites entre versículos: no se puede repartir por versículo ni comprobar el rango exacto. |
| Un rango en formato HTML, cortado por las marcas de versículo | Según la documentación, el HTML de REST no está transformado como el de los SDK, y localizar cada versículo requiere esa transformación. Habría que analizar HTML (encabezados, notas, tablas) y abrir excepciones a L3 para un formato que no controlamos. |
| El capítulo completo, recortado | Trae mucho más texto del necesario y tiene el mismo problema de límites. Además, se acerca a la descarga en bloque que la guía pide evitar. |
| Todos los versículos de un tema en paralelo | Ráfagas de hasta 12 peticiones contra un límite por clave sin cifras publicadas, para ahorrar 1–2 viajes. |
| Pedir los metadatos en paralelo con los versículos | Con la licencia sin aceptar (el caso de hoy), cada intento gastaría hasta 4 peticiones más para recibir `403`. Los metadatos son la puerta: primero la licencia y la atribución, después el texto. |
| Pedir los metadatos una sola vez, al arrancar | El arranque dependería de la red y de la clave, y la atribución podría quedar vieja. El SDK los pide en cada llamada, y con la caché de C1–C7 cuestan lo que YouVersion permita. |
| Caché por tema con vida fija (como D14), una vida máxima propia o un interruptor de caché | La guía fija la vida de cada respuesta por su `Cache-Control` y pide no fijar una propia; sin `max-age` ya no se guarda nada. |
| Reintentar tras un `429` o un `5xx` | Lo mismo que en D15: el plazo es corto y `Retry-After` pide esperar. El cliente de la API puede repetir la petición. |
| Seguir redirecciones, como recomienda la guía para `301`/`308` | Go reenviaría `X-YVP-App-Key` al destino, aunque fuera otro host. Las rutas que usamos no redirigen. |
| Razones nuevas en `details.fallback` (`unauthorized`, `forbidden`, `rate_limited`, `not_configured`) | `upstreamStatus` ya distingue los casos, y sin clave hay que mantener el error documentado. Más valores obligarían a los clientes a tratar más casos. |
| `attribution` dentro de cada versículo | Rompería la forma del favorito de versículo (contrato §3, `additionalProperties: false`). |
| `attribution` siempre presente, con `null` para los otros proveedores | Cambiaría sin necesidad las respuestas de Bible API y bolls.life. |
| Aceptar cualquier `YOUVERSION_BIBLE_ID` | Un id de otra traducción serviría su texto como `nvi`. |
| Comprobar en tiempo de ejecución que la edición es una NVI (abreviatura o título) | Depende de textos que YouVersion puede cambiar. Bastan la lista cerrada al arrancar y el `id` repetido en los metadatos. |
| Un archivo para la clave (`YOUVERSION_APP_KEY_FILE`, secretos de Compose), o cargar el `.env` desde el código | La decisión del usuario fija el entorno como única fuente. |

**Punto abierto para el usuario (no bloquea).**
- **Qué pasa hoy.** Un favorito de versículo guarda el `text` que envía el cliente (contrato §2.5), porque el enunciado exige que conserve «su referencia, texto y versión». Eso incluye un versículo `nvi` servido por YouVersion, y se guarda sin su atribución.
- **Qué dice YouVersion.** Su guía de caché dice que el texto bíblico se licencia para mostrarlo, no para descargarlo, y que no se guarde de forma permanente. Lo que se puede conservar lo fijan la licencia y los términos de YouVersion, que no se pudieron leer: su página no se deja leer sin JavaScript.
- **Qué hace este plan.** No cambia los favoritos. El favorito es una nota del usuario, de un versículo cada vez y por iniciativa suya, y el servidor nunca guarda texto de YouVersion por su cuenta.
- **Qué falta.** Si la licencia no lo permitiera, el usuario tendría que decidir qué hacer con los favoritos `nvi`.

### 12.4 Diseño

**Actualización 2026-12-18:** el servicio prueba todos los respaldos de la versión y pone el crédito de la NVI (§14.4.3), la caché y la pausa pasan a `internal/upstream` (§14.4.4) y la lista de respaldos termina con `spanishbible` (§14.4.6). Donde difiera de §12.4, manda §14.4.

#### 12.4.1 Paquetes nuevos y cambiados

```
internal/bible/books.go           // Book.USFM (66 códigos) y BookByUSFM
internal/secret/secret.go         // NUEVO: Secret, la clave, oculta al imprimirla
internal/provider/provider.go     // NameYouVersion; Error.RetryAfter
internal/provider/text.go         // NUEVO: PlainText (L5–L7), compartida por bolls y youversion
internal/bolls/clean.go           // L2–L4 y después provider.PlainText (sin cambio de comportamiento)
internal/youversion/client.go     // NUEVO: metadatos, atribución, pasajes, errores y pausa por Retry-After
internal/youversion/cache.go      // NUEVO: caché por respuesta según Cache-Control (C1–C7)
internal/topics/service.go        // respaldos por versión; Attributor; Result.Attribution; retryAfter
internal/topics/handler.go        // campo "attribution" (omitempty)
internal/config/config.go         // YOUVERSION_*; YouVersionActive y YouVersionOffReason
internal/app/providers.go         // añade el respaldo YouVersion si está activo
internal/fakeprovider/handler.go  // + GET /v1/bibles/{id} y GET /v1/bibles/{id}/passages/{passage}; opciones YV*
cmd/fakeprovider/main.go          // FAKE_YV_*; una línea de log por petición
cmd/api/main.go                   // log de arranque con el estado de YouVersion (nunca la clave)
docker-compose.yml, .dockerignore, .env.example
```

Dependencias:
- `youversion` → `provider`, `bible` y `secret`.
- `config` → `secret`.
- `topics` sigue sin importar clientes concretos.
- `favorites` no importa ninguno de estos paquetes, así que su plan no cambia.

#### 12.4.2 Tipos

```go
// internal/bible (cambia Book)
type Book struct { Number int; USFM, Slug, Name string; Chapters int } // USFM: GEN … REV (§12.2)
func BookByUSFM(code string) (Book, bool)                             // exacto, en mayúsculas; lo usa el proveedor falso

// internal/secret (nuevo)
type Secret struct{ v *string } // el valor, detrás de un puntero
func New(v string) Secret       // New("") equivale al valor cero
func (s Secret) Value() string  // la única forma de leerlo
func (s Secret) IsZero() bool
// Format (cualquier verbo de fmt), String, GoString, LogValue, MarshalJSON y MarshalText → "[REDACTED]"

// internal/provider (añadidos)
const NameYouVersion = "youversion"
type Error struct { /* … */ RetryAfter time.Duration } // > 0 sólo en un 429 de YouVersion con Retry-After válido
func PlainText(s string) (string, error)              // L5–L7; errores fijos ErrEmptyText y ErrLeftoverMarkup

// internal/youversion (nuevo)
type Options struct {
    BaseURL string        // origen, sin /v1
    BibleID int           // 128 | 2664 | 1637
    Key     secret.Secret
}
func NewClient(o Options) *Client // http.Client propio: sin Timeout (lo pone el ctx) y CheckRedirect → http.ErrUseLastResponse
func (c *Client) Supports(v bible.Version) bool // sólo nvi
func (c *Client) Attribution(ctx context.Context, v bible.Version) (string, error)
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
var ErrUnsupportedVersion = errors.New("youversion: version not served") // rv1960: ninguna petición

// internal/topics (cambios)
type Attributor interface { // proveedor cuyo texto exige atribución (YouVersion)
    Attribution(ctx context.Context, v bible.Version) (string, error)
}
func NewService(catalog *Catalog, primary Source, fallbacks ...Source) *Service // sin respaldos = comportamiento estricto
type Result struct { Topic Topic; Provider, Attribution string; Verses []VerseDTO }

// internal/config (añadidos)
// Config gana YouVersionEnabled bool, YouVersionAppKey secret.Secret, YouVersionBaseURL string,
// YouVersionBibleID int y YouVersionTimeout time.Duration.
func (c Config) YouVersionActive() bool      // FallbackEnabled && YouVersionEnabled && !YouVersionAppKey.IsZero()
func (c Config) YouVersionOffReason() string // "fallback disabled" | "disabled" | "no key" | "" (activo)
```

`YouVersionAppKey` es un campo exportado de tipo `secret.Secret`. Por eso `fmt` usa su `Format` también cuando se imprime el `Config` entero.

#### 12.4.3 Algoritmo de `Service.Verses` (cambios sobre §10.4.3 y §11.3.4)

1. Sin cambios: E6, E5 (en el handler) y el intento con Bible API.
2. **Respaldo de la versión.**
   - `fb` es el primer elemento de `s.fallbacks` cuyo `Supports` sea `nil` o acepte `v`.
   - Si no hay ninguno, la respuesta es el error de Bible API con `details.fallback = {provider: s.fallbacks[0].Name, reason: "unsupported_version"}`, o sin `details.fallback` si la lista está vacía.
   - La otra condición del paso 4 de §10.4.3, el cliente desconectado, no cambia.
3. La caché por tema (D14) sólo se consulta si `fb.CacheTTL > 0`. Con YouVersion es `0`.
4. **Intento** (`attempt`).
   - Si `src.Provider` implementa `Attributor`, primero se llama `Attribution(actx, v)`, dentro del mismo plazo. Si falla, el error se clasifica igual (`classify`) y el intento termina sin pedir versículos.
   - Después, las referencias como hasta ahora: en lote (`BatchProvider`) o una goroutine por referencia. YouVersion usa este segundo camino.
   - `Result.Attribution` es la atribución obtenida, o queda vacía si el proveedor no implementa `Attributor`.
5. **`retryAfter`.** `failure` gana `retryAfter time.Duration`, que se copia de `provider.Error.RetryAfter` sólo si la clase es `upstream_status`. `fallbackDetails` añade `"retryAfter": ⌈segundos⌉` cuando es > 0. El error del intento con Bible API no cambia, porque `bibleapi` nunca rellena `RetryAfter`.
6. **Logs.** Los mismos (`provider fallback used` y `provider fallback failed`), con `fallback` = `fb.Name`. Para YouVersion, `cache` vale siempre `off`, porque ese campo describe la caché por tema de D14. La caché por respuesta del cliente no se registra en cada petición; su efecto se ve en los contadores del proveedor falso (I-T-38, M-T-21).

El handler añade ``Attribution string `json:"attribution,omitempty"` `` entre `Provider` y `Verses`, así que con Bible API y bolls.life la clave no aparece. Desde el 2026-12-18 aparece en toda respuesta `nvi`, también con Bible API (§14.4.3).

#### 12.4.4 Cliente `youversion`

- **Peticiones.**
  - Metadatos: `GET {base}/v1/bibles/{id}`.
  - Versículo: `GET {base}/v1/bibles/{id}/passages/{USFM}.{cap}.{vers}?format=text`, p. ej. `/v1/bibles/128/passages/1CO.11.23?format=text`. Se pide `format=text` aunque sea el valor por defecto.
  - Cabeceras: `X-YVP-App-Key: <clave>`, `Accept: application/json` y `User-Agent: innovasis-bible-api`. Ninguna más, y nunca se copian cabeceras de la petición entrante; por eso se cumple C5.
  - Se construyen con `http.NewRequestWithContext`.
- **Orden ante cada petición:**
  1. la caché (C6): si hay acierto, no se envía nada;
  2. la pausa (D24): si está vigente, `upstream_status` 429 con `RetryAfter` igual a lo que queda, sin petición;
  3. el envío.
- **Respuesta.**
  - Si `Do` falla con el plazo vencido → `timeout`; si falla por otra causa → `network`.
  - Estado fuera de 200–299 → `upstream_status`. El cuerpo se drena (hasta 64 KiB) y se cierra, sin pasar nunca a un error. Un `429` lee además `Retry-After` (D24).
  - Un `2xx` se lee con `io.LimitReader(…, 1<<20)`; un fallo de lectura por plazo → `timeout`. Un cuerpo vacío tras recortar espacios, `204` incluido → `invalid_payload`.
  - El objeto JSON se decodifica con campos puntero, para distinguir «ausente» de «vacío». Los campos desconocidos se ignoran.
- **Metadatos → atribución.**
  - El `id` (entero) debe ser igual a `BibleID`.
  - Según D22: `copyright` recortado, si no queda vacío; si no, `promotional_content` recortado; si tampoco, `invalid_payload`.
  - Un campo que no sea cadena ni `null` → `invalid_payload`.
  - La elegida pasa por `provider.PlainText`.
- **Versículos** (`Passage`, de `from` a `to`, en serie, parando en el primer fallo).
  - El `id` (cadena) debe ser exactamente el pasaje pedido.
  - `content` (cadena) pasa por `provider.PlainText`.
  - `reference` y los demás campos se ignoran (L1).
  - Resultado: `[]provider.Verse{{Number: n, Text: limpio}}` para `n = from..to`.
- **Versiones.** `Supports` sólo acepta `nvi`. `Attribution` y `Passage` con otra versión → `ErrUnsupportedVersion`, sin petición.
- **Errores.** Son `*provider.Error` con `Provider = "youversion"`.
  - `Ref`, para los logs: `"128"` (metadatos), `"128 JHN.15.16"` (versículo) o `"128 pausa Retry-After"`.
  - Mensajes fijos: nunca la clave, cabeceras, cuerpos ni el texto del versículo o de la atribución.
- **Pausa** (D24). `pausedUntil time.Time`, protegido con `sync.Mutex`. Un `429` válido la lleva a `max(pausedUntil, now + RetryAfter)`. Un `Retry-After` es válido si sólo tiene dígitos y vale ≥ 1; se limita a 86 400.
- **Reloj.** El campo no exportado `now func() time.Time` (por defecto `time.Now`), que sustituyen los tests del paquete. Nunca `time.Sleep` para probar la caché ni la pausa.

#### 12.4.5 Caché por respuesta (D25)

| # | Regla |
|---|---|
| C1 | Clave: la URL completa de la petición, con su consulta. Hay una entrada por URL. |
| C2 | Sólo se guarda una respuesta `200` que pasó la validación, y se guarda el valor ya limpio (el texto del versículo o la atribución), no el cuerpo. Nunca se guarda un error: ni `3xx`, ni `4xx` (`429` incluido), ni `5xx`, ni un `2xx` inválido. |
| C3 | No se guarda sin `Cache-Control`, sin `max-age` o con `no-store`, `no-cache` o `private`. Los nombres de las directivas no distinguen mayúsculas. `max-age` debe ser un entero de segundos (`max-age=60`); cualquier otra forma (`max-age="60"`, `max-age=abc`, un negativo) cuenta como ausente. `public` no hace falta. |
| C4 | Vida = `max-age` menos `Age`, si `Age` es un entero ≥ 0. Si también hay un `s-maxage` válido y menor, manda `s-maxage`; sin `max-age`, `s-maxage` no basta. Con vida ≤ 0 no se guarda. La entrada vence en `now + vida`. |
| C5 | Con `Vary: *` no se guarda. Cualquier otro `Vary` se cumple solo, porque todas las peticiones del proceso a una URL llevan las mismas cabeceras (§12.4.4). |
| C6 | Se consulta antes de cada petición, y antes que la pausa. Con `now < vence` se usa el valor y no se envía nada; una entrada vencida se borra y se vuelve a pedir la URL. |
| C7 | En memoria, por proceso, con `sync.Mutex`. Como mucho 34 entradas (33 versículos del catálogo y los metadatos de la edición configurada), así que no hace falta límite de tamaño ni limpieza en segundo plano. Nada va a disco ni a logs, y todo se pierde al reiniciar. |

#### 12.4.6 Configuración, `main`, compose, `.dockerignore` y `.env.example`

- **`config`.**
  - Constantes `DefaultYouVersionEnabled = true`, `DefaultYouVersionBaseURL = "https://api.youversion.com"`, `DefaultYouVersionBibleID = 128` y `DefaultYouVersionTimeout = 5 * time.Second`, y la lista `YouVersionBibleIDs = []int{128, 2664, 1637}`.
  - Validación según el contrato §6. Las cinco variables se validan siempre, aunque YouVersion esté inactivo.
  - El error de la clave dice `invalid YOUVERSION_APP_KEY: must be visible ASCII characters without spaces or quotes (value not shown)`.
- **`YOUVERSION_BASE_URL`**, además de la validación común (esquema `http`/`https` y host):
  - sin ruta (tras recortar la `/` final), sin consulta, sin fragmento y sin credenciales;
  - `http` sólo si el host es `localhost`, una IP de loopback (`127.0.0.0/8` o `::1`) o un nombre sin puntos (regla exacta en §13.3, T-14).
- **`app.NewTopicsService`.** La lista de respaldos es `[bolls (si FallbackEnabled), youversion (si YouVersionActive)]`. YouVersion entra como `Source{Name: provider.NameYouVersion, Provider: yv, Timeout: cfg.YouVersionTimeout, Supports: yv.Supports}`, con `CacheTTL` 0.
- **`cmd/api/main.go`.** El log de arranque añade `youversion` (`on`/`off`), `youversionOff` (el motivo, si está inactivo), `youversionBaseUrl`, `youversionBibleId` y `youversionTimeout`. Nunca la clave ni nada derivado de ella, ni su longitud ni su prefijo.
- **`docker-compose.yml`.**
  - Servicio `api`: `YOUVERSION_APP_KEY: ${YOUVERSION_APP_KEY:-}`, `YOUVERSION_ENABLED: ${YOUVERSION_ENABLED:-true}`, `YOUVERSION_BASE_URL: ${YOUVERSION_BASE_URL:-https://api.youversion.com}`, `YOUVERSION_BIBLE_ID: ${YOUVERSION_BIBLE_ID:-128}` y `YOUVERSION_TIMEOUT: ${YOUVERSION_TIMEOUT:-5s}`.
  - Servicio `fakeprovider`: `FAKE_YV_DELAY: ${FAKE_YV_DELAY:-0s}`, `FAKE_YV_FAIL_STATUS: ${FAKE_YV_FAIL_STATUS:-}` y `FAKE_YV_CACHE_CONTROL: ${FAKE_YV_CACHE_CONTROL:-}`.
  - El comentario del falso pasa a decir que emula a Bible API, bolls.life y YouVersion.
- **`.dockerignore`:** añade `.env` y `.env.*` (desde T-13, en cualquier carpeta: §13.2).
- **`.env.example`** (nuevo; se versiona gracias a `!.env.example` en `.gitignore`): sólo `YOUVERSION_APP_KEY=`, vacía, con un comentario en español que dice de dónde sacar la clave, que se escribe sin comillas ni espacios y que `.env` no se sube ni entra en la imagen.

#### 12.4.7 Proveedor falso

`Options` gana `YVDelay time.Duration`, `YVFailStatus int` y `YVCacheControl string`. `ConfigFromEnv` lee `FAKE_YV_DELAY` (≥ 0), `FAKE_YV_FAIL_STATUS` (100–599) y `FAKE_YV_CACHE_CONTROL` (cualquier texto, recortado).

- **Rutas:** `GET /v1/bibles/{id}` y `GET /v1/bibles/{id}/passages/{passage}`. Las dos siguen este orden:
  1. Clave: si `X-YVP-App-Key` falta o está vacía → `401` con `{"fault":{"faultstring":"Failed to resolve API Key variable"}}`.
  2. `YVDelay`, respetando la cancelación.
  3. `YVFailStatus`, con estos cuerpos (la forma de los de YouVersion, §12.2; el cliente sólo mira el estado):
     - `401` → `{"fault":{"faultstring":"Invalid ApiKey"}}`;
     - `403` → `{"message":"Forbidden"}`;
     - `404` → `{"message":"Not Found"}`;
     - `422` → `{"message":"Request validation failed"}`;
     - `429` → `text/plain; charset=utf-8` con `Rate limit exceeded.` y `Retry-After: 30`;
     - cualquier otro estado → `{"message":"fake failure"}`.
  4. La ruta.
- **Metadatos.** Con `id` ∈ {`128`, `2664`, `1637`} → `200` con `{"id":<id>,"abbreviation":"NVI-S","title":"[marcador] NVI <id>","language_tag":"es","copyright":"[NVI] Atribución de marcador del proveedor falso","promotional_content":"https://example.invalid/","publisher_name":"Editorial de marcador"}`. Con otro id → `404 {"message":"Not Found"}`.
- **Pasaje.** Sólo un versículo, `{USFM}.{cap}.{vers}`.
  - Si `bible.BookByUSFM` encuentra el libro, el capítulo está dentro del libro y el versículo entre 1 y 176 → `200` con `{"id":"<passage>","content":T,"reference":"<Libro> <cap>:<vers>"}`.
  - Contenido crudo de marcador: `T = "[NVI] " + book.Name + " " + cap + ":" + vers + " —  texto de prueba,\nYouVersion"`. Los dos espacios y el salto de línea están ahí para que se note L5. Limpio queda, por ejemplo, `"[NVI] Juan 15:16 — texto de prueba, YouVersion"`.
  - Un rango, un capítulo, un libro, capítulo o versículo fuera de rango, o un id de edición desconocido → `404 {"message":"Not Found"}`. El cliente sólo pide versículos sueltos, así que el falso no emula los rangos.
  - `format` ausente o `text` → como arriba; cualquier otro valor → `422`.
- **Opciones.**
  - Con `YVCacheControl` no vacío, cada `200` de `/v1/…` lleva esa cabecera `Cache-Control`.
  - `YVDelay`, `YVFailStatus` y `YVCacheControl` sólo afectan a `/v1/…`, y las opciones de Bible API y bolls.life no afectan a `/v1/…`.
- **Log.** `cmd/fakeprovider` envuelve el handler para escribir una línea por petición: `fake request`, con método, ruta y estado. Nunca cabeceras ni cuerpos.
- Sigue prohibido el texto bíblico real. Los payloads inválidos se prueban con servidores `httptest` ad hoc.

#### 12.4.8 README (lo actualiza el Worker)

**Actualización 2026-12-18:** §14.4.8 cambia parte de esta lista, porque la NVI ya no necesita clave. Lo que no menciona, como los cuidados con la clave, sigue igual.

- **Aviso del proveedor.** Una viñeta nueva:
  - `nvi` se sirve desde YouVersion cuando Bible API falla, sólo con clave propia y licencia aceptada;
  - la respuesta lleva `"provider":"youversion"` y `attribution`, que el cliente debe mostrar;
  - sin clave, `nvi` responde el `502` de siempre.

  También se corrige la viñeta «El respaldo sólo cubre `rv1960`».
- **Sección nueva «NVI con YouVersion (opcional)».**
  1. Crear una cuenta en el Platform Portal (`https://platform.youversion.com`) y registrar una app: eso da la App Key, que es gratuita.
  2. Aceptar en el Portal la licencia de Biblica de la edición (`128` por defecto). Hasta entonces, `nvi` responde `502` con `details.fallback.upstreamStatus: 403`.
  3. `cp .env.example .env` (en PowerShell, `Copy-Item .env.example .env`) y escribir la clave tras `YOUVERSION_APP_KEY=`, sin comillas ni espacios.
  4. `docker compose up --build`: Compose lee el `.env`. Con `go run`, hay que cargarlo antes en la sesión: en bash, `set -a; . ./.env; set +a`; en PowerShell, con una línea que recorra el archivo y haga `Set-Item Env:…`.
  5. Comprobar con `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"`: deben aparecer `"provider":"youversion"` y `attribution`.
  6. Sin clave, o con `YOUVERSION_ENABLED=false`, la respuesta es el `502` documentado.
  7. Tabla de síntomas según `details.fallback`:
     - `401` → la clave no es válida;
     - `403` → la licencia no está aceptada;
     - `429` → esperar `retryAfter` segundos; mientras tanto, el servicio no llama a YouVersion;
     - `404` o `422` → fallo de integración (avisar);
     - `5xx`, `timeout` o `network` → repetir más tarde.
  8. Cuidados con la clave:
     - no se sube a Git (`.gitignore`) ni entra en la imagen (`.dockerignore`);
     - `docker compose config` y `docker inspect` la muestran, así que su salida no se pega en ningún sitio;
     - si se construyeron imágenes antes de este cambio, `docker builder prune` borra la caché de construcción que pudo copiar el `.env`;
     - si se filtra, se regenera en el Portal.
  9. La caché sigue el `Cache-Control` de YouVersion, y nunca se guarda texto en disco.
- **Tablas de variables** iguales al contrato §6, con `YOUVERSION_*` y `FAKE_YV_*`. En PowerShell, la lista de `Remove-Item Env:` (patrón de T-05) añade `YOUVERSION_*` y `FAKE_YV_*`, con un aviso: quitar la variable de la sesión no toca el `.env`, que Compose sigue leyendo.
- **Demos sin red** (§7.3, M-T-14 y M-T-19…M-T-21), en bash y en PowerShell. Las tres URLs apuntan al falso, y la clave de marcador va en la línea de comandos (`YOUVERSION_APP_KEY=clave-de-prueba`). Esa clave tiene prioridad sobre el `.env`, así que la real no viaja al falso. Sin la tercera URL, una petición `nvi` de una demo con Bible API fallando saldría a la red, hacia YouVersion, con la clave del `.env`.
- **«Pruebas en vivo».**
  - Cómo pasar la clave sin escribirla: `set -a; . ./.env; set +a` antes de `go test`, o `docker run --env-file .env …` en las variantes con Docker.
  - El presupuesto de D30.
  - Que se saltan sin clave o con `403`.
- **«Endpoints».** El campo `attribution` en el ejemplo de `nvi`.

### 12.5 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`. Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

33. `feat(bible): USFM book codes`: `Book.USFM` en las 66 entradas (lista de §12.2) y `BookByUSFM`; U-BIB-5.
34. `refactor(provider): shared plain-text rules L5–L7`: `provider.PlainText`, que `bolls.cleanText` usa tras L2–L4. Sin cambios de comportamiento: U-BOL-3 y U-BOL-11 pasan sin tocarlos. Prueba nueva: U-PRV-1.
35. `feat(secret): redacted secret type`: `internal/secret`; U-SEC-1.
36. `feat(config): YouVersion settings`: variables, validación, `YouVersionActive`/`YouVersionOffReason`, log de arranque y servicio `api` de compose; U-CFG-1 (act.) y U-CFG-6…U-CFG-8.
37. `chore(docker): keep .env out of the build context`: `.dockerignore` y `.env.example`; M-T-24.
38. `feat(fakeprovider): emulate YouVersion Platform`: §12.4.7, `cmd/fakeprovider` (variables y log por petición) y servicio `fakeprovider` de compose; U-FAKE-7…U-FAKE-9.
39. `feat(youversion): YouVersion Platform client`: §12.4.4, sin la caché; U-YV-1…U-YV-7, U-YV-9 y U-YV-10.
40. `feat(youversion): response cache that follows Cache-Control`: §12.4.5; U-YV-8.
41. `feat(topics): per-version fallbacks, attribution and retryAfter`: §12.4.3, el handler y el cableado de `app.NewTopicsService`.
    - U-SVC-1…U-SVC-18 sólo cambian la llamada a `NewService`.
    - Pruebas nuevas: U-SVC-19…U-SVC-22 e I-T-32…I-T-41.
    - El helper de integración recibe la configuración de YouVersion, **inactivo por defecto** y con la clave canario. Así, todos los tests existentes conservan sus expectativas, I-T-22 incluido.
42. `test(live): opt-in YouVersion checks`: LT-5 y LT-4 (act.), según D30.
    - Una ejecución a mano. Con la clave del usuario sólo si el orquestador lo indica; se pasa con `--env-file .env` o con `set -a; . ./.env; set +a`, y nunca se lee, imprime ni copia.
    - El resultado consta en `worker-notes.md`: estados, latencias, cabeceras de caché y presupuesto usado. Sin texto, sin atribución y sin clave.
43. `docs(readme): NVI through YouVersion`: §12.4.8; verificar M-T-7 (act.) y M-T-19…M-T-24.

### 12.6 Plan de pruebas

Convenciones de §7, §10.7 y §11.5, más R1–R4 (§11.2) y R5 (§13.1). Fixtures y proveedor falso sólo con texto de marcador. Todos los tests usan como clave el **canario** `canario-clave-0123456789`, que nunca es una clave real.

**Actualización 2026-12-18:** §14.6 cambia U-CFG-1, U-SVC-20, I-T-17, I-T-33, I-T-39, LT-4, M-T-7 y M-T-19…M-T-23. Los demás siguen valiendo tal cual, I-T-41 incluido, porque el helper deja API Biblia en español inactiva por defecto.

#### 12.6.1 Tests unitarios

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 (act.) | config | defaults sin env | además: `YouVersionEnabled = true`, `YouVersionBaseURL = https://api.youversion.com`, `YouVersionBibleID = 128`, `YouVersionTimeout = 5s` y la clave vacía; `YouVersionActive() == false` con `YouVersionOffReason() == "no key"` | AC5 |
| U-CFG-6 | config | variables de YouVersion (tabla; más casos en §13.5, T-14) | `YOUVERSION_ENABLED`: los casos de U-CFG-4. `YOUVERSION_BASE_URL`: válidas `https://api.youversion.com/` (se recorta la `/`), `http://localhost:8081`, `http://127.0.0.1:1234`, `http://[::1]:8081` y `http://fakeprovider:8081`; error con `http://api.youversion.com`, `http://example.com`, `https://api.youversion.com/v1`, `https://api.youversion.com?x=1`, `https://api.youversion.com#x`, `https://u:p@api.youversion.com`, `ftp://x` y `api.youversion.com`. `YOUVERSION_BIBLE_ID`: válidos `128`, `2664`, `1637` y ` 128 `; error con `129`, `0`, `-1`, `abc` y `12.8`. `YOUVERSION_TIMEOUT`: error con `0`, `-1s` y `abc`. `YOUVERSION_APP_KEY`: `"  canario-clave-0123456789  "` se recorta; error con un espacio interior, un tabulador, una comilla doble o simple, o una `é`, y `err.Error()` no contiene el valor. Con `FALLBACK_ENABLED=false`, un valor inválido sigue dando error | AC5 |
| U-CFG-7 | config | activación (tabla) | `YouVersionActive()` es `true` sólo con `FallbackEnabled`, `YouVersionEnabled` y clave. Los otros siete casos → `false`, con el motivo de `YouVersionOffReason()`: `fallback disabled` tiene prioridad sobre `disabled`, y éste sobre `no key` | AC1, AC5 |
| U-CFG-8 | config | la clave no se muestra | con la clave canario: `fmt.Sprintf` del `Config` con `%v`, `%+v`, `%#v` y `%s`, `json.Marshal(cfg)` y un `slog` JSON con el `Config` como atributo → ninguna salida contiene el canario | AC5 |
| U-BIB-5 | bible | códigos USFM | los 66 códigos son distintos, tienen 3 caracteres y coinciden en orden con la lista de §12.2. Los 15 libros del catálogo: `genesis` `GEN`, `deuteronomio` `DEU`, `salmos` `PSA`, `eclesiastes` `ECC`, `mateo` `MAT`, `lucas` `LUK`, `juan` `JHN`, `hechos` `ACT`, `romanos` `ROM`, `1-corintios` `1CO`, `efesios` `EPH`, `colosenses` `COL`, `2-tesalonicenses` `2TH`, `1-timoteo` `1TI` y `1-pedro` `1PE`. `BookByUSFM` ida y vuelta en los 66; `BookByUSFM("jhn")` y `BookByUSFM("XXX")` → `false` | AC1 |
| U-PRV-1 | provider | `PlainText` (tabla) | `"Texto A,  texto B\n"` → `"Texto A, texto B"`. `""` y `" \n\t "` → `ErrEmptyText`. `"Texto <b>A</b>"`, `"Texto A<br>"`, `"Texto A >"`, `"Texto &amp; B"`, `"Texto &#60; B"`, `"Texto A&B"` y `"Texto &lt B"` → `ErrLeftoverMarkup`. `"Texto A & B"` y `"Texto A &, B"` se conservan. Ningún error contiene el texto | AC1, AC3 |
| U-SEC-1 | secret | redacción | con el canario: `fmt` con `%v`, `%+v`, `%#v`, `%s`, `%q`, `%x` y `%d` del `Secret`, de un struct con un campo exportado `Secret` y de otro con un campo **no exportado** `Secret`; `slog` (texto y JSON); y `json.Marshal` → nunca el canario. Donde se imprime el `Secret` aparece `[REDACTED]`. `Value()` devuelve el canario; `New("")` y el valor cero dan `IsZero()` | AC5 |
| U-BOL-3 y U-BOL-11 (act.) | bolls | limpieza | sin cambios: pasan igual tras la tarea 34 | AC1 |
| U-YV-1 | youversion | petición | metadatos: `GET /v1/bibles/128`; versículo: `GET /v1/bibles/128/passages/JHN.15.16`, con la consulta exactamente `format=text`. Cabeceras: `X-YVP-App-Key` = canario, `Accept: application/json` y `User-Agent: innovasis-bible-api`; sin cuerpo. El canario no aparece en la URL | AC1, AC5 |
| U-YV-2 | youversion | versículos en serie y rango exacto | `1-corintios` 11:23-26 → 4 peticiones, de `1CO.11.23` a `1CO.11.26`, en ese orden y **nunca dos a la vez**: el servidor cuenta las peticiones en curso, y el máximo es 1 (R1). Resultado: 23..26, con el texto limpio. Con un `404` en `1CO.11.24` → error `upstream_status` 404, sin peticiones a 25 ni a 26 | AC1, AC3 |
| U-YV-3 | youversion | pasaje inválido (tabla) | `invalid_payload` en estos casos: `id` `JHN.15.17`, `JHN.15.16-17` o `jhn.15.16` cuando se pidió `JHN.15.16`; falta `id` o `content`; `content` es `null`, un número o `""`; `content` con `<i>A</i>`, `<br>`, `&amp;` o `&#60;`; cuerpo vacío, `null`, `[]`, `"texto"` o JSON roto; un `204`. Válido: `content` `"Texto A,  texto B\n"` → `"Texto A, texto B"`, ignorando `reference` y los campos desconocidos | AC1, AC3 |
| U-YV-4 | youversion | atribución (tabla) | `copyright` `"  [NVI] Atribución A  "` → `"[NVI] Atribución A"`. Con `copyright` vacío, `"   "`, `null` o ausente y `promotional_content` `"https://example.invalid/"` → éste. Los dos vacíos o ausentes → `invalid_payload`. `copyright` con `<p>` → `invalid_payload`, aunque `promotional_content` sea válido. `copyright` numérico → `invalid_payload`. `id` `129` con `BibleID` 128 → `invalid_payload`. Una atribución en dos líneas se colapsa | AC1, AC3 |
| U-YV-5 | youversion | estados (tabla) | `401`, `403`, `404`, `412`, `422`, `500`, `502`, `503`, `504` y `304` → `upstream_status` con su estado; el cuerpo del error, que lleva una cadena testigo, no aparece en `err.Error()`. `302` hacia otro servidor `httptest` → `upstream_status` 302, y ese servidor recibe **0 peticiones** | AC3, AC5 |
| U-YV-6 | youversion | `429` y pausa (reloj falso) | `Retry-After: 30` → `upstream_status` 429 con `RetryAfter` 30 s. Antes de los 30 s, `Attribution` y `Passage` dan el mismo error, con `RetryAfter` igual a lo que queda y 0 peticiones; a los 30 s exactos, se envía. Sin `Retry-After`, o con `""`, `abc`, `-1`, `0`, `1.5` o una fecha HTTP → sin `RetryAfter` ni pausa: la llamada siguiente envía. `999999` → `RetryAfter` 24 h. Una entrada de caché vigente se sirve durante la pausa sin enviar nada | AC3 |
| U-YV-7 | youversion | red y plazo | servidor que cierra la conexión sin responder, y conexión rechazada → `network` (R5, §13.1). Servidor que bloquea hasta que se cancela la petición (tope de 10 s), con un ctx de 50 ms → `timeout` en < 2 s (R2) | AC3 |
| U-YV-8 | youversion | caché (tabla, reloj falso) | Se reutiliza con: `max-age=60` (sin peticiones hasta los 60 s; a los 60 s, una), `public, max-age=60`, `Max-Age=60`, `max-age=60` con `Age: 50` (vence a los 10 s), `max-age=60, s-maxage=10` (vence a los 10 s) y `max-age=60` con `Vary: Accept-Language`. No se reutiliza: sin cabecera, con `s-maxage=60` solo, `private, max-age=60`, `no-store`, `no-cache, max-age=60`, `max-age=0`, `max-age=abc`, `max-age="60"` o `max-age=60` con `Vary: *`. Nunca se guardan, aunque traigan `max-age=60`: un `500`, un `429` y un `200` inválido; la llamada siguiente vuelve a pedir. Metadatos y pasajes son entradas distintas | AC1, AC5 |
| U-YV-9 | youversion | versiones | `Supports(nvi) == true` y `Supports(rv1960) == false`; `Attribution` y `Passage` con `rv1960` → `ErrUnsupportedVersion` y 0 peticiones | AC1 |
| U-YV-10 | youversion | nada sensible en los errores | en todos los casos de U-YV-3…U-YV-7, `err.Error()` no contiene el canario ni `Texto`, y `errors.As` da un `*provider.Error` con `Provider == "youversion"` | AC3, AC5 |
| U-SVC-1…U-SVC-18 (act.) | topics | — | sólo cambia la llamada: `NewService(cat, principal)` o `NewService(cat, principal, respaldo)` | AC1, AC3 |
| U-SVC-19 | topics | respaldo por versión | respaldos `[A (sólo rv1960), B (sólo nvi)]`, con el principal fallando. `rv1960` → llama a A, 0 llamadas a B, `Provider == A`. `nvi` → llama a B, 0 a A. Con sólo `[A]`, `nvi` → `fallback = {provider: A, reason: "unsupported_version"}` y 0 llamadas. Sin respaldos → sin `fallback` | AC1, AC3 |
| U-SVC-20 | topics | atribución | respaldo con `Attributor`: `Attribution` se llama una vez por intento y **antes** que cualquier `Passage` (eventos registrados; R1). Si va bien → `Result.Attribution`. Si falla con `upstream_status` 403 → 0 llamadas a `Passage` y `fallback = {…, reason:"upstream_status", upstreamStatus:403}`. Si bloquea hasta su ctx → `fallback.reason:"timeout"`. Con un proveedor sin `Attributor`, la atribución queda vacía | AC1, AC3 |
| U-SVC-21 | topics | `retryAfter` | fallo del respaldo `upstream_status` 429 con `RetryAfter` de 1,5 s → `retryAfter: 2`; de 30 s → `30`; de 0 → sin la clave `retryAfter`. Un `invalid_payload` que trajera `RetryAfter` → sin la clave | AC3 |
| U-SVC-22 | topics | YouVersion sin caché por tema | respaldo con `CacheTTL = 0` y principal fallando: dos peticiones del mismo tema → dos intentos del respaldo; el log lleva `cache=off` | AC1 |
| U-FAKE-7 | fakeprovider | rutas de YouVersion | Metadatos de `128`, `2664` y `1637` → `200`, con el `id` pedido y la atribución de marcador; `999` → `404`. `JHN.15.16` → `{"id":"JHN.15.16","content":…,"reference":"Juan 15:16"}`, con un contenido crudo que lleva `"—  "`, `"\n"` y `[NVI]`. `JHN.15.16-17`, `JHN.15`, `XXX.1.1`, `JHN.22.1` y `JHN.15.177` → `404`. `format=html` → `422`. Sin cabecera o con la cabecera vacía → `401` con `fault`; con cualquier valor → `200` | AC1, AC3 |
| U-FAKE-8 | fakeprovider | opciones de YouVersion | `YVFailStatus` `401`, `403`, `404`, `422`, `429` y `503` → los cuerpos de §12.4.7 en las dos rutas; el `429`, con `Retry-After: 30` y `text/plain`. `YVDelay` respeta la cancelación. `YVCacheControl` sólo va en los `200`. Las opciones de Bible API y bolls.life no afectan a `/v1/…`, ni las de YouVersion a las otras rutas | AC3 |
| U-FAKE-9 | fakeprovider | `ConfigFromEnv` | `FAKE_YV_DELAY` (`-1s` → error), `FAKE_YV_FAIL_STATUS` (`99`, `600` y `abc` → error) y `FAKE_YV_CACHE_CONTROL` (se recorta; vale cualquier texto) | AC5 |

#### 12.6.2 Tests de integración

El helper de §7.2 y §10.7.2 recibe además la configuración de YouVersion, que por defecto está **inactivo**. Si un test lo activa, usa como URL el mismo proveedor falso, la clave canario, un plazo de 5 s y la edición 128. El contador del `Hook` distingue `/v1/` de `/api/read/` y de `/get-verses/`.

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-32 | `Empty=true` y YouVersion activo; los 5 temas con `?version=nvi` | 200, `"provider":"youversion"`, `attribution` = la del falso, `version:"nvi"` y las mismas tuplas que I-T-3. Cada `text` = `"[NVI] {Libro} {c}:{v} — texto de prueba, YouVersion"`. Peticiones a `/v1/` por tema: 6, 7, 6, 12 y 7 (los metadatos y una por versículo, todas con `format=text`). 0 peticiones a `/get-verses/` | AC1 |
| I-T-33 | YouVersion activo, otras versiones y proveedores | Sin `version` y con `Empty=true` → `"provider":"bolls.life"` y 0 peticiones a `/v1/`. Con Bible API sano y `nvi` → `"provider":"bible-api"` y 0 peticiones a `/v1/`. En los dos casos, el JSON **no tiene** la clave `attribution` | AC1 |
| I-T-34 | `Empty=true` y `FAKE_YV_FAIL_STATUS` = `401`, `403`, `404`, `422`, `500` y `503` (tabla) | 502, `reason:"invalid_payload"` y `details.fallback == {"provider":"youversion","reason":"upstream_status","upstreamStatus":N}`. Exactamente 1 petición a `/v1/` por petición: fallan los metadatos y no se pide ningún versículo | AC3 |
| I-T-35 | `Empty=true` y `FAKE_YV_FAIL_STATUS=429` | 1.ª petición (`soul`, `nvi`): `fallback == {…,"upstreamStatus":429,"retryAfter":30}`. 2.ª (`soul`) y 3.ª (`election`): el mismo `fallback`, con `1 ≤ retryAfter ≤ 30`, y 0 peticiones nuevas a `/v1/` (la pausa). `rv1960` sigue respondiendo 200 desde bolls.life | AC3 |
| I-T-36 | Plazo y red | `FAKE_YV_DELAY=10s` y `YOUVERSION_TIMEOUT=50ms` → 502 con `fallback == {"provider":"youversion","reason":"timeout","timeout":"50ms"}`, en < 2 s (R2). URL de YouVersion apuntando a un servidor que cierra la conexión sin responder (R5, §13.1) → `fallback == {"provider":"youversion","reason":"network"}` | AC3 |
| I-T-37 | `Empty=true` y un YouVersion ad hoc (tabla) | 502 con `fallback.reason:"invalid_payload"`, nunca 200, cuando un versículo trae `<i>…</i>`, trae `&amp;`, responde con el `id` de otro o trae un `content` vacío, y cuando responde un `204`. Con metadatos sin atribución (los dos campos vacíos), además, 0 peticiones de versículos. Con `copyright` vacío y `promotional_content` `"https://example.invalid/"` → 200 con esa `attribution` | AC1, AC3 |
| I-T-38 | Caché, con `Empty=true` (tabla por `FAKE_YV_CACHE_CONTROL`): los 5 temas con `nvi`, dos pasadas | Con `public, max-age=60`: la 1.ª pasada hace 34 peticiones a `/v1/`, porque los metadatos sólo se piden en el primer tema, y la 2.ª hace 0 y da los mismos cuerpos, aunque sigue llamando a `/api/read/`, porque Bible API va siempre primero. Vacío, `no-store`, `no-cache`, `private, max-age=60` y `max-age=0`: 38 peticiones en cada pasada | AC1, AC5 |
| I-T-39 | La clave (test no paralelo; el logger por defecto se sustituye por uno que escribe en un búfer y se restaura con `t.Cleanup`) | Las peticiones a `/v1/` llevan `X-YVP-App-Key` = canario, y las de `/api/read/` y `/get-verses/` nunca llevan esa cabecera. En los escenarios de I-T-32 e I-T-34…I-T-37, ni los cuerpos de respuesta ni el búfer del log contienen el canario | AC5 |
| I-T-40 | La URL de YouVersion responde `302` hacia otro `httptest` | Ese servidor recibe 0 peticiones; 502 con `fallback.upstreamStatus:302` | AC3, AC5 |
| I-T-41 | YouVersion inactivo (tabla), con `Empty=true` y `nvi`: sin clave; con clave y `YOUVERSION_ENABLED=false`; con clave y `FALLBACK_ENABLED=false` | En los dos primeros casos, exactamente el 502 de I-T-22 (`fallback == {"provider":"bolls.life","reason":"unsupported_version"}`); en el tercero, el de I-T-26, sin `details.fallback`. 0 peticiones a `/v1/` en los tres | AC1, AC3 |
| I-T-17 (act.) | — | las respuestas de error de I-T-34…I-T-37, I-T-40 e I-T-41 también validan contra el esquema del sobre | AC3, AC5 |

#### 12.6.3 Pruebas en vivo

| ID | Archivo | Verifica | AC |
|---|---|---|---|
| LT-5 | `internal/youversion/live_test.go` | **Configuración:** la da `config.Load()`, con `YOUVERSION_BASE_URL` y `YOUVERSION_BIBLE_ID` si están definidas; una clave inválida es un `t.Fatal` con el error de `config`, que no muestra el valor. **Sin clave:** si YouVersion queda inactivo → `t.Skip` con el motivo de `YouVersionOffReason()` (p. ej. `no key`). **Peticiones:** 2, separadas por 1 s: `Attribution` y el `Passage` de `juan` 15:16. **Fallos:** `403` → `t.Skip("licencia de la edición <id> no aceptada en el Platform Portal (403)")`; `429` → `t.Skip` con `retryAfter`; `401` → `t.Fatal("YouVersion rechaza la clave (401)")`. **Si van bien:** la atribución es utilizable (se anota de qué campo salió y su longitud), y el texto está limpio (L5–L7) y **no empieza** por el número del versículo seguido de un espacio; si empezara así, el formato texto marcaría versículos y habría que revisar D21. **Anota** el estado, la latencia y las cabeceras `Cache-Control`, `Age` y `Vary` de cada respuesta, mediante una función interna del cliente | AC1, AC5 |
| LT-4 (act.) | `internal/app/live_test.go` | **Sin clave**, como antes: `nvi` → 502 con `fallback.reason:"unsupported_version"` (o 200 de `bible-api`). **Con clave**, los 5 temas con `nvi` y 1 s entre temas: 200 con `provider:"youversion"`, `attribution` no vacía, las tuplas del catálogo (§4.2) y texto limpio; o 200 de `bible-api` si Bible API vuelve a tener datos. Un 502 con `fallback.upstreamStatus` 403 o 429 → `t.Skip`, con el mismo mensaje que LT-5, y los temas que faltan se saltan sin peticiones. Un 401 → `t.Fatal`. Como mucho 38 peticiones a YouVersion | AC1, AC3 |

Presupuesto por ejecución (D30): ≤ 40 peticiones a YouVersion, además de las de §11.5.3 (≤ 7 a bolls.life y ≈ 50 a Bible API). El comando no cambia (`-p 1`). Si un versículo del catálogo no existe por separado en la edición configurada, LT-4 da `502` con `upstreamStatus` 404. Si YouVersion lo une a otro, da `invalid_payload` por el `id`. En los dos casos, el remedio es ajustar el catálogo (§4.2), como dice §5.3.

#### 12.6.4 Pruebas manuales

En la copia de trabajo hay un `.env` con la clave del usuario, y `docker compose` la usa sin pedirla. Por eso:
- las demos con el proveedor falso (§7.3, M-T-14 y M-T-19…M-T-21) fijan `YOUVERSION_BASE_URL=http://fakeprovider:8081` y `YOUVERSION_APP_KEY=clave-de-prueba` en la línea de comandos, que tiene prioridad sobre el `.env`;
- las pruebas «sin clave», M-T-7 incluida, usan `YOUVERSION_ENABLED=false`;
- las que usan la clave real (M-T-7 con clave, M-T-22 y la segunda parte de M-T-23) se hacen sólo si el orquestador lo indica, como la tarea 42. Su salida no se copia a ningún sitio, porque lleva texto real.

**Actualización 2026-12-18:** las demos con el proveedor falso usan `fake.env`, que no deja entrar la clave del `.env`, y «sin clave» la NVI responde `200` desde API Biblia en español. M-T-7 y M-T-19…M-T-23 quedan como dice §14.6.4.

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-7 (act.) | como en §11.5.4 | `rv1960`, como antes. `nvi` según el caso: sin clave, el 502 con `unsupported_version` de siempre; con la clave y la licencia aceptada, 200 con `"provider":"youversion"` y `attribution`, con texto real que no se copia al repositorio; con la clave y la licencia pendiente (el caso de hoy), 502 con `details.fallback.upstreamStatus: 403` | AC1, AC3, AC5 |
| M-T-19 | `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build` y `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | 200, `"provider":"youversion"`, la `attribution` de marcador y 11 versículos `[NVI] … — texto de prueba, YouVersion`, sin red | AC1, AC5 |
| M-T-20 | Como M-T-19, con `FAKE_YV_FAIL_STATUS=403` (y después con `401` y con `429`) | 502 con `details.fallback.upstreamStatus` 403 (y 401). Con `429`: `retryAfter: 30`; si se repite antes de 30 s, el mismo error y ninguna línea `/v1/` nueva en `docker compose logs fakeprovider` | AC3 |
| M-T-21 | Como M-T-19, con `FAKE_YV_CACHE_CONTROL="public, max-age=60"`: pedir `soul` con `nvi` dos veces y contar las líneas con `/v1/` en `docker compose logs fakeprovider` | 6 líneas, no 12; sin la variable, 12 | AC1, AC5 |
| M-T-22 | `docker compose up --build` con la clave en `.env`; los 5 temas con `nvi` | Con la licencia aceptada, 200 con `"provider":"youversion"` y `attribution`. Sin ella, 502 con `upstreamStatus: 403` (el caso de hoy) | AC1 |
| M-T-23 | Primero, `YOUVERSION_ENABLED=false docker compose up --build` y una petición `nvi`. Después, tras M-T-22 (la clave real ya en uso), cargar el `.env` en la sesión (`set -a; . ./.env; set +a`) y contar las líneas del log que contienen la clave, sin imprimirlas: `test -n "$YOUVERSION_APP_KEY" && docker compose logs api \| grep -cF -e "$YOUVERSION_APP_KEY"` | Primero, el 502 con `unsupported_version` de siempre y, en el log de arranque, `youversion=off` con `youversionOff="disabled"`. Después, `0` | AC3, AC5 |
| M-T-24 | `docker build --target build -t rv-build .` y `docker run --rm --entrypoint ls rv-build -a /src` (ampliada en §13.5, T-13) | No aparecen ni `.env` ni `.env.example` | AC5 |

### 12.7 Definición de terminado (adicional)

Las listas de §8, §10.8 y §11.6 siguen valiendo. Además:

- [ ] `nvi` se sirve desde YouVersion según el contrato §2.3: sólo si está activo, con el tema completo, una petición de metadatos y una por versículo, rango exacto con el `id` repetido, L5–L7 y `attribution` junto a `provider: "youversion"`.
- [ ] Sin clave, con `YOUVERSION_ENABLED=false` o con `FALLBACK_ENABLED=false`, `nvi` da exactamente el 502 documentado (I-T-41). Desde el 2026-12-18, sólo si API Biblia en español también está inactiva (§14).
- [ ] Los errores de YouVersion llegan a `details.fallback` según el contrato §5, con `retryAfter` y la pausa (I-T-34, I-T-35); ningún reintento y ninguna redirección seguida.
- [ ] Caché según C1–C7 (U-YV-8, I-T-38); la caché por tema de D14 no se aplica a YouVersion.
- [ ] La clave sólo sale del entorno, sólo viaja en `X-YVP-App-Key` hacia `YOUVERSION_BASE_URL` y no aparece en el repositorio, los logs, los errores ni las respuestas (U-SEC-1, U-CFG-8, U-YV-10, I-T-39, M-T-23).
- [ ] `YOUVERSION_*` en `config`, compose, el log de arranque y el README; `.env` y `.env.*` en `.dockerignore`; `.env.example` versionado (M-T-24).
- [ ] El proveedor falso emula YouVersion con texto de marcador y las opciones `FAKE_YV_*`; M-T-19…M-T-21 funcionan sin red.
- [ ] LT-5 y LT-4 (act.) según D30, con una ejecución anotada en `worker-notes.md`, sin texto, sin atribución y sin clave.
- [ ] README según §12.4.8; M-T-7, M-T-22 y M-T-23 verificados.
- [ ] Ningún archivo, test ni log contiene texto bíblico real ni la clave.
- [ ] Cambios tras la revisión `50c4624`: además, la lista de §13.6.
- [ ] API Biblia en español como respaldo de `nvi` (2026-12-18): además, la lista de §14.7.

## 13. Cambios tras la revisión (50c4624)

Revisión: [`review.md`](review.md) §9, veredicto «Aprobado con observaciones», sin bloqueantes: T-12 (no bloqueante), T-13 y T-14 (sugerencias). Como en §9 y §11, también se corrigen. Contrato: §2.3, §6 y §9. Donde §13 difiera de §3–§12, manda §13; §5.7, §7.1, §7.2, §10.7, §11.2, §11.5, §12, §12.3, §12.4, §12.6 y §12.7 ya remiten aquí. §14 (2026-12-18) añade otro respaldo de `nvi`, API Biblia en español: donde difiera de esta sección, manda §14. §16 (2026-12-22) retira YouVersion y, con él, T-14 y los casos de T-12 de su cliente. Siguen vigentes R5 en los otros clientes y las reglas de `.dockerignore` (T-13).

| ID | Decisión | Dónde |
|---|---|---|
| T-12 | Regla R5: un error de red se prueba con un servidor que cierra la conexión sin responder (`hangUpServer`, Y-D19 de `worker-notes.md`), nunca con la URL de un servidor ya cerrado. Además, los tests de los tres clientes prueban una conexión rechazada, contra `http://127.0.0.1:1`. | §13.1, tarea 44 |
| T-13 | `.dockerignore` excluye `.env` y `.env.*` en cualquier carpeta: `**/.env` y `**/.env.*` sustituyen a los dos patrones de la raíz. | §13.2, tarea 45; contrato §6 |
| T-14 | `http` sólo hacia una IP de loopback sin zona o hacia un nombre que cumpla `^[A-Za-z][A-Za-z0-9_-]*$`. El contrato deja de prometer más de lo que la regla garantiza. | §13.3, tarea 46; contrato §2.3 y §6 |

### 13.1 T-12: errores de red sin servidor cerrado

**Causa** (revisión §9.5): al cerrar un servidor `httptest`, su puerto queda libre al momento, y otro test en paralelo puede recibirlo y responder. Entonces el test ve un `upstream_status` o un `invalid_payload` en lugar de `network`. Con otro programa abriendo y cerrando servidores a la vez, los tests con servidor cerrado fallaron 8 de 2100 veces; los de `hangUpServer`, ninguna.

**Decisión: regla R5**, que se suma a R1–R4 (§11.2).

| # | Regla |
|---|---|
| R5 | Un error de red se provoca de una de estas dos formas, y **nunca con la URL de un servidor ya cerrado**. **Conexión cortada:** un servidor abierto que cierra cada conexión en cuanto llega la petición, sin responder, y que conserva su puerto hasta el final del test (`hangUpServer`). **Conexión rechazada:** la URL fija `http://127.0.0.1:1`, con un ctx de 5 s. El puerto 1 es reservado, y el sistema no lo asigna a los servidores que se abren con el puerto `0`. |

Motivos:
- **AC3 sigue cubierto.** En los tres clientes, todo error de transporte que no sea el plazo pasa por la misma rama y da `network`.
- **Por qué también la rechazada.** Es el caso habitual cuando un proveedor está caído, y `hangUpServer` no lo produce. La revisión lo probó a mano con los tres proveedores: 200 de 200 peticiones a la API dieron `502` con `network`. Cuesta un caso por cliente, y el rechazo es inmediato.
- **Por qué sólo en los tests de los clientes.** Los de integración comprueban qué hace el servicio con un `network`, y eso no depende de cómo falló la conexión.
- **Por qué un ctx de 5 s.** Si un cortafuegos descarta el paquete en lugar de rechazarlo, el test falla con `timeout` en vez de quedarse esperando (R3).

Descartadas:
- **Volver al servidor cerrado, sin `t.Parallel()`.** `go test` ejecuta los paquetes en procesos paralelos, así que el puerto se lo puede quedar el test de otro paquete.
- **Usar sólo `http://127.0.0.1:1`.** Se perdería la conexión que se corta a mitad, que también ocurre.
- **Un `RoundTripper` que devuelva un error.** No pasaría por el transporte real.

| ID | Antes | Ahora |
|---|---|---|
| U-API-7, U-BOL-9 y U-YV-7 | servidor cerrado | conexión cortada y conexión rechazada |
| I-T-13 e I-T-36 | servidor cerrado | conexión cortada |
| I-F-8 ([`../favorites/plan.md`](../favorites/plan.md) §5.2) | proveedor cerrado o URL inválida | proveedor falso que siempre falla y, después, conexión cortada |
| U-API-10 e I-T-39 | no decían cómo se provoca el error de red | conexión cortada |

Los tests ya usan `hangUpServer` desde `49b4bd1`, y ningún otro test usa la URL de un servidor cerrado. Sólo falta el caso de la conexión rechazada (tarea 44).

### 13.2 T-13: ningún `.env` en el contexto de Docker

**Causa** (revisión §9.8): en `.dockerignore`, `.env` sólo vale en la raíz del contexto; en `.gitignore`, en cualquier carpeta. Un `cmd/api/.env` quedaba fuera de Git, pero entraba en la etapa de compilación y en su caché local. La imagen final no lo llevaba.

**Decisión.** En `.dockerignore`, `**/.env` y `**/.env.*` sustituyen a `.env` y `.env.*`. Así, los dos archivos de exclusión cubren las mismas carpetas.

Comprobado el 2026-12-18 (Docker 29.9.2, claves inventadas, sin tocar la copia de trabajo): con esos dos patrones no entra ningún `.env*`, ni de la raíz ni de una subcarpeta a cualquier profundidad, y los demás archivos siguen entrando. La prueba es M-T-24 (act.), en §13.5.

Descartadas:
- **Añadir los patrones nuevos y dejar los de la raíz**, como sugería la revisión. Sobran, porque `**` abarca también cero carpetas.
- **Una lista de lo que sí entra** (`*`, `!cmd/`, `!internal/`…). Un `.env` dentro de `cmd/` seguiría entrando, y habría que ampliar la lista con cada carpeta nueva.

### 13.3 T-14: hosts admitidos por `http`

**Causa** (revisión §9.8): `localHost` (`internal/config/config.go`) toma por «nombre sin puntos» todo lo que `net.ParseIP` no reconoce y no lleva un `.` ASCII. Eso incluye una IPv6 con zona, un host con un punto que no es ASCII y un número.

**Decisión.** Por `http`, el host debe ser una de estas dos cosas:
1. Una IP de loopback (`127.0.0.0/8` o `::1`), sin zona.
2. Un nombre que cumpla `^[A-Za-z][A-Za-z0-9_-]*$`: letras ASCII, cifras, `-` y `_`, empezando por una letra. `localhost` y `fakeprovider` lo cumplen, así que no necesitan un caso aparte.

La regla se aplica al host ya decodificado (`url.URL.Hostname()`), de modo que escribirlo con `%XX` no la evita. El mensaje de error la enuncia completa. Por `https` no cambia nada, porque la clave viaja cifrada.

| Host por `http` | Antes | Ahora | Motivo |
|---|---|---|---|
| `localhost`, `fakeprovider`, `fake_provider-2`, `127.0.0.1` y `[::1]` | sí | sí | — |
| `[fe80::1%25eth0]`, `[2001:db8::1%25x]` y `[::1%25lo]` | sí | no | Llevan zona. Un loopback no la necesita. |
| `example。com` (U+3002) y `example%E3%80%82com` | sí | no | No son ASCII. Go los convierte en `example.com` al conectarse. |
| `134744072` y `0x08080808` | sí | no | Son números, no nombres: algunos sistemas los leen como 8.8.8.8. |
| `nas` | sí | sí | No se distingue de un servicio de Compose. |

**Por qué debe empezar por una letra.** La regla de caracteres que sugería la revisión dejaría pasar los números. El orquestador vio que el `ping` de Windows lee `134744072` y `0x08080808` como 8.8.8.8. Con Go 1.27.5 depende del sistema (2026-12-18):

| Sistema | Cómo los lee Go | Comprobación |
|---|---|---|
| Linux, con el resolutor del sistema (glibc) | Como 8.8.8.8: la clave saldría sin cifrar a Internet. | Programa Go con `GODEBUG=netdns=cgo`, en un contenedor sin red. |
| Linux, con el resolutor propio de Go, el que usa por defecto | Como nombres, no como una IP. Es el único de la imagen, que se compila con `CGO_ENABLED=0`. | El mismo programa, con `GODEBUG=netdns=go`. |
| Windows | Como nombres, al contrario que `ping`. | Indirecta, sin un programa Go. Go llama a `GetAddrInfoW` sin opciones (`net/lookup_windows.go`), y esa llamada, hecha desde PowerShell, no encuentra el host. Sólo da 8.8.8.8 con la opción `AI_NUMERICHOST`. |
| macOS | Sin comprobar. | Go usa allí el resolutor del sistema (`net/conf.go`). |

Exigir una letra al principio cierra el caso en todos los sistemas. Sólo deja fuera los servicios de Compose cuyo nombre no empiece por una letra, y el proyecto no tiene ninguno.

**Lo que la regla no garantiza** (revisión §9.9). Un nombre sin puntos también puede ser otro equipo de la red (`http://nas:8081`), y el servicio no puede saberlo. El contrato decía que la clave nunca viajaría sin cifrar fuera de la máquina. Ahora dice lo que la regla garantiza y avisa de ese caso.

Descartadas:
- **`netip.ParseAddr`** (sugerencia de la revisión). No hace falta: una IP con zona no es una IP para `net.ParseIP` ni cumple la expresión del nombre, porque lleva `:` y `%`. Ya queda rechazada. Además, con `netip`, `::1%lo` contaría como loopback.
- **Admitir sólo `localhost`, loopback y `fakeprovider`.** Ataría la configuración de producción al nombre de una herramienta de pruebas y prohibiría cualquier otro servicio de Compose.
- **Resolver el nombre al arrancar y exigir una IP privada.** El arranque dependería del DNS, y un equipo de la red local también tiene una IP privada.

### 13.4 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`, que citan el ID del hallazgo (`AGENTS.md`). Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

44. `fix(test): refused connections in the provider clients (T-12)`: el caso de la conexión rechazada (R5) en U-API-7, U-BOL-9 y U-YV-7. `hangUpServer` y los tests que ya lo usan no cambian. Aceptación, sin ningún fallo: `go test -race -count=200 -run '^TestNetwork' ./internal/bibleapi ./internal/bolls ./internal/youversion`.
45. `fix(docker): keep .env files of any folder out of the build context (T-13)`:
    - `.dockerignore`: los dos patrones de §13.2, y su comentario.
    - README: el párrafo «Archivo `.env`», con «en cualquier carpeta» como en el contrato §6, y la fila de M-T-24, como en §13.5.
    - M-T-24 (act.) se hace después del commit, porque `git archive` exporta `HEAD`.
46. `fix(config): only loopback IPs and plain names over http (T-14)`:
    - `internal/config/config.go`: `localHost`, su comentario, el de `youVersionBaseURL` y el mensaje de error; U-CFG-6 (act.).
    - README: la fila de `YOUVERSION_BASE_URL`, igual que en el contrato §6, y la viñeta de «Cuidados con la clave» que dice hacia dónde se envía, como en el contrato §2.3.
47. `docs(readme): Docker ignores .env.example too` (añadida el 2026-12-19, tras las tareas 44–46): README, párrafo «Archivo `.env`». La excepción de `.env.example` es sólo de Git; Docker también lo ignora, como comprueba M-T-24. El texto, como en el contrato §6.

`docs/topics/worker-notes.md`, en un commit `docs(topics)` aparte: el resultado de la aceptación de la tarea 44 y de M-T-24, y que R5 adopta Y-D19.

### 13.5 Plan de pruebas

Convenciones de §12.6. Cambian cuatro tests y una prueba manual; no hay ningún ID nuevo.

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-API-7 (act.) | bibleapi | red | conexión cortada → `network`; conexión rechazada (`http://127.0.0.1:1`, ctx de 5 s) → `network` | AC3 |
| U-BOL-9 (act.) | bolls | red y plazo | los mismos dos casos; el del plazo no cambia (§11.2, R2) | AC3 |
| U-YV-7 (act.) | youversion | red y plazo | los mismos dos casos, con `Attribution`; los del plazo no cambian | AC3 |
| U-CFG-6 (act.) | config | `YOUVERSION_BASE_URL` (tabla) | Además de los casos de §12.6.1. Válida: `http://fake_provider-2:8081`. Error, también con `FALLBACK_ENABLED=false`: `http://[fe80::1%25eth0]:8081`, `http://[2001:db8::1%25x]`, `http://[::1%25lo]:8081`, `http://example。com` (U+3002), `http://example%E3%80%82com`, `http://134744072` y `http://0x08080808` | AC5 |

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-24 (act.) | **En una copia limpia, nunca en la copia de trabajo:** allí el `.env` puede tener la clave real, y esta prueba lo sobrescribiría. Una sola línea hace la copia de `HEAD` y crea en ella cuatro archivos con una clave inventada: `d=$(mktemp -d) && git archive HEAD \| tar -x -C "$d" && cd "$d" && for f in .env .env.local cmd/api/.env internal/config/.env.local; do echo YOUVERSION_APP_KEY=clave-inventada > "$f"; done`. No se debe partir: gracias a los `&&`, si falla la copia no se escribe nada en la copia de trabajo (Y-D20). Después, `docker build --target build -t rv-build .`, `docker run --rm --entrypoint find rv-build /src -name ".env*" -o -name main.go` (en Git Bash, con `MSYS_NO_PATHCONV=1` delante) y `docker rmi rv-build` | Sólo `/src/cmd/api/main.go` y `/src/cmd/fakeprovider/main.go`, que prueban que `find` miró donde debía. Ningún `.env*`, tampoco `.env.example` | AC5 |

### 13.6 Definición de terminado (adicional)

Las listas de §8, §10.8, §11.6 y §12.7 siguen valiendo. Además:

- [ ] Ningún test usa la URL de un servidor ya cerrado. U-API-7, U-BOL-9 y U-YV-7 prueban las dos formas de R5, y la aceptación de la tarea 44 consta en `worker-notes.md`.
- [ ] `.dockerignore` lleva `**/.env` y `**/.env.*`; M-T-24 (act.) verificada en una copia limpia.
- [ ] El README dice, como el contrato §6, que Docker ignora también `.env.example` (tarea 47).
- [ ] La regla de los hosts por `http` es la misma en `config`, en su mensaje de error, en el contrato §6 y en el README; U-CFG-6 (act.) pasa.
- [ ] `go test -race ./...` y `go vet -tags live ./...` en verde.
- [ ] Ningún archivo, test ni log contiene texto bíblico real ni la clave.

## 14. NVI desde API Biblia en español (2026-12-18)

Origen: [`docs/challenge.md`](../challenge.md), sección «Actualización del entorno (2026-12-18)» (commit `e9b2abb`). Contrato: [`docs/contract.md`](../contract.md):
- §1, §2 y §8;
- §2.3, con la subsección «Proveedor de respaldo de `nvi`: API Biblia en español»;
- §5: `details.fallback` y precedencia;
- §6 y §9.

**Objetivo:** después de clonar el repositorio y ejecutar `docker compose up`, `?version=nvi` devuelve la NVI real, sin clave y sin configurar nada.

Donde §14 difiera de §3–§13, manda §14. §3, §4, §5.4, §5.7, §7.2, §7.3, §10, §10.1, §10.3, §10.4, §10.7, §11, §11.6, §12, §12.1, §12.3, §12.4, §12.6, §12.7 y §13 ya remiten aquí. §15 (2026-12-20) recoge los cambios tras la revisión (D43–D45): §14 ya los incluye, y donde difieran, manda §15. §16 (2026-12-22) retira YouVersion: lo que esta sección dice de él ya no vale, y donde difiera, manda §16.

Criterios cubiertos:
- **AC1:** texto NVI real para los cinco temas, sin clave.
- **AC3:** errores del proveedor nuevo en `details.fallback`.
- **AC5:** contrato, README, Docker y configuración coherentes.

### 14.1 Contexto

- **Hoy `nvi` responde `502`.** Bible API sigue sin datos, y YouVersion rechaza la clave del usuario con `403`, porque la licencia de Biblica no está aceptada.
- **Decisión del usuario (fija, no se revisa):**
  1. API Biblia en español sirve `nvi` cuando Bible API falla, sin clave. Bible API sigue siendo la fuente principal de las dos versiones, y bolls.life, el respaldo de `rv1960`.
  2. YouVersion queda como opción para quien tenga clave y licencia.
  3. La respuesta en `nvi` muestra el crédito de la NVI.
  4. Nunca se entrega otra traducción como si fuera NVI, y el repositorio no contiene texto bíblico real.
- **Límites de la fuente.** Es un proyecto independiente. No indica con qué licencia sirve los textos ni qué edición de la NVI usa, no publica límites de uso y no garantiza el servicio: puede desaparecer o retirar la NVI, como hizo bolls.life. De ahí salen tres requisitos: pedirle poco (D37 y D38), comprobar todo lo que responda (D34 y D35) y poder desactivarla (D32).

### 14.2 Hallazgos sobre API Biblia en español (2026-12-18)

Fuentes:
- Las comprobaciones del orquestador contra la API real, con los 33 versículos del catálogo.
- La especificación OpenAPI pública, `{base}/openapi.json`.
- Cinco peticiones del Planner, espaciadas: tres de versículos (7 en total) y dos de metadatos. Ningún texto se imprimió ni entró en el repositorio.

| Aspecto | Comportamiento |
|---|---|
| Base y acceso | `https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev`. La base **lleva ruta** (`/dev`). Sin cuenta ni clave. Sirve `RVR1960`, `LBLA` y `NVI`. |
| Petición | `GET {base}/api/books/{libro}/verses/{rango}?version=NVI`. El libro es `spa-NVI:` y su código OSIS (`spa-NVI:1Cor`). El rango va como `11:23-26`. **`15:16`, sin final, significa «hasta el final del capítulo»**: para la API, un solo versículo es `15:16-16`. El cliente no lo pide nunca así (D43). Sin `version`, la API supone `RVR1960`. |
| Respuesta `200` | Un array JSON con un objeto por versículo; la especificación admite también `null`. Cada objeto trae `id`, `reference`, `chapterId`, `chapterNumber`, `verseNumber`, `text` y `cleanText`. `id` es, p. ej., `spa-NVI:1Cor.11.23`; los números son enteros. |
| `cleanText` | En los 33 versículos empieza con el número del versículo pegado al texto (`16Texto…`). Detrás viene una letra en 31, `¿` en uno y una raya (`—`) en otro; nunca un espacio ni otra cifra. No contiene marcado, saltos de línea, dobles espacios ni marcas de nota. |
| `text` | **No es el texto del versículo.** En 6 de los 7 versículos del Planner llega vacío, y en el otro sólo trae títulos (`<h2>` y `<h3>`). |
| `reference` | Usa sus propios nombres de libro (`Salmo 42:1`, no `Salmos`), así que no sirve para validar. |
| Libros | Los 66, en el mismo orden y con el mismo número de capítulos que §4.1 (comparados todos). Códigos OSIS, en el orden de la columna `#` de §4.1: `Gen`, `Exod`, `Lev`, `Num`, `Deut`, `Josh`, `Judg`, `Ruth`, `1Sam`, `2Sam`, `1Kgs`, `2Kgs`, `1Chr`, `2Chr`, `Ezra`, `Neh`, `Esth`, `Job`, `Ps`, `Prov`, `Eccl`, `Song`, `Isa`, `Jer`, `Lam`, `Ezek`, `Dan`, `Hos`, `Joel`, `Amos`, `Obad`, `Jonah`, `Mic`, `Nah`, `Hab`, `Zeph`, `Hag`, `Zech`, `Mal`, `Matt`, `Mark`, `Luke`, `John`, `Acts`, `Rom`, `1Cor`, `2Cor`, `Gal`, `Eph`, `Phil`, `Col`, `1Thess`, `2Thess`, `1Tim`, `2Tim`, `Titus`, `Phlm`, `Heb`, `Jas`, `1Pet`, `2Pet`, `1John`, `2John`, `3John`, `Jude` y `Rev`. |
| Errores | `application/problem+json` con `title`, `status` y `detail`. `404`: un versículo que no existe (también al final de un rango), falta `version=NVI` o el `id` es de otra traducción. `422`: un libro o una versión que no existen. |
| Caché | `Cache-Control: public, max-age=14400` (4 h) y `Age`, sin `Vary`. Delante hay una CDN que responde desde su propia caché. |
| Carga | No publica ningún límite, y las respuestas no traen cabeceras de límite de tasa. Con 4 peticiones a la vez, la más lenta tardó 1,6 s; desde la caché de la CDN, entre 0,3 y 0,4 s. |
| Crédito | No envía ninguno. |

### 14.3 Decisiones

| # | Tema | Decisión |
|---|---|---|
| D32 | Nombres y activación | Valor de `provider`: **`"spanish-bible-api"`** (`provider.NameSpanishBible`), el nombre que usa el propio proyecto en su documentación. «api-biblia» se confundiría con ApiBiblia, otro servicio, ya descartado en `docs/challenge.md`. Paquete: `internal/spanishbible`. Variables: `SPANISH_BIBLE_ENABLED` (`true`), `SPANISH_BIBLE_BASE_URL` (la base de §14.2) y `SPANISH_BIBLE_TIMEOUT` (`10s`; antes de D45, `5s`). Está activa si `FALLBACK_ENABLED` y `SPANISH_BIBLE_ENABLED` valen `true`, y las dos valen `true` por defecto. `FALLBACK_ENABLED=false` sigue apagando **todos** los respaldos. |
| D33 | Varios respaldos por versión | El servicio prueba, en orden, **todos los respaldos que sirven la versión**, cada uno con el tema completo y con su propio plazo, y usa el primero que responde bien. Para `nvi`: YouVersion, si está activo, y después API Biblia en español. YouVersion va primero porque es el canal de la editorial y porque sólo está activo si el operador puso su clave a propósito. Cualquier fallo suyo pasa al siguiente, también el `403` de una licencia sin aceptar. Si fallan todos, `details.fallback` describe **el último que se intentó**, con la forma de siempre; cada fallo queda además en su línea del log. Es el cambio más pequeño que cumple el objetivo: `NewService` ya recibe una lista, pero hoy sólo usa el primer respaldo que acepta la versión (D19). Falta recorrerla, sin campos nuevos en la respuesta. Coste con una clave sin licencia: una petición más a YouVersion por cada petición `nvi`. `YOUVERSION_ENABLED=false` la evita. |
| D34 | Petición y validación | **Una petición por referencia**, con el `id` de la NVI, `version=NVI` y siempre con el final del rango: `GET {base}/api/books/spa-NVI:1Cor/verses/11:23-26?version=NVI`. Un solo versículo se pide junto con un vecino, `15:15-16` para 15:16, y sólo se devuelve el de la referencia (T-15, D43). La respuesta debe ser un array con exactamente un objeto por versículo del rango enviado (T-01). En cada objeto, `id` debe ser exactamente `spa-NVI:{OSIS}.{capítulo}.{versículo}`, y `chapterNumber` y `verseNumber` deben coincidir. Además, dos versículos de una misma respuesta **no pueden traer el mismo texto**: es la señal de una traducción retirada, porque bolls.life puso el mismo aviso en todos los versículos (§10.2, hallazgo 6). Como ninguna respuesta trae un solo versículo, la regla vale para todas (D43). Cualquier violación → `invalid_payload`. `reference`, `chapterId` y `text` se ignoran (L1). Lo que no se puede detectar en cada petición es otra traducción servida bajo un `id` de la NVI; lo vigila LT-6, que compara un versículo con el de RVR1960. |
| D35 | Número inicial y limpieza | Se usa `cleanText`. Tras recortar los extremos, **si empieza con el número del versículo**, se quita. **Si no hay número**, el texto se usa tal cual: si la API corrige el fallo algún día, la NVI sigue funcionando sin cambios. **Si queda otra cifra antes de la primera letra** (en el versículo 16, `17…`, o `16-17…` y `16 17…`, que serían dos versículos unidos) → `invalid_payload`, porque el texto puede ser de otro versículo (T-16, D44). Después se aplican L5–L7 con `provider.PlainText`, sin decodificar nada. Un `¿` o una raya (`—`) tras el número son parte del texto y se conservan. Límite conocido: un versículo cuyo propio texto llevara una cifra antes de la primera letra se rechazaría (`16` y `12 Texto` llegarían como `1612 Texto`). En el catálogo no hay ninguno. |
| D36 | Crédito | `attribution` acompaña a **toda respuesta `nvi`**, la sirva quien la sirva, y nunca a una `rv1960`. La decisión del usuario habla de la respuesta en `nvi`, y el crédito es del texto, no del proveedor; por eso también lo lleva la NVI de Bible API. YouVersion conserva el suyo, que es el que da la editorial para la edición servida. Bible API y API Biblia en español no envían ninguno, así que se usa una línea fija: **`Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc.`** Empieza como el crédito que pide la página de derechos de la NVI en Biblia.com, y nombra al titular que indica Bible Gateway. No lleva año ni «usado con permiso», porque no se pueden comprobar: la API no dice qué edición sirve ni con qué licencia. |
| D37 | Caché | **Por respuesta, según su `Cache-Control`**, con las reglas C1–C7 (§12.4.5), como YouVersion: hoy, 4 h menos lo que diga `Age`. Como mucho, 20 entradas, una por referencia del catálogo. El código sale de `youversion` a un paquete común, `internal/upstream`, en lugar de copiarse. La caché por tema de bolls.life (D14) no se usa (`CacheTTL = 0`): sus 24 h superan las 4 h que marca la API, y si ésta retirase la NVI, el servicio la seguiría sirviendo hasta un día entero. Un aviso nunca se guarda, porque sólo entra una respuesta que pasa todas las comprobaciones de D34 (T-15). |
| D38 | Carga y errores | Como mucho **4 peticiones a la vez en todo el proceso**, aunque lleguen varias peticiones `nvi` juntas. Esperar turno cuenta dentro del plazo, y al conseguirlo se vuelve a mirar la caché. Ningún reintento y ninguna redirección seguida. Todo estado fuera de 200–299, `3xx` incluidos, → `upstream_status`; red → `network`; plazo vencido → `timeout`. La API no publica ningún límite de tasa. Si responde `429`, vale lo mismo que con YouVersion (D24): con un `Retry-After` válido, en segundos, se abre una pausa sin peticiones y `details.fallback` lleva `retryAfter`; sin él, es un `upstream_status` más y no se inventa una espera. El cuerpo de un error se descarta: nunca llega a un log ni a una respuesta. |
| D39 | Proveedor falso y demos | El proveedor falso emula también esta API en el mismo puerto, con texto de marcador: el número pegado en `cleanText`, un título en `text`, los errores y los retardos. Opciones: `FAKE_SB_DELAY`, `FAKE_SB_FAIL_STATUS`, `FAKE_SB_CACHE_CONTROL` y `FAKE_SB_OTHER_TRANSLATION`, que responde con otra traducción. Como las demos necesitarían ya cuatro URLs y una clave de marcador en cada comando, pasan a un archivo versionado, **`fake.env`**: `docker compose --env-file fake.env --profile fake up --build`. Con `--env-file`, Compose **no lee el `.env`**, así que la clave real no entra en ninguna demo, y ninguna URL olvidada saca una demo a la red. Las variables de la línea de comandos siguen teniendo prioridad. Comprobado con Compose v5.6.1 y valores inventados. |
| D40 | Pruebas en vivo | No necesitan clave, así que cualquiera puede ejecutarlas con la etiqueta `live`. Presupuesto: **≤ 25 peticiones** a esta API por ejecución. LT-6 hace 3, separadas por 1 s. LT-4 (act.) recorre los 5 temas en `nvi`, con 1 s entre temas: ≤ 20. Se saltan ante un `429`, un `5xx`, un fallo de red o un plazo vencido, que no son regresiones. Un `404`, un `422`, un `3xx` o un payload inválido **es un fallo**: la API cambió o retiró la NVI. Nunca imprimen texto bíblico. |
| D41 | README | La NVI funciona sin clave. Se reescribe todo lo que dice lo contrario, YouVersion queda como fuente oficial opcional y se explican los límites de §14.1. Lista en §14.4.8. |
| D42 | Alcance | `Supports` sólo acepta `nvi`. bolls.life sigue siendo el único respaldo de `rv1960`, aunque la API nueva también tenga RVR1960: lo decidió el usuario, y un segundo respaldo añadiría carga a un proyecto pequeño sin hacer falta. |

Coste por petición `nvi`, sin caché: 4 peticiones a API Biblia en español, una por referencia, en todos los temas; el catálogo completo, 20. Antes van las 4 a Bible API, como siempre. Peor caso en tiempo: `BIBLE_API_TIMEOUT + SPANISH_BIBLE_TIMEOUT` (≈ 15 s, desde D45); con YouVersion activo se suma `YOUVERSION_TIMEOUT` (≈ 20 s).

Descartadas:

| Alternativa | Por qué no |
|---|---|
| API Biblia en español primero, y YouVersion después | Mientras la primera respondiera, YouVersion no se usaría nunca, aunque hubiera clave y licencia. |
| Un solo respaldo de `nvi`, elegido al arrancar | Más simple, porque no toca el servicio. Pero con una clave sin licencia se elegiría YouVersion y `nvi` daría `502`: justo el caso que hay que resolver. |
| Recordar el `403` de YouVersion durante un tiempo | Ahorra una petición rápida a cambio de más estado, y la NVI oficial tardaría en aparecer tras aceptar la licencia. |
| Una lista con todos los fallos en `details` | Un campo nuevo para un dato que sólo interesa al operador y que ya está en el log. Se puede añadir después sin romper a nadie. |
| Usar `text` sin sus títulos | No contiene el versículo. |
| Quitar cualquier número inicial, o exigirlo siempre | Lo primero ocultaría el texto de otro versículo. Lo segundo rompería la NVI el día que la API corrija el fallo. |
| Que el cliente nuevo dé el crédito, como YouVersion (`Attributor`) | Sólo valdría para ese proveedor: la NVI de Bible API seguiría sin crédito. |
| Copiar en el paquete nuevo la caché y la pausa de `youversion` | Dos copias de las mismas reglas, que acabarían siendo distintas. |
| Una pausa fija tras un `429` sin `Retry-After` | Sería un número inventado. Con la caché, el servicio ya hace muy pocas peticiones. |
| Seguir con todas las URLs en la línea de comandos de cada demo | Cinco variables por comando, en dos terminales; olvidar una enviaría la demo a la red. |

### 14.4 Diseño

#### 14.4.1 Paquetes nuevos y cambiados

```
internal/bible/books.go           // Book.OSIS (66 códigos) y BookByOSIS; Version.Credit
internal/upstream/cache.go        // NUEVO: caché según Cache-Control (C1–C7); sale de youversion/cache.go
internal/upstream/pause.go        // NUEVO: Retry-After y pausa (D24); sale de youversion/client.go
internal/youversion/client.go     // usa upstream, sin cambio de comportamiento; su cache.go desaparece
internal/provider/provider.go     // NameSpanishBible
internal/spanishbible/client.go   // NUEVO: petición, validación, número inicial, turnos, caché y pausa
internal/topics/service.go        // prueba todos los respaldos de la versión; crédito de la NVI
internal/config/config.go         // SPANISH_BIBLE_*; SpanishBibleActive
internal/app/providers.go         // añade el respaldo, detrás de YouVersion
internal/fakeprovider/            // + GET /api/books/{book}/verses/{range}; opciones SB*
cmd/fakeprovider/main.go          // FAKE_SB_*
cmd/api/main.go                   // log de arranque
docker-compose.yml, .env.example, .dockerignore, fake.env (NUEVO)
```

Dependencias:
- `upstream` no importa ningún paquete del módulo.
- `spanishbible` → `provider`, `bible` y `upstream`.
- `topics` sigue sin importar clientes concretos.
- `favorites` sólo usa `bible`, donde todo son añadidos: su plan no cambia.

#### 14.4.2 Tipos

```go
// internal/bible (añadidos)
type Book struct { Number int; USFM, OSIS, Slug, Name string; Chapters int } // OSIS: Gen … Rev (§14.2)
func BookByOSIS(code string) (Book, bool) // exacto; lo usa el proveedor falso
func (v Version) Credit() string          // nvi: la línea de D36; rv1960: ""

// internal/provider (añadido)
const NameSpanishBible = "spanish-bible-api"

// internal/upstream (nuevo)
type Cache[V any] struct{ /* mutex; url → valor y vencimiento */ }
func NewCache[V any]() *Cache[V]
func (c *Cache[V]) Get(url string, now time.Time) (V, bool)
func (c *Cache[V]) Put(url string, value V, expires time.Time)
func Lifetime(h http.Header) (time.Duration, bool)   // C3–C5
func RetryAfter(h http.Header) (time.Duration, bool) // D24: segundos enteros, de 1 a 86 400
type Pause struct{ /* mutex; hasta cuándo */ }
func (p *Pause) Left(now time.Time) time.Duration
func (p *Pause) Extend(now time.Time, d time.Duration) // nunca la acorta

// internal/spanishbible (nuevo)
func NewClient(baseURL string) *Client
func (c *Client) Supports(v bible.Version) bool // sólo nvi
func (c *Client) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
var ErrUnsupportedVersion = errors.New("spanishbible: version not served") // rv1960: ninguna petición

// internal/config (añadidos)
// Config gana SpanishBibleEnabled bool, SpanishBibleBaseURL string y SpanishBibleTimeout time.Duration.
func (c Config) SpanishBibleActive() bool // FallbackEnabled && SpanishBibleEnabled
```

#### 14.4.3 Algoritmo de `Service.Verses` (cambios sobre §12.4.3)

1. Sin cambios: E6, E5 (en el handler) y el intento con Bible API.
2. **Respaldos de la versión:** todos los elementos de `s.fallbacks` cuyo `Supports` sea `nil` o acepte `v`, en el orden de la lista. Si no hay ninguno, todo queda como en §12.4.3, paso 2: `unsupported_version` con el primero de la lista, o nada si la lista está vacía.
3. **Para cada uno, en orden:**
   - si la petición entrante ya está cancelada, se para;
   - si tiene `CacheTTL > 0` (sólo bolls.life) y hay un acierto, se responde con él;
   - si no, `attempt`, con un plazo nuevo derivado del contexto de la petición, nunca del intento anterior;
   - si responde bien → `provider fallback used` y `200`;
   - si falla, por el motivo que sea → `provider fallback failed` y el siguiente.
4. **Si fallan todos:** el error de Bible API con `details.fallback` = el resultado del **último que se intentó**. Si no se intentó ninguno porque el cliente se desconectó, sin `details.fallback`, como hasta ahora.
5. **Crédito (D36).** En toda respuesta correcta, si `Result.Attribution` queda vacía, se usa `v.Credit()`. También cuando sirvió Bible API.

Los logs no cambian de forma: `provider fallback failed` ya lleva `fallback`, `fallbackKind`, `fallbackRef` y `fallbackError`. Ahora sale una línea por respaldo fallido, aunque después otro responda bien. Ahí se ve, por ejemplo, el `403` de YouVersion, que ya no llega a la respuesta. En el handler sólo cambia el comentario de `Attribution`: el campo sigue siendo `omitempty`, y con `rv1960` queda vacío.

#### 14.4.4 Paquete `upstream`

- Es un traslado, no una reescritura: `responseCache` pasa a `Cache[V]`, `lifetime` a `Lifetime`, `parseRetryAfter` a `RetryAfter`, y `pausedUntil`, `pauseLeft` y `pause` a `Pause`. Las reglas C1–C7 y D24 no cambian.
- `Cache` es genérica porque `youversion` guarda una cadena por URL, y `spanishbible`, una lista de versículos.
- El reloj sigue en cada cliente (`now`), que lo pasa en cada llamada. Por eso los tests de `youversion` no se tocan: **U-YV-1…U-YV-10 son la prueba de que nada cambia.**
- Cada cliente tiene su caché y su pausa: un `429` de uno no frena al otro.

#### 14.4.5 Cliente `spanishbible`

- **Petición.** `GET {base}/api/books/spa-NVI:{OSIS}/verses/{capítulo}:{desde}-{hasta}?version=NVI`, siempre con el final del rango y con dos versículos como mínimo (D43, §15.1). Cabeceras: `Accept: application/json` y `User-Agent: innovasis-bible-api`, como los otros clientes. Usa un `http.Client` propio, sin `Timeout` (el plazo lo pone el ctx) y sin seguir redirecciones (`http.ErrUseLastResponse`).
- **Orden dentro de `Passage`:**
  1. Una versión distinta de `nvi` → `ErrUnsupportedVersion`. Un rango no válido o un libro sin código OSIS → error. Ninguno de los dos hace peticiones.
  2. La caché: si hay un acierto, se devuelve una copia.
  3. El turno: un canal con 4 huecos. Se espera con el ctx; si vence el plazo → `timeout`; si se cancela → `network`.
  4. La caché otra vez, por si otra petición la llenó durante la espera.
  5. La pausa: si está vigente → `upstream_status` 429, con `RetryAfter` igual a lo que queda.
  6. El envío. El turno se devuelve al terminar, también si falla.
- **Respuesta.** Las clases de error, el límite de lectura (1 MiB) y el drenado de los cuerpos de error (64 KiB) son los de §12.4.4.
- **Validación (D34 y D35), en este orden.** Cualquier violación → `invalid_payload`.
  1. Tras recortar espacios, el cuerpo es un array JSON; un cuerpo vacío, `null` u otra forma no valen.
  2. El array tiene exactamente `hasta − desde + 1` elementos.
  3. Cada elemento trae `id` y `cleanText` (cadenas) y `chapterNumber` y `verseNumber` (enteros). Se decodifican a campos puntero, para distinguir «ausente» de «cero». Los demás campos se ignoran.
  4. `verseNumber` está en el rango y no se repite; `chapterNumber` es el capítulo pedido; `id` es exactamente `spa-NVI:{OSIS}.{capítulo}.{verseNumber}`.
  5. El número inicial cumple D35, y el resto, L5–L7.
  6. Ningún texto, ya limpio, se repite dentro de la respuesta.

  El resultado se ordena por número de versículo.
- **Caché.** La lista ya validada de un `200`, con el vecino si lo hay, durante lo que permita `upstream.Lifetime`. Se guardan y se devuelven copias.
- **Errores.** `*provider.Error` con `Provider = "spanish-bible-api"` y `Ref`, para los logs, como `"spa-NVI:1Cor 11:23-26"`. Mensajes fijos: nunca el texto ni el cuerpo de la respuesta.
- **Traducción.** Una función interna recibe el código (`"NVI"`), construye la petición con él y valida los `id` contra él. `Passage` siempre le pasa `"NVI"`; sólo LT-6 la llama también con `"RVR1960"`.
- **Reloj.** El campo no exportado `now`, como en `youversion`.

#### 14.4.6 Configuración, `main`, compose y archivos de entorno

- **`config`.** Constantes `DefaultSpanishBibleEnabled = true`, `DefaultSpanishBibleBaseURL` (la base de §14.2) y `DefaultSpanishBibleTimeout = 10 * time.Second` (D45). `SPANISH_BIBLE_BASE_URL` se valida como `BIBLE_API_BASE_URL`, que admite una ruta. La regla más estricta de `YOUVERSION_BASE_URL` (`localHost`, §13.3) no hace falta: hacia esta API no viaja ninguna clave. Las tres se validan siempre, aunque el respaldo esté desactivado.
- **`app.NewTopicsService`.** Los respaldos quedan, en este orden: `[bolls (si FallbackEnabled), youversion (si YouVersionActive), spanishbible (si SpanishBibleActive)]`. El nuevo entra como `Source{Name: provider.NameSpanishBible, Provider: sb, Timeout: cfg.SpanishBibleTimeout, Supports: sb.Supports}`, con `CacheTTL` 0.
- **`cmd/api`.** El log de arranque añade `spanishBible` (`on`/`off`), `spanishBibleBaseUrl` y `spanishBibleTimeout`.
- **`docker-compose.yml`.**
  - Servicio `api`: `SPANISH_BIBLE_ENABLED: ${SPANISH_BIBLE_ENABLED:-true}`, `SPANISH_BIBLE_BASE_URL: ${SPANISH_BIBLE_BASE_URL:-https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev}` y `SPANISH_BIBLE_TIMEOUT: ${SPANISH_BIBLE_TIMEOUT:-10s}`.
  - Servicio `fakeprovider`: `FAKE_SB_DELAY: ${FAKE_SB_DELAY:-0s}`, `FAKE_SB_FAIL_STATUS: ${FAKE_SB_FAIL_STATUS:-}`, `FAKE_SB_CACHE_CONTROL: ${FAKE_SB_CACHE_CONTROL:-}` y `FAKE_SB_OTHER_TRANSLATION: ${FAKE_SB_OTHER_TRANSLATION:-false}`.
  - Sus comentarios: ya no es cierto que sin clave `nvi` dé el `502` documentado.
- **`fake.env`** (nuevo, versionado). Un comentario en español que diga para qué sirve, y estas cuatro líneas:

  ```
  BIBLE_API_BASE_URL=http://fakeprovider:8081
  FALLBACK_BASE_URL=http://fakeprovider:8081
  YOUVERSION_BASE_URL=http://fakeprovider:8081
  SPANISH_BIBLE_BASE_URL=http://fakeprovider:8081
  ```

  No lleva `YOUVERSION_APP_KEY`, así que YouVersion queda inactivo, como en un clon limpio; las demos de YouVersion la añaden en la línea de comandos (`YOUVERSION_APP_KEY=clave-de-prueba`). No contiene nada secreto, y `.gitignore` no lo excluye, porque sus patrones sólo abarcan nombres que empiezan por `.env`. `.dockerignore` lo añade junto a `docker-compose.yml`: la imagen no lo necesita.
- **`.env.example`.** Su comentario deja de decir que sin clave `nvi` responde `502`: sin clave, la NVI llega de API Biblia en español.

#### 14.4.7 Proveedor falso

`Options` gana `SBDelay time.Duration`, `SBFailStatus int`, `SBCacheControl string` y `SBOtherTranslation bool`. `ConfigFromEnv` lee `FAKE_SB_DELAY` (≥ 0), `FAKE_SB_FAIL_STATUS` (100–599), `FAKE_SB_CACHE_CONTROL` (cualquier texto, recortado) y `FAKE_SB_OTHER_TRANSLATION` (`strconv.ParseBool`).

Ruta nueva: `GET /api/books/{book}/verses/{range}`. Sigue este orden:
1. `SBDelay`, respetando la cancelación.
2. `SBFailStatus` → ese estado. Con `429` no envía `Retry-After`, porque no se ha visto que la API real lo haga.
3. Validación de la petición, con los estados de la API real:
   - `{book}` debe ser `spa-{traducción}:{OSIS}`. Una traducción que no sea `RVR1960`, `LBLA` o `NVI`, en la ruta o en `version`, o un código OSIS desconocido → `422`.
   - `version` ausente cuenta como `RVR1960`. Si no coincide con la traducción de la ruta → `404`.
   - `{range}` debe tener la forma `{capítulo}:{desde}-{hasta}`, con `desde ≤ hasta`; si no → `422`. La API real admite más formas, pero el cliente sólo usa ésta.
   - Un capítulo fuera del libro o un versículo fuera de 1–176 → `404`.
4. `200` con un array, un objeto por versículo. Para Juan 15:16 en la NVI:
   - `id`: `spa-NVI:John.15.16`; `chapterId`: `spa-NVI:John.15`; `reference`: `Juan 15:16`; `chapterNumber`: `15`; `verseNumber`: `16`.
   - `cleanText`: `"16[NVI] Juan 15:16 —  texto de prueba, API Biblia en español"`. Lleva el número pegado, como la real. Los dos espacios, que la real no tiene, están para que se note L5. Limpio queda `"[NVI] Juan 15:16 — texto de prueba, API Biblia en español"`.
   - `text`: `"<h2 class=\"ms\">Título de marcador</h2>"` en el primer versículo de la respuesta, y `""` en los demás.

Los errores llevan `Content-Type: application/problem+json` y un cuerpo como `{"title":"Not Found","status":404,"detail":"detalle de marcador"}`. Con `SBCacheControl` no vacío, cada `200` lleva esa cabecera `Cache-Control`. Con `SBOtherTranslation`, una petición válida de la NVI recibe el contenido de `RVR1960`: `id` y `chapterId` con `spa-RVR1960:` y textos `[RVR1960] …`. Las opciones `SB*` sólo afectan a esta ruta, y las de los otros proveedores no la afectan. Sigue prohibido el texto bíblico real. El log por petición de §12.4.7 sirve también para contar las de `/api/books/`.

#### 14.4.8 README (lo actualiza el Worker)

- **Primer párrafo.** `nvi` tiene un respaldo que no necesita clave.
- **«Aviso sobre el proveedor».**
  - Qué respaldo tiene cada versión, y los cuatro valores de `provider`.
  - Una viñeta nueva para la NVI sin clave, con enlace al proyecto y sus límites: es independiente, no indica con qué licencia sirve los textos, no garantiza el servicio y podría desaparecer o retirar la NVI. Si ocurre, `nvi` responde `502` con `details.fallback.provider: "spanish-bible-api"`.
  - YouVersion queda como la fuente oficial, opcional, con clave y licencia.
  - `attribution` acompaña a toda respuesta `nvi`, y el cliente debe mostrarla junto al texto.
  - Desaparece que, sin clave, `nvi` responda `502`.
- **«Ejecutar con Docker».**
  - El comentario del primer comando y el párrafo «Hoy (Bible API sin datos)…»: `nvi` responde `200` desde API Biblia en español.
  - Todas las demos, en bash y en PowerShell, con `docker compose --env-file fake.env --profile fake up --build`. Cada variante sólo añade sus propias variables. Se explica qué hace `fake.env` y por qué la clave del `.env` no entra en las demos.
  - Las de YouVersion (M-T-19…M-T-21) añaden `YOUVERSION_APP_KEY=clave-de-prueba`, y la de sus errores (M-T-20), además, `SPANISH_BIBLE_ENABLED=false`.
  - Variantes nuevas: sólo los respaldos oficiales (`SPANISH_BIBLE_ENABLED=false`), otra traducción y fallo del proveedor nuevo (M-T-27).
  - Las listas de `Remove-Item Env:` se acortan; la general añade `SPANISH_BIBLE_*` y `FAKE_SB_*`. El filtro de `docker compose config` añade `SPANISH_BIBLE_`.
- **«Ejecutar con Go».** `SPANISH_BIBLE_BASE_URL=http://localhost:8081` en los dos bloques. Aquí `fake.env` no sirve, porque usa el nombre del servicio de Compose.
- **«NVI con YouVersion (opcional)».**
  - Primer párrafo: ya no hace falta para tener la NVI; sirve para recibirla del canal de la editorial, con su propia atribución.
  - Pasos 2, 5 y 6: si YouVersion falla o no tiene clave, responde API Biblia en español.
  - Paso 7: el fallo de YouVersion se busca en el log de la API, en la línea `provider fallback failed` con `fallback=youversion`. Sólo llega a `details.fallback` con `SPANISH_BIBLE_ENABLED=false`.
- **Variables.** Las filas y la lista de validación del contrato §6, incluido el proveedor falso, que ahora emula a cuatro proveedores.
- **«Endpoints».** `attribution` en toda respuesta `nvi`; el ejemplo de `nvi`, servido por API Biblia en español; el orden de los respaldos de `nvi`; en «Texto», el número inicial y la limpieza de D35; en «Caché», la del proveedor nuevo; `details.fallback` describe el último respaldo que se intentó.
- **«Favoritos».** La lista de proveedores a los que nunca se llama. Quien muestre un favorito `nvi` debe mostrar también el crédito.
- **«Pruebas automáticas» y «Pruebas en vivo».** Los paquetes nuevos; LT-6 y LT-4 (act.); el presupuesto de D40, y que no necesitan clave.
- **Guía manual.** M-T-7 y M-T-14…M-T-23 según §14.6.4, y M-T-25…M-T-29.
- **«Estructura».** `internal/spanishbible`, `internal/upstream` y `fake.env`.

### 14.5 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`, después de las tareas 44–47 (§13.4). Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

48. `feat(bible): OSIS book codes and the NVI credit`: `Book.OSIS` en las 66 entradas (lista de §14.2), `BookByOSIS` y `Version.Credit`; U-BIB-6 y U-BIB-7.
49. `refactor(upstream): shared Cache-Control cache and Retry-After pause`: §14.4.4. `internal/youversion/cache.go` desaparece y los tests de `youversion` no se tocan; U-UP-1 y U-UP-2.
50. `feat(config): API Biblia en español settings`: variables, validación y `SpanishBibleActive`; U-CFG-1 (act.) y U-CFG-9.
51. `feat(fakeprovider): emulate API Biblia en español`: §14.4.7, `cmd/fakeprovider`, el servicio `fakeprovider` de compose y `fake.env`; U-FAKE-10…U-FAKE-12.
52. `feat(spanishbible): API Biblia en español client`: §14.4.5; U-SB-1…U-SB-13.
53. `feat(topics): try every fallback of a version and credit the NVI`: §14.4.3; U-SVC-23…U-SVC-26, y U-SVC-20, I-T-5 e I-T-33 (act.).
54. `feat(app): serve nvi through API Biblia en español`: el cableado en `app.NewTopicsService`, el log de arranque (con su test, `TestStartupAttrs`) y el servicio `api` de compose; I-T-42…I-T-49 e I-T-39 (act.).
55. `test(live): opt-in checks of API Biblia en español`: LT-6 y LT-4 (act.), según D40. Una ejecución a mano, **sin clave**.
56. `docs(readme): the NVI works without a key`: §14.4.8, `.env.example` y los comentarios de compose. Verificar M-T-7, M-T-14 y M-T-19…M-T-21 (act.) y M-T-25…M-T-29. M-T-22 y M-T-23 usan la clave real, así que se hacen sólo si el orquestador lo indica (§12.6.4).

`docs/topics/worker-notes.md`, en un commit `docs(topics)` aparte: el resultado de LT-6 y LT-4 (estados, latencias, cabeceras de caché y número de peticiones, sin texto) y cualquier desviación.

La especificación OpenAPI de la API muestra un correo personal: no se copia a ningún archivo.

### 14.6 Plan de pruebas

Convenciones de §12.6, con R1–R5. Los fixtures y el proveedor falso sólo llevan texto de marcador, y ningún test automático usa la URL real.

#### 14.6.1 Tests unitarios

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 (act.) | config | defaults sin env | además: `SpanishBibleEnabled = true`, `SpanishBibleBaseURL` = la base de §14.2, `SpanishBibleTimeout = 10s` (D45) y `SpanishBibleActive() == true` | AC1, AC5 |
| U-CFG-9 | config | `SPANISH_BIBLE_*` (tabla) | `SPANISH_BIBLE_ENABLED`: los casos de U-CFG-4. `SPANISH_BIBLE_BASE_URL`: válidas `https://example.invalid/dev/` (se recorta la `/` final y se conserva la ruta) y `http://fakeprovider:8081`; error con `ftp://x` y `example.invalid`. `SPANISH_BIBLE_TIMEOUT`: error con `0`, `-1s` y `abc`. Con `FALLBACK_ENABLED=false`, un valor inválido sigue dando error. `SpanishBibleActive()` es `true` sólo con los dos interruptores en `true` (los cuatro casos) | AC1, AC5 |
| U-BIB-6 | bible | códigos OSIS | los 66 son distintos y coinciden, en orden, con la lista de §14.2. Los 15 libros del catálogo: `genesis` `Gen`, `deuteronomio` `Deut`, `salmos` `Ps`, `eclesiastes` `Eccl`, `mateo` `Matt`, `lucas` `Luke`, `juan` `John`, `hechos` `Acts`, `romanos` `Rom`, `1-corintios` `1Cor`, `efesios` `Eph`, `colosenses` `Col`, `2-tesalonicenses` `2Thess`, `1-timoteo` `1Tim` y `1-pedro` `1Pet`. `BookByOSIS` ida y vuelta en los 66; `BookByOSIS("john")`, `BookByOSIS("JHN")` y `BookByOSIS("")` → `false` | AC1 |
| U-BIB-7 | bible | crédito | `NVI.Credit()` es exactamente la línea de D36, no contiene ninguna cifra y `provider.PlainText` la deja igual; `RV1960.Credit() == ""` | AC1 |
| U-UP-1 | upstream | `Lifetime` (tabla) | los casos de cabeceras de U-YV-8, con la vida exacta de cada uno | AC1 |
| U-UP-2 | upstream | `Cache`, `RetryAfter` y `Pause` | una entrada vale hasta 1 ns antes de vencer, y al vencer ya no; URL distintas son entradas distintas; 20 goroutines con `-race`. `RetryAfter`: los valores de U-YV-6. `Extend` nunca acorta una pausa | AC1, AC3 |
| U-YV-1…U-YV-10 | youversion | — | pasan **sin tocarlos** tras la tarea 49 | AC1, AC3 |
| U-SB-1 | spanishbible | petición | con una base que termina en `/dev`: `1-corintios` 11:23-26 → un `GET` a `/dev/api/books/spa-NVI:1Cor/verses/11:23-26`, con la consulta exactamente `version=NVI`; `juan` 15:16 → `/dev/api/books/spa-NVI:John/verses/15:15-16` (D43), y sólo vuelve el 16. Las cabeceras de §14.4.5, sin `X-YVP-App-Key` y sin cuerpo | AC1 |
| U-SB-2 | spanishbible | respuesta válida | un array desordenado (26, 24, 23, 25) → 23..26 en orden y con el texto limpio. Un `reference` con otro nombre de libro, un `text` con `<h2>` o vacío y los campos desconocidos no influyen ni aparecen en el resultado | AC1 |
| U-SB-3 | spanishbible | otra traducción u otro pasaje (tabla) | `invalid_payload` si el `id` es `spa-RVR1960:John.15.16`, `spa-LBLA:John.15.16`, `spa-nvi:John.15.16`, `John.15.16`, `spa-NVI:1John.15.16`, `spa-NVI:John.14.16` o `spa-NVI:John.15.17` cuando se pidió Juan 15:16; si `chapterNumber` o `verseNumber` no coinciden con un `id` correcto; y si en un rango falla uno solo | AC1, AC3 |
| U-SB-4 | spanishbible | rango exacto (T-01, tabla) | para 23-26: falta el primero, el último o uno de en medio, sobra uno o se repite uno; para 16: `[]` y los versículos 16 y 17 → `invalid_payload` | AC1, AC3 |
| U-SB-5 | spanishbible | número inicial (D35 y D44, tabla; más casos en §15.6) | para el versículo 16 → `"Texto A"`: `"16Texto A"`, `"16 Texto A"`, `" 16Texto A "` y `"Texto A"`. Se conservan los signos: `"16¿Texto A?"` → `"¿Texto A?"` y `"16—Texto A"` → `"—Texto A"`. `invalid_payload`: `"17Texto A"`, `"1Texto A"`, `"161Texto A"`, `"016Texto A"`, `"16-17Texto A"`, `"16–17Texto A"` y `"16"` | AC1, AC3 |
| U-SB-6 | spanishbible | limpieza y textos repetidos (tabla) | `"16Texto A,  texto B\n"` → `"Texto A, texto B"`. `invalid_payload`: `"16Texto <i>A</i>"`, `"16Texto A &amp; B"`, y un rango en el que dos versículos traen el mismo texto, con el número pegado o sin él | AC1, AC3 |
| U-SB-7 | spanishbible | forma inválida (tabla) | cuerpo vacío, `null`, `{}`, `"texto"`, `[null]`, `[1]` o JSON roto; falta uno de los cuatro campos o es `null`; `cleanText` numérico; `verseNumber` como cadena; un `204` → `invalid_payload` | AC3 |
| U-SB-8 | spanishbible | estados (tabla) | `400`, `404`, `422`, `429`, `500` y `503` → `upstream_status` con su estado, tras exactamente una petición. `302` hacia otro servidor → `upstream_status` 302, y ese servidor recibe 0 peticiones | AC3 |
| U-SB-9 | spanishbible | `429` y pausa (reloj falso) | `Retry-After: 30` → `RetryAfter` de 30 s. Antes de los 30 s, el mismo error con lo que queda y 0 peticiones, pero lo que está en la caché se sirve; a los 30 s, se envía. Sin `Retry-After` → sin pausa: la llamada siguiente envía | AC3 |
| U-SB-10 | spanishbible | red y plazo | conexión cortada y conexión rechazada → `network` (R5). Servidor que bloquea, con un ctx de 50 ms → `timeout` en < 2 s (R2). Con los 4 turnos ocupados, otra llamada con un ctx de 50 ms → `timeout`, sin enviar nada | AC3 |
| U-SB-11 | spanishbible | caché (reloj falso) | con `public, max-age=14400` y `Age: 400`, la misma referencia no se vuelve a pedir hasta los 14 000 s, y entonces sí; otra referencia es otra entrada. No se guarda nada sin `Cache-Control`, ni un `500`, ni un `200` inválido. Cambiar la lista devuelta no altera el siguiente acierto | AC1, AC5 |
| U-SB-12 | spanishbible | turnos | 8 llamadas a la vez con referencias distintas: el servidor nunca ve más de 4 en curso, y las 8 terminan bien (R1). Una llamada que esperaba turno para una referencia que otra acaba de guardar no envía nada | AC1 |
| U-SB-13 | spanishbible | versiones y errores | `Supports(nvi) == true` y `Supports(rv1960) == false`; `Passage` con `rv1960` → `ErrUnsupportedVersion` y 0 peticiones. En los casos de U-SB-3…U-SB-10, `err.Error()` no contiene `Texto` ni la cadena testigo del cuerpo, y `errors.As` da un `*provider.Error` con `Provider == "spanish-bible-api"` | AC1, AC3 |
| U-SVC-20 (act.) | topics | atribución | con el principal sano y `nvi`, `Attribution` pasa a ser `bible.NVI.Credit()`; los demás casos no cambian | AC1 |
| U-SVC-23 | topics | todos los respaldos de la versión | respaldos `[A (sólo rv1960), B (sólo nvi), C (sólo nvi)]`, con el principal fallando. `nvi` con B sano → `Provider == B` y 0 llamadas a C. `nvi` con B fallando (tabla: `upstream_status` 403, `invalid_payload`, `network` y `timeout`) → C recibe todas las referencias y `Provider == C`, sin ningún texto de B. `rv1960` → sólo A | AC1, AC3 |
| U-SVC-24 | topics | fallan todos | B con `upstream_status` 403 y C con `upstream_status` 503 → el error del principal con `fallback == {provider: C, reason: "upstream_status", upstreamStatus: 503}`. El log lleva una línea `provider fallback failed` por respaldo, con su `fallback` y su `fallbackKind` | AC3, AC5 |
| U-SVC-25 | topics | plazos y cancelación | B bloquea hasta su plazo (50 ms) y C responde: el *deadline* de C se cuenta desde su propio intento, como en U-SVC-12. Si la petición entrante se cancela durante B → 0 llamadas a C | AC3 |
| U-SVC-26 | topics | crédito (D36) | `nvi` → `bible.NVI.Credit()` con el principal sano y con un respaldo sin `Attributor`; con un `Attributor`, la suya. `rv1960` → vacía con el principal, con el respaldo y con un acierto de su caché | AC1 |
| U-FAKE-10 | fakeprovider | ruta de API Biblia en español | `spa-NVI:John`, `15:16-16` y `version=NVI` → `200` con la forma de §14.4.7; `11:23-26` → 4 objetos, con el título sólo en el primero. `404`: sin `version`, `version=RVR1960` con un `id` de la NVI, `22:1-1` de Juan y `15:177-177`. `422`: `version=XXX`, `spa-XXX:John`, `spa-NVI:Xxx`, `15:16`, `15` y `15:17-16`. Los errores, con `application/problem+json` | AC1, AC3 |
| U-FAKE-11 | fakeprovider | opciones | `SBFailStatus` (con `429`, sin `Retry-After`); `SBDelay` respeta la cancelación; `SBCacheControl` sólo va en los `200`; `SBOtherTranslation` → `id` y textos de `RVR1960`. Sólo afectan a `/api/books/`, y las opciones de los otros proveedores no la afectan | AC3 |
| U-FAKE-12 | fakeprovider | `ConfigFromEnv` | `FAKE_SB_DELAY` (`-1s` → error), `FAKE_SB_FAIL_STATUS` (`99`, `600` y `abc` → error), `FAKE_SB_CACHE_CONTROL` (se recorta) y `FAKE_SB_OTHER_TRANSLATION` (`true`; `si` → error) | AC5 |

#### 14.6.2 Tests de integración

El helper recibe además la configuración del proveedor nuevo, **inactivo por defecto**. Así, los tests existentes conservan sus expectativas, I-T-22 e I-T-41 incluidos. Si un test lo activa, usa como URL el mismo proveedor falso y un plazo de 5 s. El contador distingue también `/api/books/`. Salvo en I-T-5 e I-T-33, `Empty=true`.

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-42 | **El objetivo:** YouVersion sin clave y el proveedor nuevo activo; los 5 temas con `nvi` | 200, `"provider":"spanish-bible-api"`, `attribution` = la línea de D36, `version:"nvi"` y las mismas tuplas que I-T-3. Cada `text` = `"[NVI] {Libro} {c}:{v} — texto de prueba, API Biblia en español"`: sin número inicial, sin el título y sin dobles espacios. Por tema, una petición a `/api/books/` por referencia, todas con `version=NVI`, y 0 a `/get-verses/` y a `/v1/` | AC1 |
| I-T-43 | Los dos respaldos de `nvi` activos (tabla) | YouVersion sano → `"provider":"youversion"`, con su atribución, y 0 peticiones a `/api/books/`. YouVersion con `403` (el caso del usuario), `401`, `429` o `500`, o con `FAKE_YV_DELAY=10s` y `YOUVERSION_TIMEOUT=50ms` → 200 con `"provider":"spanish-bible-api"` y la línea de D36. Con `403`, exactamente 1 petición a `/v1/` por petición | AC1, AC3 |
| I-T-44 | Fallan los dos: `FAKE_YV_FAIL_STATUS=403` y `FAKE_SB_FAIL_STATUS=503` | 502, `reason:"invalid_payload"` y `details.fallback == {"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":503}`. Nada de YouVersion en la respuesta; en el log, una línea por respaldo | AC3 |
| I-T-45 | Nunca otra traducción ni un aviso (tabla): `SBOtherTranslation`, y servidores ad hoc que ponen el mismo aviso en todos los versículos, que omiten el último de cada rango o que pegan el número del versículo siguiente | los 5 temas → 502 con `fallback.reason:"invalid_payload"`, nunca 200. Ningún cuerpo contiene `RVR1960` ni el aviso | AC1, AC3 |
| I-T-46 | La API corrige el fallo: un servidor ad hoc responde como el falso, pero sin el número pegado | los 5 temas → 200, con los mismos cuerpos que en I-T-42 | AC1 |
| I-T-47 | Estados, plazo y red, con YouVersion inactivo (tabla) | `FAKE_SB_FAIL_STATUS` `404`, `422`, `429`, `500` y `503` → 502 con `fallback == {"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":N}`, sin `retryAfter`, y como mucho una petición por referencia: ningún reintento. Servidor ad hoc con `429` y `Retry-After: 30` → `1 ≤ retryAfter ≤ 30`, y la petición siguiente da el mismo error sin enviar nada. `FAKE_SB_DELAY=10s` y `SPANISH_BIBLE_TIMEOUT=50ms` → `fallback == {"provider":"spanish-bible-api","reason":"timeout","timeout":"50ms"}`, en < 2 s (R2). Conexión cortada (R5) → `network` | AC3 |
| I-T-48 | Caché: `SBCacheControl="public, max-age=14400"`; los 5 temas con `nvi`, dos pasadas | 20 peticiones a `/api/books/` en la primera y 0 en la segunda, con los mismos cuerpos; `/api/read/` se pide en las dos. Sin la cabecera, 20 en cada pasada | AC1, AC5 |
| I-T-49 | Interruptores y alcance (tabla) | `nvi` con `FALLBACK_ENABLED=false` → 502 sin `details.fallback` y 0 peticiones a los tres respaldos. `nvi` con `SPANISH_BIBLE_ENABLED=false` y sin clave → 502 con `{"provider":"bolls.life","reason":"unsupported_version"}`. `rv1960` → `"provider":"bolls.life"`, sin la clave `attribution`; si bolls.life falla, 502. En los dos casos de `rv1960`, 0 peticiones a `/api/books/` | AC1, AC3 |
| I-T-5 e I-T-33 (act.) | `nvi` con Bible API sano | `"provider":"bible-api"`, seguido de `attribution` = la línea de D36; 0 peticiones a los respaldos. `rv1960` sigue sin la clave `attribution` | AC1 |
| I-T-39 (act.) | La clave de YouVersion | además: con YouVersion en `403` y el proveedor nuevo activo, ninguna petición a `/api/books/` lleva `X-YVP-App-Key` ni el canario | AC5 |
| I-T-17 (act.) | — | las respuestas de error de I-T-44, I-T-45, I-T-47 e I-T-49 también validan contra el esquema del sobre | AC3, AC5 |

#### 14.6.3 Pruebas en vivo

| ID | Archivo | Verifica | AC |
|---|---|---|---|
| LT-6 | `internal/spanishbible/live_test.go`, `TestLiveSpanishBible` | 3 peticiones, separadas por 1 s: `juan` 15:16 y `salmos` 42:1-2 en la NVI, y `juan` 15:16 en RVR1960 con la función interna. El rango es exacto y los textos están limpios (L5–L7) y sin cifra inicial. Los dos textos de Juan 15:16 son **distintos**; si fueran iguales, la API estaría sirviendo otra traducción como NVI. Anota el estado, la latencia, `Cache-Control`, `Age` y si el número sigue pegado | AC1 |
| LT-4 (act.) | `internal/app/live_test.go` | Los 5 temas con `nvi` → 200, con `attribution` no vacía, las tuplas del catálogo (§4.2) y textos limpios que no empiezan con una cifra. Anota qué proveedor respondió: `spanish-bible-api`; `youversion`, con clave y licencia; o `bible-api`, si recupera sus datos. Un error de YouVersion ya no salta la prueba, porque responde el respaldo siguiente. Con un `502`: `429`, `5xx`, `network` o `timeout` en `details.fallback` → `t.Skip`; cualquier otro → fallo | AC1, AC3 |

Presupuesto: 3 + 20 = **23 peticiones** a esta API como mucho (D40). LT-5 no cambia: sin clave se salta. El comando general de §11.5.3 las incluye; para ejecutar sólo éstas, sin clave:

```sh
go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd' -count=1 -p 1 -v ./internal/spanishbible ./internal/app
```

#### 14.6.4 Pruebas manuales

**Todas las demos con el proveedor falso** (las de §7.3 y M-T-14…M-T-21) pasan a `docker compose --env-file fake.env --profile fake up --build`. Las variables de cada fila se ponen delante, ya sin las URLs. La clave de marcador sólo hace falta en M-T-19…M-T-21 y en M-T-26.

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-7 (act.) | En un **clon limpio**, sin `.env` ni variables de proveedor: `docker compose up --build`, y los 5 temas, sin `version` y con `?version=nvi` | `nvi` → 200, `"provider":"spanish-bible-api"`, la `attribution` de D36 y 5, 6, 5, 11 y 6 versículos con texto real, limpio y sin número inicial, que no se copia a ningún sitio. `rv1960`, como en §11.5.4. En el log de arranque, `spanishBible=on` y `youversion=off` | AC1, AC5 |
| M-T-19 y M-T-21 (act.) | La demo con `FAKE_PROVIDER_EMPTY=true YOUVERSION_APP_KEY=clave-de-prueba` y, en M-T-21, `FAKE_YV_CACHE_CONTROL="public, max-age=60"` | como en §12.6.4 | AC1, AC5 |
| M-T-20 (act.) | M-T-19 con `SPANISH_BIBLE_ENABLED=false` y `FAKE_YV_FAIL_STATUS=403` (después, `401` y `429`) | como en §12.6.4. Sin `SPANISH_BIBLE_ENABLED=false` respondería el respaldo siguiente (M-T-26) | AC3 |
| M-T-22 (act.) | `docker compose up --build` con la clave en `.env`; los 5 temas con `nvi` | Con la licencia aceptada, 200 de `youversion`. Sin ella (el caso de hoy), 200 de `spanish-bible-api`; en `docker compose logs api`, `provider fallback failed` con `fallback=youversion` y el estado 403 | AC1, AC3 |
| M-T-23 (act.) | como en §12.6.4 | Primera parte: 200 de `spanish-bible-api`, y `youversion=off` con `youversionOff=disabled`. La segunda no cambia: `0` | AC1, AC5 |
| M-T-25 | `FAKE_PROVIDER_EMPTY=true docker compose --env-file fake.env --profile fake up --build` y `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | 200, `"provider":"spanish-bible-api"`, la `attribution` de D36 y 11 versículos `[NVI] … — texto de prueba, API Biblia en español`, sin red | AC1, AC5 |
| M-T-26 | M-T-25 con `YOUVERSION_APP_KEY=clave-de-prueba FAKE_YV_FAIL_STATUS=403` (una clave sin licencia) | la misma respuesta que M-T-25. En `docker compose logs api`, `provider fallback failed` con `fallback=youversion` y, después, `provider fallback used` con `fallback=spanish-bible-api` | AC1, AC3 |
| M-T-27 | M-T-25 con `FAKE_SB_OTHER_TRANSLATION=true`; después, con `FAKE_SB_FAIL_STATUS=503` | 502 con `details.fallback` de `spanish-bible-api`: primero `reason:"invalid_payload"`; después, `upstream_status` con 503 | AC1, AC3 |
| M-T-28 | M-T-25 con `FAKE_SB_CACHE_CONTROL="public, max-age=60"`: pedir `soul` con `nvi` dos veces y contar las líneas con `/api/books/` en `docker compose logs fakeprovider` | 4 líneas, no 8 | AC1, AC5 |
| M-T-29 | Con los proveedores reales, una petición `nvi` en cada caso: `FALLBACK_ENABLED=false docker compose up --build`; después, `SPANISH_BIBLE_ENABLED=false YOUVERSION_ENABLED=false docker compose up --build` | Primero, 502 sin `details.fallback`. Después, 502 con `{"provider":"bolls.life","reason":"unsupported_version"}`. En los dos, `spanishBible=off` en el log de arranque | AC3, AC5 |

#### 14.6.5 Comprobaciones en vivo del orquestador

Al terminar la tarea 60 (§15.5), con otro nombre de proyecto (`docker compose -p …`) y otros puertos, para no tocar la copia que el usuario tiene en marcha (Y-D4 de `worker-notes.md`). Para comprobarlas basta con mirar `provider` y `attribution` y contar versículos: ningún texto real se copia a ningún sitio.

1. **El objetivo:** M-T-7 (act.) en un clon limpio, en una carpeta nueva y sin `.env`.
2. **El caso del usuario:** M-T-22 (act.) con su `.env`. Mientras la licencia no esté aceptada, `nvi` → 200 de `spanish-bible-api`, con el `403` de YouVersion sólo en el log. La clave, en ningún sitio (segunda parte de M-T-23).
3. **Los interruptores:** M-T-29.
4. **LT-6 y LT-4**, con el comando de §14.6.3 y sin clave: las dos pasan.

### 14.7 Definición de terminado (adicional)

Las listas de §8, §10.8, §11.6, §12.7 y §13.6 siguen valiendo, salvo lo que cambia §14. Además:

- [ ] En un clon limpio, `docker compose up` sirve la NVI real en los cinco temas, sin clave ni configuración (M-T-7).
- [ ] `nvi` prueba YouVersion, si está activo, y después API Biblia en español. Ningún fallo del primero impide el segundo (I-T-43), y `details.fallback` describe el último que se intentó (I-T-44).
- [ ] Ningún `200` de `nvi` trae otra traducción, otro versículo, un aviso repetido, el número pegado ni marcado (U-SB-3…U-SB-6, U-SB-14, I-T-45, I-T-50).
- [ ] La NVI sigue funcionando si la API deja de pegar el número (U-SB-5, I-T-46).
- [ ] `attribution` está en toda respuesta `nvi` y en ninguna `rv1960` (U-SVC-26, I-T-5, I-T-33, I-T-49).
- [ ] Una petición por referencia, como mucho 4 a la vez, caché según `Cache-Control` y ningún reintento (U-SB-8, U-SB-11, U-SB-12, I-T-48).
- [ ] `FALLBACK_ENABLED=false` apaga todos los respaldos, y `rv1960` sigue teniendo sólo a bolls.life (I-T-49).
- [ ] `youversion` usa `internal/upstream` y sus tests no han cambiado.
- [ ] El proveedor falso emula la API nueva con texto de marcador; las demos usan `fake.env` y no leen el `.env`.
- [ ] LT-6 y LT-4 (act.) ejecutadas sin clave, con el resultado en `worker-notes.md`, sin texto.
- [ ] Ni el README, ni `.env.example`, ni compose dicen que la NVI necesite una clave, y el README explica los límites de API Biblia en español.
- [ ] `go test -race ./...` y `go vet -tags live ./...` en verde.
- [ ] Ningún archivo, test ni log contiene texto bíblico real, la clave ni el correo que muestra la especificación de la API.

## 15. Cambios tras la revisión (1c5d4d0)

Revisión: [`review.md`](review.md) §10, primera fase, con veredicto parcial «Aprobado con observaciones» y sin bloqueantes: T-15 (no bloqueante), T-16 y T-17 (sugerencias), y una observación sobre el plazo. Como en §9, §11 y §13, también se corrigen. Contrato: §2.3, §5, §6 y §9. Donde §15 difiera de §14, manda §15.

| # | Origen | Decisión | Dónde |
|---|---|---|---|
| D43 | T-15 | Una referencia de un solo versículo se pide junto con un vecino. Se validan los dos y se devuelve sólo el de la referencia. | §15.1, tarea 57; contrato §2.3 |
| D44 | T-16 | Quitado el número del versículo, cualquier cifra antes de la primera letra → `invalid_payload`. | §15.2, tarea 58; contrato §2.3 y §5 |
| — | T-17 | Un caso de prueba para cada rama sin test. El código no cambia. | §15.6, tarea 59 |
| D45 | Observación (revisión §10.7) | `SPANISH_BIBLE_TIMEOUT` vale `10s` por defecto, en lugar de `5s`. | §15.3, tarea 60; contrato §2.3, §5 y §6 |

### 15.1 T-15: ningún versículo se pide solo (D43)

**Causa** (revisión §10.6). La regla del texto repetido (D34) compara los versículos de una misma respuesta, y una referencia de un solo versículo no tiene con qué compararse. D34 contaba con que el rango de cada tema también fallaría. Pero ese rango puede salir de una caché, la nuestra o la de la CDN, cuando los versículos sueltos ya traen un aviso. Entonces `soul`, `election`, `baptism` y `clothing` responden `200` con el aviso como texto, durante 4 h como mucho.

**Decisión.** Si la referencia tiene un solo versículo, `Passage` pide dos, los valida con todas las reglas de D34 y D35, y devuelve sólo el de la referencia. Sigue siendo una petición por referencia.

| Versículo de la referencia | Rango que se envía | Por qué |
|---|---|---|
| Cualquiera menos el 1, también el último del capítulo | Con el anterior: `15:15-16` para 15:16 | El anterior existe siempre. El siguiente, no, y la API responde `404` si falta un versículo del rango. |
| El 1 | Con el siguiente: `1-2` | El 2 existe siempre: el capítulo más corto, Salmos 117, tiene dos versículos. |

**Si la NVI omite el vecino o lo une con otro,** la referencia falla: `invalid_payload`, o `upstream_status` si la API responde `404`. Es preferible un `502` a un texto sin comprobar. Hoy no pasa: el 2026-12-20, el orquestador pidió en vivo las 10 referencias de un solo versículo junto con el anterior, y las 10 llegaron exactas, limpias y con dos textos distintos. Si cambia el catálogo, LT-4 lo mostrará, y el remedio será elegir otra referencia.

Detalles:
- El rango se amplía en `Passage`, no en la función interna `passage`. Así, LT-6 sigue comparando Juan 15:16 con RVR1960. Un rango no válido sigue siendo un error sin peticiones.
- La caché guarda los dos versículos. Como un aviso ya no puede entrar en ella, la NVI vuelve en cuanto la API la repone.
- En los logs, `fallbackRef` sigue nombrando el rango enviado (Y-D22 de `worker-notes.md`): `spa-NVI:John 15:15-16`.
- **Límite:** un aviso distinto en cada versículo no se detecta, porque nada lo distingue de un texto real.

Descartadas:
- **Comparar los textos de todo el tema.** No ve el aviso si sólo ha caducado un versículo suelto.
- **No guardar los versículos sueltos.** La CDN los mezclaría igual, y habría más peticiones.
- **Pedir el vecino aparte.** Son más peticiones, y cada respuesta podría salir de una caché distinta: el mismo problema.

### 15.2 T-16: ninguna otra cifra antes del texto (D44)

**Causa** (revisión §10.6). D35 sólo rechazaba un segundo número unido con `-` o `–`. Con cualquier otra forma, `16 17Texto` salía como `17Texto`.

**Decisión.** La regla de D35 queda en tres pasos:
1. Se recortan los extremos. Si el texto empieza con el número del versículo, se quita. Cuentan todas las cifras del principio (`^[0-9]+`): `161Texto` no empieza con el 16.
2. Si queda alguna cifra (`\p{N}`) antes de la primera letra (`\p{L}`) → `invalid_payload`.
3. L5–L7, sin cambios.

| En el versículo 16 | Antes | Ahora |
|---|---|---|
| `16Texto`, `Texto`, `16¿Texto?`, `16—Texto`, `16Texto 17` | válido | válido |
| `17Texto`, `161Texto`, `16-17Texto` | `invalid_payload` | `invalid_payload` |
| `16 17Texto`, `16, 17Texto`, `16—17Texto`, `[16] Texto`, `¹⁶Texto`, `１７Texto` | válido, con un número delante | `invalid_payload` |
| `16. Texto`, `16 y 17Texto` | válido, con restos | igual |

La última fila se acepta a propósito: un signo suelto no es el texto de otro versículo, y una cifra detrás de una letra puede ser del propio texto.

La parte `([-–][0-9]+)?` de la expresión anterior sobra. Con 3,3 millones de casos de marcador, esta regla da lo mismo que la corrección que probó la revisión, y no acepta nada de lo que hoy se rechaza.

### 15.3 Plazo de 10 s por defecto (D45)

**Causa** (revisión §10.7). Los cinco temas a la vez, sin nada guardado, son 20 peticiones en 5 tandas de 4, y esperar turno cuenta dentro del plazo. A 1,6 s por petición, la más lenta medida, la última tanda termina a los 8 s. En la simulación de la revisión, con 5 s de plazo falló una de cada cuatro respuestas; con 8 s y con 10 s, ninguna.

**Decisión.** `10s`, que deja margen sobre esos 8 s. El peor caso de `nvi` pasa a 15 s, y a 20 s con YouVersion activo. No cambian:
- **Las 4 peticiones a la vez** (D38), que protegen a un proyecto pequeño.
- **El servidor,** que no tiene `WriteTimeout`: nada corta antes una respuesta lenta.
- **Los 10 s que el servicio espera al apagarse.** Una petición que tarde más puede cortarse en ese momento, como ya pasaba con YouVersion activo.

Descartada: dejar `5s` y avisar en el README. Fallaría justo el primer uso de un cliente que muestre los cinco temas al abrirse.

### 15.4 Dónde aparece `15:16-16`

| Archivo | Cambio |
|---|---|
| `internal/spanishbible/client.go` | El ejemplo del comentario de `fail` pasa a `15:15-16`. |
| `internal/spanishbible/client_test.go` | U-SB-1 espera `15:15-16`. También cambian los cuerpos fijos de Juan 15:16, aquí y en `load_test.go` (§15.6). |
| `docs/topics/worker-notes.md`, Y-D22 | El ejemplo pasa a `15:15-16`. |
| `internal/fakeprovider/spanishbible_test.go` (U-FAKE-10) | Ninguno. Para la API, y para la falsa, un solo versículo sigue siendo una petición válida. El proveedor falso tampoco cambia. |
| README | No aparece. Cambia por otros motivos (§15.5). |

### 15.5 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent`, que citan el ID del hallazgo (`AGENTS.md`). Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde y sin red.

57. `fix(spanishbible): ask for two verses when a reference has one (T-15)`:
    - `client.go`: `Passage`, su comentario y el ejemplo de `fail` (§15.1).
    - Tests: U-SB-14, I-T-50 y los cuerpos fijos de Juan 15:16.
    - README, «API Biblia en español»: un solo versículo se pide junto con un vecino. El aviso que se detecta es «el mismo aviso en todos los versículos», no cualquiera.
58. `fix(spanishbible): no other number before the text (T-16)`:
    - `client.go`: `leadingNumber`, `cleanText` y sus comentarios (§15.2); U-SB-5 (act.).
    - README, «Texto»: la regla, como en el contrato §2.3.
59. `fix(test): cache before turns, pauses only on 429 and the body limit (T-17)`: U-SB-7, U-SB-9 y U-SB-12 (act.).
60. `fix(config): 10 s for API Biblia en español by default`:
    - `DefaultSpanishBibleTimeout` y `docker-compose.yml`; U-CFG-1 y `TestStartupAttrs` (act.).
    - README: la fila de `SPANISH_BIBLE_TIMEOUT`, con el peor caso de 15 s.
    - Aceptación: `docker compose --env-file fake.env config` muestra `SPANISH_BIBLE_TIMEOUT: 10s`. Con `--env-file` no se lee el `.env`.

**Mutaciones,** en una copia y de una en una. Cada una debe hacer fallar algún test:
- tarea 57: pedir otra vez un solo versículo;
- tarea 58: quitar el paso 2 de §15.2;
- tarea 59: los tres cambios que describe T-17 (revisión §10.6).

**Después de la tarea 60,** LT-6 y LT-4 otra vez, sin clave y en una sola ejecución, con el comando de §14.6.3. Son 23 peticiones, dentro de las 25 de D40.

`docs/topics/worker-notes.md`, en un commit `docs(topics)` aparte: el resultado de las mutaciones y de las pruebas en vivo, sin texto, y el ejemplo de Y-D22. Si cambian, también los resultados en vivo del README.

### 15.6 Plan de pruebas

Convenciones de §12.6, con R1–R5. LT-4, LT-6 y las pruebas manuales de §14.6.4 no cambian, y las manuales no hace falta repetirlas: LT-4 recorre lo mismo con la API real.

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-SB-14 | spanishbible | un solo versículo (D43) | `juan` 15:16 → una petición, `15:15-16`, y sólo el versículo 16. `juan` 15:1 → `15:1-2`, y sólo el 1. Un rango se pide tal cual. Si el vecino falta, trae el mismo texto o incumple otra regla de D34 o D35 → `invalid_payload`. Con `Cache-Control`, la segunda llamada devuelve lo mismo sin enviar nada. `15:0-0` → error sin peticiones | AC1, AC3 |
| U-SB-1…U-SB-7 y U-SB-11 (act.) | spanishbible | cuerpos fijos de Juan 15:16 | Llevan los versículos 15 y 16, y lo que se prueba va en el 16. **Los casos de `invalid_payload` de U-SB-3, U-SB-5, U-SB-6 y U-SB-7 no avisan si falta el 15:** seguirían pasando, pero por el número de elementos y sin probar lo suyo. U-SB-4 gana la respuesta que sólo trae el 16 | AC1, AC3 |
| U-SB-5 (act.) | spanishbible | número inicial (D44) | además, todos los ejemplos de la tabla de §15.2 | AC1, AC3 |
| U-SB-7 (act.) | spanishbible | límite del cuerpo (T-17) | 1 MiB de espacios y, detrás, una respuesta válida → `invalid_payload`, porque sólo se lee el primer MiB | AC3 |
| U-SB-9 (act.) | spanishbible | la pausa es sólo del `429` (T-17) | `503` con `Retry-After: 30` → `upstream_status` 503 sin `RetryAfter`, y la llamada siguiente se envía | AC3 |
| U-SB-12 (act.) | spanishbible | la caché va antes que el turno (T-17) | con los 4 turnos ocupados, una referencia ya guardada se sirve sin esperar ni enviar nada (R3) | AC1 |
| U-CFG-1 (act.) | config | defaults sin env | `SpanishBibleTimeout = 10s`; en `cmd/api`, `TestStartupAttrs` espera `spanishBibleTimeout=10s` | AC5 |

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-T-50 | Un aviso con los rangos aún en caché (T-15). Un servidor ad hoc responde bien a las 10 referencias del catálogo que son rangos, y en cualquier otra petición pone el mismo aviso en todos los versículos. Siempre con `Cache-Control: public, max-age=14400` | `soul`, `election`, `baptism` y `clothing` → 502 con `fallback.reason:"invalid_payload"`; `holy-supper` → 200. Ningún cuerpo contiene el aviso. Cuando el servidor responde bien a todo, los cuatro → 200 en la petición siguiente | AC1, AC3 |

En I-T-50, los rangos se reconocen por su referencia, no por su longitud: `15:15-16` también son dos versículos, y el servidor nunca llegaría a enviar el aviso.

### 15.7 Definición de terminado (adicional)

La lista de §14.7 sigue valiendo. Además:

- [ ] El servicio nunca pide un solo versículo. Con los rangos aún en caché, un aviso da `502` y no se guarda (U-SB-14, I-T-50).
- [ ] Ninguna cifra queda antes de la primera letra de un texto de API Biblia en español (U-SB-5).
- [ ] Las mutaciones de §15.5 hacen fallar algún test, también las tres de T-17.
- [ ] `SPANISH_BIBLE_TIMEOUT` vale `10s` por defecto en `config`, compose, el contrato y el README.
- [ ] LT-6 y LT-4 pasan después de la tarea 60, sin clave y con 25 peticiones como mucho.
- [ ] `go test -race ./...` y `go vet -tags live ./...` en verde.
- [ ] Ningún archivo, test ni log contiene texto bíblico real ni claves.

## 16. Retirada de YouVersion (2026-12-22)

Origen: [`docs/challenge.md`](../challenge.md), sección «Actualización del entorno (2026-12-22)» (commit `5d35a07`). YouVersion nunca sirvió la NVI al usuario, que no aceptó la licencia de Biblica: cada petición `nvi` hacía antes una petición a YouVersion, que siempre fallaba con `403`. El usuario pidió quitar todo lo que no funcionó, y su clave ya está borrada. Contrato: §1, §2, §2.3 (sale la subsección de YouVersion), §5, §6, §8 y §9.

**Objetivo:** el producto no conserva ningún rastro de YouVersion: ni código, ni configuración, ni variables de compose, ni rutas del proveedor falso, ni tests, ni pruebas en vivo, ni secciones del README, ni valor de `provider`. Todo lo demás se comporta como hoy sin clave:
- `rv1960`: Bible API y, si falla, bolls.life.
- `nvi`: Bible API y, si falla, API Biblia en español, con el crédito de D36.
- Los favoritos no cambian.
- No hace falta ninguna clave ni ningún `.env`.

Donde §16 difiera de §3–§15, manda §16. §12 y §13 quedan como historial y no se reescriben, igual que [`review.md`](review.md) §9, `worker-notes.md`, `docs/challenge.md` y `AGENTS.md`. El código de YouVersion sigue en el historial de Git (filas 26–32 de `AGENTS.md`).

Criterios cubiertos:
- **AC1:** los cinco temas en las dos versiones, como hoy.
- **AC3:** `details.fallback` sin las filas de YouVersion.
- **AC5:** contrato, README, Docker y configuración coherentes, sin ninguna clave.

### 16.1 Qué sale y qué se queda

| # | Pieza | Decisión y motivo |
|---|---|---|
| D46 | `internal/youversion`, con su uso de la caché, `observe_test.go` y LT-5 | Sale entero. Sólo lo importa `internal/app/providers.go`. La caché y la pausa que usaba son de `internal/upstream`, que se queda (D52). |
| D47 | `internal/secret` | Sale entero, con U-SEC-1. Sólo lo usan la clave en `config`, el cliente `youversion` y el canario de `internal/app/topics_integration_test.go`. Ningún otro valor del servicio es secreto. |
| D48 | En `config`: las cinco `YOUVERSION_*` con sus defectos, `YouVersionActive`, `YouVersionOffReason`, `YouVersionBibleIDs`, `appKey`, `bibleID`, `errAppKey` y `youVersionBaseURL` con `localHost` y `plainName` (T-14) | Salen. `localHost` sólo existía para que la clave no viajara sin cifrar. Las otras URLs base mantienen su validación (contrato §6), que admite `http`. |
| D49 | Un operador que siga definiendo una `YOUVERSION_*` | Se ignora, sin error ni aviso, como cualquier variable que no esté en el contrato §6: `config` sólo lee las de §6 (U-CFG-10), y compose ya no las pasa al contenedor. `nvi` responde como hoy sin clave. Un valor que hoy impide arrancar, como `YOUVERSION_TIMEOUT=abc`, deja de hacerlo. Avisar exigiría código que conozca a YouVersion. |
| D50 | `topics.Attributor` y la atribución que da un proveedor | Salen: su rama en `attempt`, la atribución que `attempt` devuelve y ese parámetro de `newResult`. YouVersion era su único implementador. Se quedan `Result.Attribution` y el campo `attribution`, siempre con `Version.Credit()` (D36): la línea fija en `nvi` y nada en `rv1960`. |
| D51 | `retryAfter` | Se queda: `provider.Error.RetryAfter`, `upstream.RetryAfter`, la pausa y `details.fallback.retryAfter`, porque los usa API Biblia en español (D38). Sólo cambian los comentarios, y el contrato describe la regla sin remitir a YouVersion. |
| D52 | `internal/upstream` | Se queda entero, porque nada en él era sólo de YouVersion: `spanishbible` usa `NewCache`, `Cache`, `Lifetime`, `Pause` y `RetryAfter`. Cambian tres comentarios: el de `Cache`, que nombra los metadatos de YouVersion, y los de U-UP-1 y U-UP-2, que remiten a U-YV-8 y U-YV-6. Lo que U-YV-6 y U-YV-8 probaban de la caché y de la pausa ya lo prueban U-SB-9 y U-SB-11. |
| D53 | Proveedor falso y `fake.env` | Salen `youversion.go` (las rutas `/v1/…`, `YVKeyHeader`, `YVPlaceholderText`), las opciones `YV*`, las `FAKE_YV_*` y sus atributos en el log de `cmd/fakeprovider`. `LogRequests` está en `youversion.go` pero sirve a todas las rutas: pasa a un archivo propio, con su test. `fake.env` se queda para las demos sin red, con las tres URLs base que quedan: sin `YOUVERSION_BASE_URL` ni las frases sobre la clave. |
| D54 | `.env.example`, `.gitignore` y `.dockerignore` | `.env.example` sale: sólo era la plantilla de la clave, y ninguna variable necesita ya un secreto. Con él sale la excepción `!.env.example` de `.gitignore`. Se quedan como protección `.env` y `.env.*` en `.gitignore`, y `**/.env` y `**/.env.*` en `.dockerignore` (T-13), con comentarios que no nombran ninguna clave. |
| D55 | Log de arranque de la API, compose y README | Del log salen `youversion`, `youversionOff`, `youversionBaseUrl`, `youversionBibleId` y `youversionTimeout`. De compose, las `YOUVERSION_*` del servicio `api`, con su comentario, y las `FAKE_YV_*` de `fakeprovider`. Del README, la sección «NVI con YouVersion (opcional)», sus variables, LT-5, M-T-19…M-T-23, M-T-26 y las frases sobre la clave (tarea 68). |
| D56 | `provider.NameYouVersion`, `bible.Book.USFM` y `BookByUSFM` | Salen, con U-BIB-5. Sólo los usaba YouVersion (§12.2). `OSIS` se queda: lo usa API Biblia en español, y lo prueba U-BIB-6. |
| D57 | Varios respaldos por versión (D33) | Se queda: el servicio prueba en orden los respaldos de cada versión, aunque hoy cada una tenga uno. Es lógica general, y quitarla sería un rediseño. U-SVC-23…U-SVC-25 siguen probando dos respaldos de `nvi`, con nombres de prueba. |

### 16.2 Tareas de implementación (Worker)

Commits pequeños con la identidad `Worker Agent` (`AGENTS.md`), en este orden. Cada paso deja `go build ./... && go vet ./... && go vet -tags live ./... && go test ./...` en verde y sin red.

61. `chore(app): stop wiring YouVersion` (D55):
    - `internal/app/providers.go`, sin la fuente de YouVersion; `cmd/api/main.go`, `startupAttrs` y su comentario.
    - Salen `topics_youversion_test.go` (I-T-32…I-T-41) e I-T-43. Cambian I-T-42, I-T-44, I-T-49, `TestStartupAttrs` y LT-4 (§16.3).
    - Los ayudantes de `topics_integration_test.go` pierden `youVersionConfig`, `canaryKey`, la cabecera de la clave en el espía y `youVersionRoute`; `newSpanishServer`, su argumento de YouVersion.
62. `chore: remove the youversion package` (D46): `internal/youversion` entero, con LT-5.
63. `chore(config): remove the YOUVERSION_* settings and the secret package` (D47, D48):
    - `config.go` y sus comentarios, también los de `LoadFrom` y `SpanishBibleActive`.
    - Sale `youversion_test.go` (U-CFG-6…U-CFG-8). U-CFG-1 (act.) y U-CFG-10.
    - Sale `internal/secret` (U-SEC-1).
64. `chore(topics): the credit of the version is the only attribution` (D50, D57): `service.go` y sus comentarios. Sale U-SVC-20; U-SVC-19 y U-SVC-21…U-SVC-26 (act.).
65. `chore(fakeprovider): remove the YouVersion routes` (D53):
    - Sale `youversion.go`. `LogRequests` y `statusWriter` pasan a `log.go`, y `TestLogRequests`, a `log_test.go`.
    - `handler.go`: las opciones, `ConfigFromEnv` y los comentarios. `cmd/fakeprovider/main.go`: el comentario y los atributos del log.
    - Sale `youversion_test.go` (U-FAKE-7…U-FAKE-9); U-FAKE-11 (act.).
66. `chore: remove the YouVersion provider name and the USFM codes` (D51, D52, D56):
    - `provider.NameYouVersion`; `bible.Book.USFM`, `byUSFM` y `BookByUSFM`, con U-BIB-5.
    - Comentarios de `provider/provider.go`, `provider/text.go`, `provider/text_test.go` (U-PRV-1), `bolls/clean.go`, `bible/books.go`, `upstream/cache.go` y `upstream/upstream_test.go` (U-UP-1 y U-UP-2).
    - Aceptación: la búsqueda de §16.5 no encuentra nada en `*.go`.
67. `chore(compose): no YouVersion settings and no env template` (D53, D54):
    - `docker-compose.yml`, `fake.env`, `.gitignore` y `.dockerignore`; sale `.env.example`.
    - Aceptación: con `YOUVERSION_APP_KEY=x` en la sesión, ni `docker compose config` ni `docker compose --env-file fake.env config` muestran `YOUVERSION_` ni `FAKE_YV_`. M-T-24 (act.) y M-T-25 pasan, sin red.
68. `docs(readme): remove YouVersion` (D55). El README cuenta lo mismo que el contrato:
    - Salen la sección «NVI con YouVersion (opcional)», las demos con clave de marcador (bash y PowerShell), las variables `YOUVERSION_*` y `FAKE_YV_*`, la cabecera `X-YVP-App-Key`, LT-5 y su presupuesto, M-T-19…M-T-23, M-T-26, y las líneas de `internal/youversion` e `internal/secret` en «Estructura».
    - Cambian el recuadro inicial (`nvi`: Bible API → API Biblia en español), «Respaldos», los valores de `details.fallback.provider`, `attribution` (siempre la línea de D36), el párrafo del `.env` (como en el contrato §6), «cuatro proveedores» por «tres», M-T-7, M-T-24 y M-T-29 (act.), y los comandos de las pruebas en vivo, que ya no cargan ningún `.env`.
    - Los resultados en vivo con fecha se quedan. Sale la línea sobre LT-5, y se añade el resultado de §16.4.
69. `docs(topics): worker notes for §16`: una sección nueva al final de `worker-notes.md`, con las diferencias con este plan y el resultado de §16.4, sin texto bíblico. Lo ya escrito no se toca.

**Mutación,** en una copia: que `LoadFrom` lea una variable más. U-CFG-10 debe fallar.

### 16.3 Plan de pruebas

Convenciones de §12.6, con R1–R5.

**Salen:**
- U-YV-1…U-YV-10 y LT-5: `internal/youversion/*_test.go` (D46).
- U-SEC-1: `internal/secret/secret_test.go` (D47).
- U-CFG-6…U-CFG-8, con los casos de T-14 (§13.5): `internal/config/youversion_test.go` (D48).
- U-FAKE-7…U-FAKE-9: `internal/fakeprovider/youversion_test.go`, salvo `TestLogRequests`, que cambia de archivo (D53).
- U-BIB-5, en `internal/bible/books_test.go` (D56), y U-SVC-20, en `internal/topics/fallbacks_test.go` (D50).
- I-T-32…I-T-41, con I-T-39 (act.) de §14.6.2: `internal/app/topics_youversion_test.go`. I-T-43, en `internal/app/topics_spanish_test.go` (D46).
- M-T-19…M-T-23 y M-T-26, en el README (D55).

**Cambian:**

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-1 (act.) | config | defaults sin env | sin los campos de YouVersion. El caso de las variables en blanco ya no lleva `YOUVERSION_*` | AC5 |
| `TestStartupAttrs` (act.) | cmd/api | línea de arranque | Tras `level` y `msg`, las claves son exactamente, en orden, `addr`, `bibleApiBaseUrl`, `bibleApiTimeout`, `fallbackEnabled`, `fallbackBaseUrl`, `fallbackTimeout`, `fallbackCacheTtl`, `spanishBible`, `spanishBibleBaseUrl`, `spanishBibleTimeout` y `favoritesFile`. `spanishBible=on` por defecto; `off` con `SPANISH_BIBLE_ENABLED=false` o con `FALLBACK_ENABLED=false` | AC5 |
| U-SVC-19, U-SVC-21 y U-SVC-22 (act.) | topics | respaldo por versión, `retryAfter`, sin caché por tema | los mismos casos, con un respaldo de prueba sólo de `nvi`, de nombre neutro. U-SVC-22 pasa a ser «un respaldo sin caché por tema», y el log lleva `cache=off` con ese nombre | AC1, AC3 |
| U-SVC-23…U-SVC-25 (act.) | topics | cadena de respaldos (D57) | los mismos casos. B y C son dos respaldos de prueba sólo de `nvi` | AC1, AC3 |
| U-SVC-26 (act.) | topics | crédito (D36) | sin el caso del `Attributor`: `nvi` → `bible.NVI.Credit()` con el principal sano y con un respaldo; `rv1960` → vacía con el principal, con el respaldo y con un acierto de su caché | AC1 |
| U-FAKE-11 (act.) | fakeprovider | opciones de API Biblia en español | sin la parte que miraba las rutas de YouVersion | AC3 |
| `TestLogRequests` (act.) | fakeprovider | log del proveedor falso | ahora en `log_test.go`. Una línea por petición, con el método, la ruta y el estado. Con una lectura de Bible API y una petición de API Biblia en español con consulta: ni la consulta ni el cuerpo aparecen nunca | AC5 |
| U-UP-1, U-UP-2 y U-PRV-1 (act.) | upstream, provider | — | sólo el comentario, que describe sus casos sin remitir a YouVersion | — |
| I-T-42 (act.) | app | el objetivo | sin configuración de YouVersion: los 5 temas con `nvi` → 200 de `spanish-bible-api`, con la línea de D36, y 0 peticiones a `/get-verses/` | AC1 |
| I-T-44 (act.) | app | fallan los dos | Bible API sin datos y `FAKE_SB_FAIL_STATUS=503` → 502, `reason:"invalid_payload"` y `details.fallback == {"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":503}`. El log lleva una línea `provider fallback failed`, con `fallback=spanish-bible-api` | AC3 |
| I-T-49 (act.) | app | interruptores y alcance | `nvi` con `FALLBACK_ENABLED=false` → 502 sin `details.fallback` y 0 peticiones a los dos respaldos. `nvi` con `SPANISH_BIBLE_ENABLED=false` → 502 con `{"provider":"bolls.life","reason":"unsupported_version"}`. `rv1960` sigue yendo sólo a bolls.life | AC3, AC5 |
| LT-4 (act.) | app (`live`) | de extremo a extremo | La mitad `nvi`: 200 de `spanish-bible-api`, o de `bible-api` si recupera sus datos, siempre con la `attribution` de D36, y ≤ 20 peticiones a API Biblia en español. Salen el presupuesto de YouVersion y sus líneas del log. La mitad `rv1960` no cambia | AC1, AC3 |

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-7 (act.) | como en §14.6.4 | lo de §14.6.4. El log de arranque lleva las claves de `TestStartupAttrs` (act.), con `spanishBible=on` | AC1, AC5 |
| M-T-24 (act.) | Como en §13.5, en una copia limpia, pero cada archivo lleva un valor sin nombre de clave (`echo VALOR=inventado > "$f"`) y la lista incluye `.env.example`. Además, en la copia de trabajo, sin crear nada: `git check-ignore .env .env.example cmd/api/.env.local` | En `/src`, sólo los dos `main.go`. `git check-ignore` lista las tres rutas: `.env.example` ya no es una excepción | AC5 |
| M-T-29 (act.) | El segundo caso pasa a `SPANISH_BIBLE_ENABLED=false docker compose up --build` | como en §14.6.4 | AC3, AC5 |

**Nuevo:**

| ID | Paquete | Test | Verifica | AC |
|---|---|---|---|---|
| U-CFG-10 | config | variables leídas (D49) | `LoadFrom`, con un `getenv` que anota los nombres, pide exactamente los 11 de la tabla del contrato §6 que lee `config`: todos menos `GIN_MODE`, que lee Gin. Con un `getenv` que devuelve un valor no válido para cualquier otro nombre, el resultado es el de U-CFG-1 | AC5 |

**Se quedan sin cambios** todos los demás. Entre ellos, U-SB-1…U-SB-14 y LT-6, los de `bibleapi` y `bolls`, LT-1…LT-3, I-T-1…I-T-31, I-T-45…I-T-48, I-T-50, M-T-25, M-T-27, M-T-28 y todos los de favoritos. I-T-45…I-T-48 e I-T-50 sólo pierden el argumento de YouVersion de `newSpanishServer`.

### 16.4 Pruebas en vivo

Sin clave ni `.env`, y dentro de D40: ≤ 25 peticiones a API Biblia en español por ejecución, nunca dos ejecuciones a la vez.

| Quién | Cuándo | Qué | Peticiones a API Biblia en español |
|---|---|---|---|
| Worker | Tras la tarea 66 | LT-6 y LT-4 (act.), en una sola ejecución, con el comando de §14.6.3 | 3 + 20 = 23. Además, ≤ 5 a bolls.life |
| Orquestador | Tras la tarea 68, como en §14.6.5: otro nombre de proyecto y otros puertos | M-T-7 (act.) en un clon limpio, sin `.env`: los 5 temas en las dos versiones. Después, un favorito de la NVI se guarda, sigue tras reiniciar y se borra | 20 |
| Orquestador | Después | M-T-29 (act.) | 0: ningún caso llega a esa API |

Esperado: `nvi` → 200 de `spanish-bible-api`, con la línea de D36 y 5, 6, 5, 11 y 6 versículos; `rv1960` → 200 de `bolls.life`. Basta con mirar `provider` y `attribution` y contar versículos: ningún texto real se copia a ningún sitio.

### 16.5 Definición de terminado (adicional)

La lista de §15.7 sigue valiendo, salvo lo que §16 retira. Además:

- [ ] Esta búsqueda no encuentra nada: `git grep -nIiE 'youversion|yvp|fake_yv|usfm|(^|[^a-z])yv' -- . ':!go.sum' ':!AGENTS.md' ':!docs/challenge.md' ':!docs/contract.md' ':!docs/topics/plan.md' ':!docs/topics/review.md' ':!docs/topics/worker-notes.md'`. YouVersion sólo queda en el historial del contrato (contrato §9) y en su nota sobre el valor retirado de `provider` (contrato §2.3).
- [ ] `go list ./...` ya no incluye `internal/youversion` ni `internal/secret`, y el repositorio no tiene `.env.example`.
- [ ] `rv1960` y `nvi` responden como hoy sin clave: I-T-3…I-T-6, I-T-21…I-T-31, I-T-42 e I-T-44…I-T-50 en verde. `attribution` sólo va en `nvi`, y siempre con la línea de D36 (U-SVC-26).
- [ ] `config` sólo lee las variables del contrato §6, y una `YOUVERSION_*` no cambia nada (U-CFG-10, y la mutación de §16.2).
- [ ] Git y Docker siguen ignorando `.env` y `.env.*` en cualquier carpeta (M-T-24, act.).
- [ ] El contrato, el README, compose y `fake.env` hablan de tres proveedores, sin clave ni `.env`.
- [ ] §16.4 hecha, con el resultado en `worker-notes.md` y en el README.
- [ ] `go test -race ./...` y `go vet -tags live ./...` en verde.
- [ ] Ningún archivo, test ni log contiene texto bíblico real ni claves.
