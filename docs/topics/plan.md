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
- Plazo **total** por petición = `BIBLE_API_TIMEOUT` (defecto 5 s); vencido → `504`, aunque otras referencias hayan respondido. Desde 2026-12-09 ese es el plazo del intento con Bible API: si falla, entra el respaldo bolls.life con su propio plazo (§10).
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
10. El host `https://bible-api.deno.dev` **no resuelve en DNS** (re-verificado 2026-12-07: `curl: (6) Could not resolve host`). Por eso existe el proveedor falso y ningún test usa la red. **Actualización 2026-12-09:** el servicio se mudó a `https://bibleapi.atticus64.deno.net`, que responde `200 []` a toda lectura de versículos. Es el nuevo valor por defecto y se añade bolls.life como respaldo: ver §10.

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

(Estos pasos describen un intento con un proveedor. El respaldo bolls.life los repite con su propio plazo: §10.4.3.)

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
  - `api`: `build: {context: ., target: api}`, `ports: ["8080:8080"]`, `environment: BIBLE_API_BASE_URL: ${BIBLE_API_BASE_URL:-https://bibleapi.atticus64.deno.net}` (valor por defecto desde 2026-12-09; antes `https://bible-api.deno.dev`), `BIBLE_API_TIMEOUT: ${BIBLE_API_TIMEOUT:-5s}` y las variables `FALLBACK_*` de §10.4.6.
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
| U-API-7 | bibleapi | red | servidor `httptest` cerrado antes de la llamada → `Kind=network` | AC3 |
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
| I-T-5 | Para cada tema, `?version=nvi` | 200; lista de tuplas `(book,chapter,verse)` **idéntica** a la de rv1960; todos `version:"nvi"`, textos `[nvi]…` distintos de los rv1960 | AC1 |
| I-T-6 | Campos de cada versículo | presentes `book` (nombre canónico, p. ej. `1 Corintios`), `chapter`, `verse`, `text`, `version` y nada más | AC1 |
| I-T-7 | `?version=kjv`, `?version=`, `?version=NVI` | 400 `INVALID_VERSION`, `details.allowed == ["rv1960","nvi"]`, 0 peticiones al proveedor | AC3 |
| I-T-8 | `GET /api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND`, 0 peticiones | AC3 |
| I-T-9 | `GET /api/v1/topics/love/verses?version=kjv` | 404 `TOPIC_NOT_FOUND` (precedencia) | AC3 |
| I-T-10 | Proveedor `FailStatus=500` | 502 `PROVIDER_ERROR`, `details.reason == "upstream_status"`, `upstreamStatus == 500` | AC3 |
| I-T-11 | Proveedor ad hoc que responde `200` cuerpo vacío | 502 `PROVIDER_ERROR`, `reason == "invalid_payload"` | AC3 |
| I-T-12 | Proveedor ad hoc que falla sólo en una referencia del tema (p. ej. `lucas`) | 502, cuerpo sin `verses` (todo-o-nada) | AC3 |
| I-T-13 | Base URL apuntando a un `httptest.Server` ya cerrado | 502 `PROVIDER_ERROR`, `reason == "network"` | AC3 |
| I-T-14 | `Delay=300ms`, `BIBLE_API_TIMEOUT=50ms` | 504 `PROVIDER_TIMEOUT` en < 250 ms (rehecho en §11.2, T-09) | AC3 |
| I-T-15 | `GET /api/v1/nope` | 404 `ROUTE_NOT_FOUND` | AC3 |
| I-T-16 | `POST /api/v1/topics` | 405 `METHOD_NOT_ALLOWED` | AC3 |
| I-T-17 | Todas las respuestas de error de esta tabla (también I-T-18…I-T-20) | validan contra el esquema del sobre (contract §4): `error.code` y `error.message` no vacíos, sin claves extra | AC3, AC5 |
| I-T-18 | (T-01) Proveedor ad hoc que en `nvi` omite el último versículo de cada rango y en `rv1960` responde completo | Para cada tema: `?version=nvi` → 502 `PROVIDER_ERROR`, `reason == "invalid_payload"`, sin `verses`. Sin `version` → 200 con el total de §4.2. Nunca 200 con tuplas distintas entre versiones | AC1, AC3 |
| I-T-19 | (T-01) Proveedor ad hoc que responde un objeto (un solo versículo) a toda petición, también a los rangos | Los 5 temas → 502 `invalid_payload`, porque todos tienen al menos un rango | AC1, AC3 |
| I-T-20 | (T-02) `GET /api/v1/topics/`, `GET /api/v1/topics/soul/verses/`, `GET /health/`, `GET /API/v1/topics`, `GET /api/v1/Topics/soul/verses` | 404 `ROUTE_NOT_FOUND` con el sobre JSON y `Content-Type: application/json; charset=utf-8`; nunca 301/307/308; sin cabecera `Location`; 0 peticiones al proveedor | AC3, AC5 |

### 7.3 Pruebas manuales (curl)

Con `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build` (o los dos `go run`). Desde 2026-12-09 las dos URLs apuntan al proveedor falso, para que la demo no use la red ni siquiera cuando entra el respaldo. En Windows usar `curl.exe`. Con el proveedor falso sano, M-T-3 y M-T-4 muestran además `"provider":"bible-api"`. Las pruebas manuales del respaldo (M-T-13…M-T-16) están en §10.7.4.

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-T-1 | `curl -i localhost:8080/health` | 200 `{"status":"ok"}` | AC5 |
| M-T-2 | `curl -s localhost:8080/api/v1/topics` | 5 temas | AC1 |
| M-T-3 | `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; done` | cada uno 200, `"version":"rv1960"`, ≥ 1 versículo | AC1 |
| M-T-4 | `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | mismas referencias, `[nvi]` | AC1 |
| M-T-5 | `curl -i "localhost:8080/api/v1/topics/soul/verses?version=kjv"` | 400 `INVALID_VERSION` | AC3 |
| M-T-6 | `curl -i localhost:8080/api/v1/topics/love/verses` | 404 `TOPIC_NOT_FOUND` | AC3 |
| M-T-7 | (actualizada 2026-12-09) `docker compose up --build` **sin** perfil fake y sin variables de proveedor en la sesión (en PowerShell quitar también `FALLBACK_*` y `FAKE_*`); luego `curl -s localhost:8080/api/v1/topics/soul/verses` y `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` | Sin `version`: `200`, `"version":"rv1960"`, `"provider":"bolls.life"`, 5 versículos (Génesis 2:7 … Eclesiastés 12:7) con texto real, que no se copia al repo, sin `<`, `>`, `&…;` ni dobles espacios. Con `nvi`: `502 PROVIDER_ERROR`, `reason:"invalid_payload"`, `details.fallback.reason:"unsupported_version"`. Si Bible API recupera sus datos: `"provider":"bible-api"` y `nvi` → `200` | AC1, AC3, AC5 |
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

Origen: [`docs/challenge.md`](../challenge.md), sección «Actualización del entorno (2026-12-09)» (commit `ae88cf7`). Contrato: [`docs/contract.md`](../contract.md) §1, §2, §2.3 (subsección «Proveedor de respaldo»), §5 (E8–E11, `details.fallback` y precedencia), §6, §8 y §9. Donde esta sección difiera de §3–§8, manda esta sección; §3, §4, §5.2, §5.4, §5.7, §7 y §8 ya remiten aquí.

Criterios cubiertos: **AC1** (texto real de `rv1960` aunque Bible API no tenga datos), **AC3** (errores del proveedor con y sin respaldo), **AC5** (contrato, README y Docker coherentes; desviación documentada y visible).

### 10.1 Contexto y desviación consciente

- **Bible API se mudó** a `https://bibleapi.atticus64.deno.net`. Re-verificado el 2026-12-09: `GET /api/read/rv1960/juan/15/16`, `…/rv1960/salmos/42/1-2` y `…/nvi/juan/15/16` → `200` con cuerpo `[]` (también el versículo único, que antes era un objeto); el capítulo `…/rv1960/juan/15` → `"vers":[]`; `/api/versions` responde. El cliente de §5.3 ya lo clasifica como `invalid_payload` (array vacío), en menos de 1 s.
- **Decisión del usuario:** (1) `BIBLE_API_BASE_URL` por defecto = host nuevo; (2) bolls.life como respaldo automático cuando Bible API falla o no devuelve los versículos pedidos, con Bible API como fuente principal; (3) ningún texto bíblico real en el repositorio.
- **Desviación consciente del enunciado** («el texto de cada referencia se recupera de Bible API»). Queda acotada así: Bible API se consulta siempre primero y, mientras responda bien, todo el texto sale de él; bolls.life sólo actúa cuando el intento con Bible API falla; cada respuesta `200` declara en `provider` quién sirvió el texto; y `FALLBACK_ENABLED=false` restaura el comportamiento estricto del enunciado. Consta en el contrato (§2.3) y en el README.
- **Limitación detectada: bolls.life no sirve NVI.** La premisa «bolls.life, con RV1960 y NVI» se cumple sólo a medias: bolls.life lista NVI, pero la tiene **retirada** (§10.2, hallazgo 6). El respaldo cubre sólo `rv1960`. Mientras Bible API siga sin datos, `?version=nvi` responde `502` con `details.fallback.reason = "unsupported_version"`. Se descarta servir otra traducción con la etiqueta `nvi`, porque rompería AC1 («texto NVI»). Hay que comunicarlo al usuario: hasta que Bible API recargue sus datos, la parte `nvi` de AC1 sólo se puede demostrar con el proveedor falso.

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

### 10.4 Diseño

**Actualización 2026-12-10 (T-08, T-10):** la ruta `POST /get-verses/` con una petición por tema, `topics.BatchProvider`, la caché del respaldo y `FALLBACK_CACHE_TTL` se describen en §11.3.4. Donde difiera de §10.4.1–§10.4.7, manda §11.3.4.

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
| U-BOL-9 | bolls | red y plazo | servidor cerrado → `network`; servidor que duerme 500 ms con un ctx de 50 ms → `timeout` en < 300 ms | AC3 |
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

Revisión: [`review.md`](review.md) §6, veredicto «Aprobado con observaciones», sin bloqueantes: T-08 (sugerencia), T-09 y T-10 (no bloqueantes). Como en §9, también se corrigen los no bloqueantes. Contrato: §2.3, §6, §8 y §9. Donde §11 difiera de §3–§10, manda §11; §7.1, §7.2, §10.2, §10.3, §10.4, §10.5, §10.7 y §10.8 ya remiten aquí. §11.7 recoge T-11, de la re-verificación `a02f6f2` ([`review.md`](review.md) §7).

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
| U-BOL-9 (act.) | bolls | red y plazo | `network` como antes; el plazo, según §11.2 (R2) | AC3 |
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
