# Slice 2 · Favoritos con persistencia en archivo JSON

Autor: Planner Agent. Estado: listo para implementar **después** del slice 1 (`docs/topics/plan.md`). Contrato: [`docs/contract.md`](../contract.md).

## 1. Objetivo

Permitir guardar como favorito un **tema del catálogo** o un **versículo devuelto por la API**, listar todos y eliminar cualquiera por ID, en una única lista local persistida en un archivo JSON que sobrevive a reinicios, funciona sin el proveedor, no admite duplicados y, ante un fallo de escritura, informa al cliente y conserva intactos los favoritos previos.

Criterios cubiertos: **AC2**, **AC3** (parte de favoritos), **AC4**, **AC5** (parte de contrato/README/Docker).

## 2. Alcance

Dentro:

- `GET /api/v1/favorites`, `POST /api/v1/favorites`, `DELETE /api/v1/favorites/{id}`.
- Paquete `internal/favorites` (modelo, validación, repositorio en memoria + persistencia atómica, handler).
- Validación de que un favorito de versículo es «un versículo devuelto por la API» (F-02): su referencia debe estar en el catálogo embebido del slice 1, consultado sin red (§8).
- Cableado en `internal/app.NewRouter` y `cmd/api/main.go` (carga del archivo al arrancar).
- Docker: directorio `/data` propiedad del usuario no root, `VOLUME /data`, `FAVORITES_FILE=/data/favorites.json`, volumen con nombre en compose.
- README: sección de favoritos, persistencia y pruebas manuales de AC2/AC4.

Fuera: edición de favoritos, `GET /favorites/{id}`, paginación, multiusuario, autenticación, base de datos.

## 3. Extracto del contrato

Detalle completo en [`docs/contract.md`](../contract.md) §2.4–2.6, §3 (esquemas JSON), §5 (errores) y §7 (archivo).

| Endpoint | Éxito | Errores |
|---|---|---|
| `GET /api/v1/favorites` | `200 {"favorites":[…]}` (orden de creación; `[]` si vacío) | `500 INTERNAL_ERROR` (no esperado) |
| `POST /api/v1/favorites` | `201` favorito nuevo · **`200` duplicado, devuelve el existente** | `413 PAYLOAD_TOO_LARGE`, `400 INVALID_JSON`, `400 UNKNOWN_FAVORITE_TYPE`, `400 VALIDATION_ERROR`, `404 TOPIC_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |
| `DELETE /api/v1/favorites/{id}` | `204` | `404 FAVORITE_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |

Cuerpos de creación:

```json
{"type":"topic","topicId":"baptism"}
{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}
```

(Desde F-02 los ejemplos de versículo usan referencias del catálogo; `Juan 3:16` ya no es un favorito válido porque ningún tema lo devuelve.)

Decisiones clave (normativas, ya reflejadas en el contrato):

1. **Duplicados**: clave natural `topic:{topicId}` o `verse:{bookName canónico}:{chapter}:{verse}:{version}`. Si ya existe → **`200 OK` con el registro existente sin modificar**, sin escritura en disco. Nuevo → `201 Created`. El cliente distingue “creado” de “ya existía” por el estado. `text` no forma parte de la clave (reenviar con otro texto no crea ni actualiza nada).
2. **Mismo versículo en `rv1960` y `nvi` = dos favoritos** (la versión forma parte de la clave).
3. **El servidor confía en el `text` enviado** por el cliente (validado no vacío, ≤ 2000 caracteres, recortado) y **no consulta al proveedor**: guardar, listar y borrar funcionan con Bible API caída. Riesgo aceptado: un cliente podría guardar un texto que no coincide con la Biblia; es su lista local, sin autenticación ni multiusuario, por lo que no hay superficie de abuso relevante. Lo que sí se restringe es la **referencia** (decisión 9).
4. `book` se acepta como nombre canónico o slug (case-insensitive, vía `bible.LookupBook`) y se guarda como nombre canónico; así `"juan"` y `"Juan"` son el mismo favorito.
5. `topicId` inexistente → `404 TOPIC_NOT_FOUND` (mismo código que en `/topics/{id}/verses`). El favorito de tema guarda `name` (copia del catálogo).
6. IDs: UUID v4 (`crypto/rand`, sin dependencias), generados por el servidor, persistidos → estables entre reinicios. `createdAt` en UTC RFC 3339 (segundos).
7. **AC4**: escritura atómica (temporal + `Sync` + `Rename`) y **cambio en memoria sólo después de persistir con éxito** (equivale a rollback: el estado en memoria nunca diverge del disco). Fallo → `500 STORAGE_WRITE_FAILED`.
8. Archivo inexistente al arrancar → lista vacía. Archivo corrupto → el proceso no arranca (no se sobrescribe información que no se pudo leer).
9. **Sólo versículos devueltos por la API (F-02)**: un favorito de versículo se acepta sólo si (`book`, `chapter`, `verse`) cae dentro de alguna referencia del catálogo embebido, de cualquier tema y en cualquier versión. Es justo el conjunto de versículos que puede devolver `GET /api/v1/topics/{topicId}/verses`, y se comprueba sin red. Si no → `400 VALIDATION_ERROR` con la entrada exacta (contrato §2.5, E17):
   `{"field":"verse","issue":"no es un versículo devuelto por la API: {Libro} {capítulo}:{versículo} no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, con `{Libro}` = nombre canónico (`bible.Book.Name`).
   La regla sólo se evalúa si `book`, `chapter` y `verse` no tienen otra incidencia, y se acumula con las demás entradas. Se aplica **sólo al crear**: no al cargar el archivo ni al listar o borrar.
10. **BOM (F-01)**: la decodificación del cuerpo ignora **un** BOM UTF-8 inicial (`EF BB BF`), como permite RFC 8259 §8.1. Así funcionan los cuerpos creados en PowerShell con `Set-Content -Encoding utf8`. Dos BOM, un BOM tras espacios, sólo el BOM o UTF-16 → `400 INVALID_JSON` (contrato §1, E1).
11. **Sin redirecciones (T-02, compartido)**: `GET`/`POST`/`DELETE /api/v1/favorites/` (barra final) → `404 ROUTE_NOT_FOUND` en JSON, nunca `301`/`307`. La configuración está en el router (`docs/topics/plan.md` §5.5); aquí sólo se añade la prueba I-F-19.

## 4. Diseño

### 4.1 Paquetes y archivos

```
internal/favorites/model.go        // Favorite, Type, clave natural
internal/favorites/decode.go       // decodificación + validación del cuerpo → CreateInput o *apierr.Error
internal/favorites/store.go        // Persister interface + FileStore (lectura y escritura atómica)
internal/favorites/repository.go   // Repository: estado en memoria + mutex + persistencia
internal/favorites/handler.go      // RegisterRoutes(rg, repo, cat CatalogLookup)
internal/favorites/*_test.go
internal/app/router.go             // Deps.Favorites, Deps.Catalog (pasado a favorites como CatalogLookup)
internal/app/router_test.go        // integración (ampliada)
cmd/api/main.go                    // favorites.NewFileStore(cfg.FavoritesFile) + favorites.NewRepository(...)
```

Dependencias entre paquetes: `favorites` importa `bible` y `apierr`; **no** importa `topics` ni `bibleapi` (la ausencia de `bibleapi` garantiza por construcción que el listado no llama al proveedor). El catálogo de temas se consulta mediante la interfaz `CatalogLookup`, definida en `favorites` y satisfecha por `*topics.Catalog`: existencia del tema y, desde F-02, pertenencia del versículo. El grafo completo, y por qué no hay ciclo, está en §8.

### 4.2 Tipos e interfaces

```go
type Type string
const (TypeTopic Type = "topic"; TypeVerse Type = "verse")

// Favorite se serializa tal cual al cliente y al archivo. Campos del otro tipo se omiten (omitempty).
type Favorite struct {
    ID        string        `json:"id"`
    Type      Type          `json:"type"`
    CreatedAt time.Time     `json:"createdAt"`           // UTC, truncado a segundos
    TopicID   string        `json:"topicId,omitempty"`
    Name      string        `json:"name,omitempty"`
    Book      string        `json:"book,omitempty"`
    Chapter   int           `json:"chapter,omitempty"`
    Verse     int           `json:"verse,omitempty"`
    Text      string        `json:"text,omitempty"`
    Version   bible.Version `json:"version,omitempty"`
}
func (f Favorite) Key() string // "topic:baptism" | "verse:Juan:15:16:rv1960"

// CatalogLookup (antes TopicLookup) es la vista del catálogo de temas que necesita favorites.
// Se define aquí, en el consumidor; *topics.Catalog la satisface sin importar este paquete (§8).
type CatalogLookup interface {
    TopicName(id string) (string, bool)                    // E6: ¿existe el tema? y su nombre
    HasVerse(book bible.Book, chapter, verse int) bool     // F-02 (E17): ¿está la tupla en alguna referencia?
}

// Decodificación: ahora recibe el catálogo para poder acumular la entrada E17 en el mismo VALIDATION_ERROR.
func DecodeCreateRequest(w http.ResponseWriter, r *http.Request, cat CatalogLookup) (CreateInput, error) // 64 KiB + DecodeCreate
func DecodeCreate(body []byte, cat CatalogLookup) (CreateInput, error)                                  // BOM, JSON, tipo, campos, E17

// Persister abstrae el disco para poder forzar fallos en tests (AC4).
type Persister interface {
    Load() ([]Favorite, error)          // archivo inexistente → (nil, nil)
    Save(favs []Favorite) error         // atómico; o todo o nada
}
type FileStore struct { path string; fs fileSystem }
func NewFileStore(path string) *FileStore

// fileSystem: costura mínima para inyectar fallos en cada paso de la escritura atómica.
type fileSystem interface {
    MkdirAll(path string, perm os.FileMode) error
    CreateTemp(dir, pattern string) (tempFile, error)   // tempFile: Write, Sync, Close, Name
    Rename(oldpath, newpath string) error
    Remove(name string) error
    ReadFile(name string) ([]byte, error)
}

type Repository struct {
    mu      sync.Mutex
    favs    []Favorite          // orden de creación
    store   Persister
    newID   func() string       // inyectable
    now     func() time.Time    // inyectable
}
func NewRepository(store Persister, opts ...Option) (*Repository, error) // llama a store.Load()
func (r *Repository) List() []Favorite                                 // copia; nunca nil
func (r *Repository) Add(in CreateInput) (fav Favorite, created bool, err error)
func (r *Repository) Delete(id string) error                           // ErrNotFound | *StorageError
var ErrNotFound = errors.New("favorite not found")
type StorageError struct{ Op string; Err error }                       // Op: "save"

type CreateInput struct { Type Type; TopicID, Name, Book string; Chapter, Verse int; Text string; Version bible.Version }
```

### 4.3 Repositorio: algoritmo (AC2, AC4)

`Add(in)`:
1. `mu.Lock(); defer mu.Unlock()`.
2. Calcular la clave; si algún `favs[i].Key() == key` → devolver `(favs[i], false, nil)` **sin escribir**.
3. `fav := Favorite{ID: newID(), CreatedAt: now().UTC().Truncate(time.Second), …}`.
4. `next := append(slices.Clone(r.favs), fav)` — **copia**, nunca se modifica `r.favs` antes de persistir.
5. `if err := r.store.Save(next); err != nil { return Favorite{}, false, &StorageError{"save", err} }` — `r.favs` queda intacto (rollback implícito).
6. `r.favs = next`; devolver `(fav, true, nil)`.

`Delete(id)`: igual: localizar índice (si no → `ErrNotFound`), construir `next` sin ese elemento (copia), `Save(next)`, sólo entonces asignar. Fallo → `StorageError` y el favorito sigue en memoria y en disco.

`List()`: bajo lock, `slices.Clone(r.favs)`; si es `nil`, devolver `[]Favorite{}` para serializar `[]`.

Concurrencia: el mutex serializa lecturas/escrituras y la escritura del archivo ocurre dentro del lock, de modo que dos `POST` concurrentes del mismo favorito no crean dos registros y el archivo nunca refleja un estado intermedio.

### 4.4 `FileStore`: lectura y escritura atómica

`Load()`:
- `ReadFile(path)`: `errors.Is(err, fs.ErrNotExist)` → `(nil, nil)`; otro error → error.
- Decodificar `{"schemaVersion":1,"favorites":[…]}`; JSON inválido o `schemaVersion != 1` → error (el `main` termina con mensaje `favorites file %s is corrupt: …`, exit 1).
- Validación ligera de cada registro (id no vacío, type conocido); IDs duplicados → error.
- **No** se aplica la regla de catálogo de F-02 al cargar: `FileStore` y `Repository` no conocen el catálogo. Un favorito de versículo fuera del catálogo guardado antes de la regla se carga, se lista y se puede borrar (contrato §7).

`Save(favs)`:
1. `data := json.MarshalIndent(fileDoc{SchemaVersion: 1, Favorites: favs}, "", "  ")` + `\n`.
2. `dir := filepath.Dir(path)`; `MkdirAll(dir, 0o755)`.
3. `tmp := CreateTemp(dir, ".favorites-*.tmp")` (mismo directorio ⇒ mismo sistema de archivos ⇒ `rename` atómico).
4. `tmp.Write(data)` → `tmp.Sync()` → `tmp.Close()`.
5. `Rename(tmp.Name(), path)` (en Windows Go usa `MoveFileEx` con reemplazo; válido para desarrollo local).
6. En cualquier fallo de 2–5: cerrar si procede, `Remove(tmp.Name())` (ignorar error de borrado), devolver error envuelto. El archivo destino no se ha tocado.
7. Opcional (Linux): `fsync` del directorio tras el rename; si falla, sólo log.

### 4.5 Decodificación y validación del cuerpo (`decode.go`)

Objetivo: reportar **todas** las violaciones de campo en un único `VALIDATION_ERROR`, con códigos de precedencia del contrato §5.

1. `http.MaxBytesReader(w, body, 64<<10)`; leer todo. `*http.MaxBytesError` → `413 PAYLOAD_TOO_LARGE`. El límite se aplica a los bytes recibidos, BOM incluido.
2. **BOM (F-01)**: `body = bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF})`, como primera operación de `DecodeCreate`. `TrimPrefix` quita **como mucho un** BOM y **sólo en el byte 0**. No usar `bytes.TrimLeft` (quitaría varios) ni recortar espacios antes. Efectos, todos `400 INVALID_JSON` en el paso 3: con dos BOM, el segundo queda al principio; un BOM tras espacios no se quita; un cuerpo que sólo contiene el BOM queda vacío; un cuerpo UTF-16 (BOM `FF FE`/`FE FF`) no es JSON en UTF-8. Ninguna otra transformación de codificación: el resto se decodifica tal cual con `encoding/json`.
3. `dec := json.NewDecoder(bytes.NewReader(b))`; decodificar en `map[string]json.RawMessage`. Error (vacío, no objeto, sintaxis) → `400 INVALID_JSON`. Tras el objeto, `dec.More()`/token extra → `INVALID_JSON`.
4. `type`: ausente, `null`, no string o ∉ {`topic`,`verse`} → `400 UNKNOWN_FAVORITE_TYPE`.
5. Según el tipo, conjunto de claves permitidas (`topic`: `type, topicId`; `verse`: `type, book, chapter, verse, text, version`). Para cada clave **desconocida** → issue `"campo no permitido"`. Para cada clave **requerida** ausente o `null` → issue `"es obligatorio"`. Para cada clave presente, `json.Unmarshal` del `RawMessage` en su tipo Go (`string`/`int`); error de tipo (incluye `"3"`, `3.5`, `3.0`) → issue `"debe ser un entero"`/`"debe ser una cadena"`.
6. Reglas semánticas (sólo si el tipo Go fue correcto):
   - `topicId`: regex `^[a-z][a-z0-9-]{0,63}$`.
   - `book`: `bible.LookupBook` → si no existe, issue `"libro desconocido"`.
   - `chapter`: `1 ≤ chapter ≤ book.Chapters` (si el libro es válido; si no, `1 ≤ chapter ≤ 150`).
   - `verse`: `1 ≤ verse ≤ 176`.
   - `text`: `strings.TrimSpace` no vacío; `utf8.RuneCountInString ≤ 2000`.
   - `version`: `bible.ParseVersion` (exacto: `rv1960`|`nvi`).
7. **Pertenencia al catálogo (F-02, E17)**, sólo para `type == "verse"`. Llevar tres indicadores, `bookOK`, `chapterOK` y `verseOK`, que valen `true` sólo si el campo existe, tiene el tipo correcto y pasó su regla del paso 6. Si los tres son `true` y `!cat.HasVerse(book, chapter, verse)`, añadir **exactamente** esta incidencia:
   ```go
   v.add("verse", fmt.Sprintf("no es un versículo devuelto por la API: %s %d:%d no está en ninguna referencia del catálogo (ver GET /api/v1/topics)", book.Name, chapter, verse))
   ```
   Precedencia:
   - Si alguno de los tres indicadores es `false`, no se comprueba el catálogo. Así `verse` nunca recibe dos entradas, y un libro desconocido o un capítulo fuera de rango no generan además E17.
   - Las incidencias de `text`, `version` y de campos desconocidos no bloquean la comprobación: se acumulan con ella.
   - `version` no interviene: el catálogo es el mismo para `rv1960` y `nvi`.
   - No se consulta la red ni el proveedor.
8. Si hay issues → `400 VALIDATION_ERROR` con `details.fields` ordenado por `field` (orden estable). P. ej. `text` vacío más una referencia fuera del catálogo da `[{"field":"text",…},{"field":"verse",…}]`.
9. Handler, para `topic`: `cat.TopicName(topicId)`; no existe → `404 TOPIC_NOT_FOUND` con `details.topicId`.
10. Construir `CreateInput` con `Book = book.Name` (canónico), `Text` recortado.

La regla de catálogo vive **sólo** en la decodificación. `Repository` y `FileStore` no la conocen: sus tests pueden seguir usando referencias arbitrarias (p. ej. `Salmos 119`), y cargar un archivo antiguo nunca falla por ella. La detección de duplicados va después de la validación, así que reenviar un favorito antiguo fuera del catálogo responde `400`, no `200`.

### 4.6 Handler

- `GET /favorites` → `200 {"favorites": repo.List()}`.
- `POST /favorites` → decodificar/validar con `DecodeCreateRequest(c.Writer, c.Request, h.cat)` → (tema: `h.cat.TopicName`) → `repo.Add` → `created ? 201 : 200` con el favorito. `*StorageError` → log con causa + `500 STORAGE_WRITE_FAILED` (`message`: `"No se pudo guardar el favorito; los favoritos anteriores se conservan."`).
- `DELETE /favorites/:id` → `repo.Delete`: `nil` → `204` sin cuerpo (`c.Status(204)`); `ErrNotFound` → `404 FAVORITE_NOT_FOUND`; `*StorageError` → `500 STORAGE_WRITE_FAILED`.

### 4.7 Arranque y Docker

- `cmd/api/main.go`: `store := favorites.NewFileStore(cfg.FavoritesFile)`; `repo, err := favorites.NewRepository(store)`; error → `log` + `os.Exit(1)`. El catálogo se carga una sola vez (`topics.LoadCatalog()`) y la misma instancia se pasa a `topics` y, como `CatalogLookup`, a `favorites` (vía `app.Deps.Catalog`).
- `Dockerfile` (etapa `api`): `RUN mkdir -p /data && chown app:app /data`, `ENV FAVORITES_FILE=/data/favorites.json`, `VOLUME ["/data"]` (antes de `USER app`). Un volumen con nombre se inicializa con la propiedad del directorio de la imagen → el usuario no root puede escribir.
- `docker-compose.yml`: servicio `api` con `volumes: ["favorites-data:/data"]` y `volumes: { favorites-data: {} }` a nivel raíz.
- README: sección “Favoritos y persistencia” (ruta del archivo, formato, qué pasa si no existe o está corrupto, cómo reiniciar con `docker compose restart api`, cómo borrar datos con `docker compose down -v`), y pruebas manuales §5.3. Tras la revisión `ae3e553` (lo hace el Worker en el README):
  - los ejemplos de favorito de versículo usan una referencia del catálogo, p. ej. `Juan 15:16` (F-02);
  - en PowerShell, los cuerpos se crean con `Set-Content -Encoding utf8` (ahora funciona gracias al BOM ignorado, F-01) o con `[IO.File]::WriteAllText(...)`. Hay que advertir que `Out-File` en PowerShell 5.1 escribe UTF-16 y sigue dando `400 INVALID_JSON`, y que `Set-Content` sin `-Encoding` (ANSI) corrompe caracteres como `—`.

## 5. Plan de pruebas

Sin red. Temporales con `t.TempDir()`. Reloj e IDs inyectados en tests unitarios para aserciones deterministas. Aserciones sobre estado HTTP y `error.code`.

### 5.1 Tests unitarios

Fixtures tras F-02:
- Los tests de `decode` reciben un `CatalogLookup` falso definido en el propio test, sin importar `topics`. Por ejemplo, un stub que conoce `Juan 15:16` y `1 Corintios 11:23-26` y los temas `baptism` y `election`.
- Los tests de integración usan el catálogo real.
- Todo cuerpo de versículo que deba ser válido, o que pruebe un único campo inválido, usa una referencia del catálogo (p. ej. `Juan 15:16`). `Juan 3:16` ya no es válido y añadiría una entrada E17 inesperada.
- Los tests de `model`, `store` y `repository` no pasan por la decodificación y pueden seguir usando referencias arbitrarias (p. ej. U-F-22 con `Salmos 119`).

| ID | Paquete/archivo | Test | Verifica | AC |
|---|---|---|---|---|
| U-F-1 | model | `Key()` | `topic:baptism`; `verse:Juan:15:16:rv1960`; misma ref en `nvi` → clave distinta | AC2 |
| U-F-2 | decode | topic válido | `CreateInput{Type: topic, TopicID: "baptism"}` | AC2 |
| U-F-3 | decode | verse válido con `book:"juan"` (15:16) y con `"1-CORINTIOS"` (11:24) | `Book` canónico `Juan` / `1 Corintios`; `text` recortado | AC2 |
| U-F-4 | decode | `INVALID_JSON` (tabla) | `""`, `"{"`, `"[]"`, `"\"x\""`, `"null"`, `"{} {}"` | AC3 |
| U-F-5 | decode | `PAYLOAD_TOO_LARGE` | cuerpo de 65 537 bytes → 413 | AC3 |
| U-F-6 | decode | `UNKNOWN_FAVORITE_TYPE` (tabla) | sin `type`, `type:null`, `type:1`, `type:"chapter"`, `type:"Topic"` | AC3 |
| U-F-7 | decode | `VALIDATION_ERROR` topic | sin `topicId`; `topicId:""`; `topicId:"Bad Id"`; campo extra `text` | AC3 |
| U-F-8 | decode | `VALIDATION_ERROR` verse (tabla) | falta cada campo requerido; `chapter:"3"`, `3.5`, `3.0`, `0`; `chapter:22` en `juan` (21 caps); `verse:0`, `177`; `book:"Hechizos"`; `text:"   "`; `text` de 2001 runas; `version:"kjv"`, `"NVI"`, `""`; campo extra `study` | AC3 |
| U-F-9 | decode | acumulación | cuerpo con 3 campos inválidos → 1 error con 3 `fields`, ordenados | AC3 |
| U-F-10 | store | `Load` sin archivo | `(nil, nil)` | AC2 |
| U-F-11 | store | round-trip `Save`→`Load` | igualdad profunda; archivo con `schemaVersion:1` e indentado | AC2 |
| U-F-12 | store | `Load` corrupto | JSON roto, `schemaVersion:2`, IDs duplicados → error | AC4 |
| U-F-13 | store | `Save` crea directorio padre inexistente | `dir/sub/favorites.json` creado | AC2 |
| U-F-14 | store | fallo inyectado en cada paso (`MkdirAll`, `CreateTemp`, `Write`, `Sync`, `Close`, `Rename`) vía `fileSystem` falso | `Save` devuelve error; archivo destino previo **byte a byte idéntico**; no quedan `.favorites-*.tmp` en el dir | AC4 |
| U-F-15 | repository | `Add` nuevo | `created=true`, ID y `createdAt` inyectados, `Save` llamado 1 vez con la lista completa | AC2 |
| U-F-16 | repository | `Add` duplicado (topic y verse; verse con `text` distinto) | `created=false`, mismo registro, `Save` **no** llamado, `len(List())` sin cambio | AC2 |
| U-F-17 | repository | mismo verso en `rv1960` y `nvi` | dos registros | AC2 |
| U-F-18 | repository | `Add` con `Save` fallando | `*StorageError`; `List()` igual que antes | AC4 |
| U-F-19 | repository | `Delete` existente / inexistente | lista sin el elemento + `Save` llamado / `ErrNotFound` sin `Save` | AC2, AC3 |
| U-F-20 | repository | `Delete` con `Save` fallando | `*StorageError`; elemento sigue en `List()` | AC4 |
| U-F-21 | repository | `NewRepository` con `Load` fallando | devuelve error | AC4 |
| U-F-22 | repository | concurrencia: 50 goroutines `Add` del mismo favorito + 50 distintos (`-race`) | 1 + 50 registros; archivo final coherente | AC2 |
| U-F-23 | repository | `List()` vacío | `[]Favorite{}` no `nil` (serializa `[]`) | AC2 |
| U-F-24 | decode | BOM (F-01, tabla) | `EF BB BF` + cuerpo de tema válido → mismo `CreateInput` que sin BOM. `EF BB BF` + cuerpo de versículo válido → válido. `EF BB BF EF BB BF {…}` (dos BOM), `EF BB BF` solo, `" " + EF BB BF + {…}` (BOM tras un espacio) y el mismo cuerpo en UTF-16 LE con BOM `FF FE` → `INVALID_JSON`. Por `DecodeCreateRequest`, un cuerpo de exactamente 65 536 bytes con BOM no da 413 (se decodifica); uno de 65 537 → 413 | AC2, AC3 |
| U-F-25 | decode | pertenencia al catálogo (F-02) | Válidos: `1 Corintios` 11:23, `1-corintios` 11:26 y `Juan` 15:16, en `rv1960` y en `nvi`. Inválidos: `Juan` 3:16, `Salmos` 150:176, `1 Corintios` 11:27 y `1-corintios` 12:23 → `VALIDATION_ERROR` con `details.fields` igual a una sola entrada, p. ej. `{"field":"verse","issue":"no es un versículo devuelto por la API: Juan 3:16 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`. Con `book:"1-corintios"`, el mensaje dice `1 Corintios 12:23` (nombre canónico) | AC2, AC3 |
| U-F-26 | decode | precedencia de E17 (F-02) | Libro desconocido (`Hechizos` 1:1) → sólo la entrada de `book`. `chapter:22` en `juan` → sólo `chapter`. `chapter` ausente → sólo `es obligatorio`. `verse:0`/`177` → sólo la de rango en `verse`, sin entrada E17. `text:"   "` + `Juan 3:16` → dos entradas, `text` y `verse`, en ese orden. Campo extra `study` + `Juan 3:16` → `study` y `verse`. `version:"kjv"` + `Juan 3:16` → `verse` y `version` | AC3 |
| U-F-27 | store, repository | archivo con favorito fuera del catálogo (F-02) | `Load`/`NewRepository` sobre un archivo que contiene un favorito de versículo `Salmos 150:176` → carga sin error y `List()` lo incluye (la regla no se aplica al leer) | AC2, AC4 |

### 5.2 Tests de integración (router Gin completo + proveedor falso `httptest` + `t.TempDir()`)

Helper (ampliación del de slice 1): `newTestApp(t, opts)` → `dir := t.TempDir()`, `file := filepath.Join(dir, "data", "favorites.json")`, proveedor falso con contador de peticiones, `FileStore` real (o envuelto por un `Persister` con interruptor de fallo `failing atomic.Bool`), router completo. Función `restart()` que construye un **nuevo** `Repository` + router sobre el mismo archivo (simula reinicio del proceso).

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-F-1 | Arranque sin archivo → `GET /favorites` | 200 `{"favorites":[]}`; el archivo **no** se crea por listar | AC2 |
| I-F-2 | `POST {"type":"topic","topicId":"baptism"}` → `GET` → `DELETE /{id}` → `GET` | 201 con `id`,`createdAt`,`name:"Bautismo"`; listado con 1; 204 sin cuerpo; listado vacío | AC2 |
| I-F-3 | Flujo extremo a extremo de versículo: `GET /topics/holy-supper/verses?version=nvi`, tomar `verses[0]`, añadir `"type":"verse"`, `POST` | 201; el favorito tiene exactamente `book/chapter/verse/text/version` del versículo; luego `DELETE` → 204 | AC2 |
| I-F-4 | Duplicado de tema: mismo `POST` dos veces | 1.º 201, 2.º **200** con el mismo `id`; `GET` → 1 registro; el `mtime`/contenido del archivo no cambia en el 2.º | AC2 |
| I-F-5 | Duplicado de versículo (`Juan 15:16`) con `book:"juan"` y luego `book:"Juan"` y texto distinto | 2.º → 200, mismo `id`, `text` original | AC2 |
| I-F-6 | Mismo versículo en `rv1960` y `nvi` | ambos 201, ids distintos, `GET` → 2 | AC2 |
| I-F-7 | **Reinicio**: crear 1 tema + 1 versículo, `restart()`, `GET` | mismos 2 registros, mismos `id`, `createdAt`, orden; `DELETE` tras reinicio funciona y persiste (otro `restart()` → 1) | AC2 |
| I-F-8 | **Listado sin proveedor**: con un proveedor falso que siempre falla (`503`), `GET /favorites`, `POST` y `DELETE`. Después, con un servidor que cierra la conexión sin responder (R5, [`../topics/plan.md`](../topics/plan.md) §13.1), `GET` y `POST` | `GET` 200, `POST` 201 y `DELETE` 204; contador de peticiones al proveedor falso = 0 | AC2 |
| I-F-9 | Errores de entrada vía HTTP: cuerpo `{`, `[]`, sin `type`, `type:"chapter"`, verse sin `text`, `version:"kjv"`, `chapter:"3"`, campo extra | 400 con `INVALID_JSON` / `UNKNOWN_FAVORITE_TYPE` / `VALIDATION_ERROR` según contrato; `GET` sin cambios | AC3 |
| I-F-10 | `{"type":"topic","topicId":"love"}` | 404 `TOPIC_NOT_FOUND`, `details.topicId:"love"` | AC3 |
| I-F-11 | `DELETE /favorites/no-existe` y `DELETE` de un UUID válido inexistente | 404 `FAVORITE_NOT_FOUND` | AC3 |
| I-F-12 | `PUT /favorites/{id}` | 405 `METHOD_NOT_ALLOWED` | AC3 |
| I-F-13 | **AC4 con persister inyectado**: crear A (ok), activar `failing`, `POST` B | 500 `STORAGE_WRITE_FAILED`; `GET` → sólo A; `restart()` → sólo A; desactivar `failing`, `POST` B → 201 | AC4 |
| I-F-14 | **AC4 en borrado**: crear A, activar `failing`, `DELETE A` | 500 `STORAGE_WRITE_FAILED`; `GET` → A sigue; `restart()` → A sigue | AC4 |
| I-F-15 | **AC4 con `FileStore` real (sin mocks), multiplataforma**: crear A (archivo en `dir/data/favorites.json`); luego hacer que el directorio sea inescribible **sin depender de permisos**: renombrar `dir/data` a `dir/data.bak` y crear un **archivo regular** llamado `dir/data` → `POST` B | 500 `STORAGE_WRITE_FAILED` (falla `MkdirAll`/`CreateTemp`); `GET` → sólo A; restaurar el directorio y `restart()` → sólo A, archivo JSON válido | AC4 |
| I-F-16 | Archivo corrupto en disco al construir la app | `NewRepository` devuelve error (la app no arranca) y el archivo no se modifica | AC4 |
| I-F-17 | Duplicado con persister en modo `failing` | 200 con el existente (no se escribe ⇒ no falla) | AC2, AC4 |
| I-F-18 | Todas las respuestas de error (también I-F-19…I-F-23) | cumplen el esquema del sobre de contract §4 | AC3, AC5 |
| I-F-19 | (T-02) `GET /api/v1/favorites/`, `POST /api/v1/favorites/` con un cuerpo válido y `DELETE /api/v1/favorites/` | 404 `ROUTE_NOT_FOUND` en JSON, nunca 301/307, sin cabecera `Location`; la lista y el archivo no cambian | AC3, AC5 |
| I-F-20 | (F-01) `POST` de los bytes `EF BB BF` + `{"type":"topic","topicId":"baptism"}`; después el mismo cuerpo sin BOM; después un cuerpo con dos BOM | 201; 200 con el mismo `id`; 400 `INVALID_JSON` | AC2, AC3 |
| I-F-21 | (F-02) `POST {"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}` | 400 `VALIDATION_ERROR` con `details.fields == [{"field":"verse","issue":"no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}]`; `GET` sin cambios; el archivo no se crea ni se modifica | AC3 |
| I-F-22 | (F-02, propiedad) Para los 5 temas y las dos versiones: cada elemento de `GET /topics/{id}/verses`, con `"type":"verse"` añadido → `POST` | 66 × `201` (33 tuplas distintas × 2 versiones; el catálogo no tiene referencias solapadas). Repetir todo → 66 × `200` con los mismos `id`. Todo versículo que devuelve la API se puede guardar | AC1, AC2 |
| I-F-23 | (F-02) Arranque con un archivo que ya contiene un favorito de versículo fuera del catálogo (`Salmos 150:176`, creado antes de la regla) | La app arranca; `GET` lo lista; `POST` idéntico → 400 `VALIDATION_ERROR` (la validación va antes que la detección de duplicados); `DELETE /{id}` → 204 y `restart()` confirma el borrado | AC2, AC4 |

### 5.3 Pruebas manuales (curl)

Con `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build`. En Windows usar `curl.exe` y comillas dobles escapadas, o un archivo con `--data @body.json` creado como en M-F-11 (F-01).

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-F-1 | `curl -s localhost:8080/api/v1/favorites` | `{"favorites":[]}` | AC2 |
| M-F-2 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"topic","topicId":"baptism"}'` | 201 | AC2 |
| M-F-3 | repetir M-F-2 | **200**, mismo `id` | AC2 |
| M-F-4 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}'` y lo mismo con `"version":"nvi"` | 201 y 201 (dos favoritos) | AC2 |
| M-F-5 | `docker compose restart api` → `curl -s localhost:8080/api/v1/favorites` | los 3 favoritos con los mismos ids | AC2 |
| M-F-6 | `curl -si -X DELETE localhost:8080/api/v1/favorites/<id>` y repetir | 204, luego 404 `FAVORITE_NOT_FOUND` | AC2, AC3 |
| M-F-7 | `docker compose stop fakeprovider` → `GET /favorites` | 200 con la lista (proveedor no necesario) | AC2 |
| M-F-8 | `-d '{"type":"x"}'`, `-d '{'`, `-d '{"type":"topic","topicId":"love"}'`, verse con `"version":"kjv"` | 400 `UNKNOWN_FAVORITE_TYPE`, 400 `INVALID_JSON`, 404 `TOPIC_NOT_FOUND`, 400 `VALIDATION_ERROR` | AC3 |
| M-F-9 | **AC4**: `docker compose exec -u root api chmod 0555 /data` → `POST` nuevo favorito → `GET` → `docker compose exec -u root api chmod 0755 /data` → `POST` de nuevo | 500 `STORAGE_WRITE_FAILED`; `GET` muestra la lista previa intacta; tras restaurar permisos el `POST` da 201 | AC4 |
| M-F-10 | Con Go: `FAVORITES_FILE=./tmp/fav.json go run ./cmd/api`, crear favoritos, `Ctrl+C`, volver a arrancar, listar | persisten | AC2, AC5 |
| M-F-11 | (F-01, Windows PowerShell 5.1) `'{"type":"topic","topicId":"election"}' \| Set-Content -Encoding utf8 body.json` → `curl.exe -si -X POST localhost:8080/api/v1/favorites --data "@body.json"` | 201 (el BOM que escribe `Set-Content -Encoding utf8` se ignora); repetir → 200 | AC2, AC5 |
| M-F-12 | (F-02) `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}'` | 400 `VALIDATION_ERROR`, entrada `field:"verse"` con el mensaje del contrato §2.5 | AC3 |
| M-F-13 | (T-02) `curl -si -X POST localhost:8080/api/v1/favorites/ -d '{"type":"topic","topicId":"soul"}'` | 404 `ROUTE_NOT_FOUND` en JSON, sin `307` ni `Location` | AC5 |

(Alternativa a M-F-9 sin `chmod`: arrancar con un volumen montado en sólo lectura `-v favorites-data:/data:ro` después de haber creado favoritos: el listado funciona y cualquier `POST` nuevo devuelve 500 `STORAGE_WRITE_FAILED`.)

## 6. Tareas de implementación (en orden)

1. `feat(favorites): model and natural key` — `model.go` (+ U-F-1).
2. `feat(favorites): request decoding and validation` — `decode.go` (+ U-F-2…U-F-9). Requiere `bible.LookupBook` del slice 1.
3. `feat(favorites): atomic JSON file store` — `store.go` con costura `fileSystem` (+ U-F-10…U-F-14).
4. `feat(favorites): repository with persist-then-commit` — `repository.go` (+ U-F-15…U-F-23, con `-race` en Linux/Docker).
5. `feat(favorites): HTTP handlers` — `handler.go`, cableado en `internal/app` y `cmd/api` (+ carga al arrancar, salida 1 si archivo corrupto).
6. `test(favorites): router integration tests` — I-F-1…I-F-18.
7. `chore(docker): data volume for favorites` — Dockerfile (`/data`, `VOLUME`, `FAVORITES_FILE`), compose (volumen con nombre). Verificar M-F-5 y M-F-9.
8. `docs: README favorites and manual test guide` — secciones §4.7 y tabla §5.3.

Cada paso deja `go build ./... && go vet ./... && go test ./...` en verde.

### 6.1 Ronda de correcciones tras la revisión `ae3e553`

Commits `fix:` que citan el ID del hallazgo. Requisito previo: la tarea 15 de `docs/topics/plan.md` §6.1 (`Catalog.HasVerse`).

9. `fix(favorites): ignore a leading UTF-8 BOM in request bodies (F-01)` — paso 2 de §4.5; añadir U-F-24 e I-F-20.
10. `fix(favorites): accept only verses returned by the API (F-02)` — `CatalogLookup` (§4.2), paso 7 de §4.5, `RegisterRoutes`/`app` (§8). Actualizar los fixtures de versículo a referencias del catálogo; añadir U-F-25…U-F-27 e I-F-21…I-F-23.
11. `test(favorites): no redirect on trailing slash (T-02)` — I-F-19; la configuración va en la tarea 13 de topics.
12. README (con T-04/T-05, en el commit `docs:`/`fix:` del Worker) — ejemplos con `Juan 15:16`, creación de cuerpos en PowerShell (§4.7) y M-F-11…M-F-13.

## 7. Definición de terminado

- [ ] Endpoints, estados (201 nuevo / 200 duplicado / 204 borrado), `code` y formas coinciden con `docs/contract.md` §2.4–2.6, §3, §5, §7.
- [ ] Los esquemas JSON del contrato están reflejados en la validación; cada restricción tiene al menos un test.
- [ ] El paquete `favorites` no importa `bibleapi` ni `topics`; I-F-8 demuestra 0 llamadas al proveedor.
- [ ] F-02: un versículo fuera del catálogo da `400 VALIDATION_ERROR` con la entrada exacta del contrato §2.5 (U-F-25, U-F-26, I-F-21). Todo versículo devuelto por `GET /topics/{id}/verses` se puede guardar (I-F-22). Los favoritos antiguos fuera del catálogo se cargan, se listan y se borran (U-F-27, I-F-23). Hay una aserción de compilación `var _ favorites.CatalogLookup = (*topics.Catalog)(nil)` en `internal/app`.
- [ ] F-01: un BOM UTF-8 inicial se ignora (U-F-24, I-F-20, M-F-11).
- [ ] T-02: `/api/v1/favorites/` con cualquier método → `404 ROUTE_NOT_FOUND` en JSON (I-F-19, M-F-13).
- [ ] Escritura atómica (temporal en el mismo dir + `Sync` + `Rename`) y estado en memoria modificado sólo tras persistir; I-F-13, I-F-14 y I-F-15 pasan.
- [ ] Reinicio conserva ids, orden y contenido (I-F-7); archivo ausente → lista vacía; archivo corrupto → no arranca.
- [ ] Todos los tests U-F-* e I-F-* existen (con su ID en el nombre o comentario) y pasan sin red; `go test -race ./...` pasa en Linux/Docker.
- [ ] Imagen Docker corre como usuario no root y persiste en el volumen `/data`; M-F-1…M-F-9 y M-F-11…M-F-13 verificados.
- [ ] README actualizado (favoritos, persistencia, variables, guía manual) y ejecutable desde un clon limpio.
- [ ] Commits pequeños con identidad `Worker Agent` y prefijos de `AGENTS.md`.

## 8. Dependencia con el slice de temas (F-02)

Desde F-02, favoritos **lee el catálogo de temas** para dos cosas: comprobar que un `topicId` existe (E6, ya antes) y comprobar que un versículo pertenece a alguna referencia (E17, nuevo). La dependencia se resuelve **por interfaz en el consumidor**, sin ciclo de importación:

```
cmd/api ──► internal/app ──► internal/favorites ──► internal/bible, internal/apierr
                  │                  ▲ (interfaz CatalogLookup, definida en favorites)
                  │                  ┆ satisfecha estructuralmente, sin import
                  └────────► internal/topics ──► internal/bible, internal/bibleapi, internal/apierr
```

- `favorites` declara `CatalogLookup` (§4.2) y **no importa** `topics`. Tampoco importa `bibleapi`, de modo que guardar, listar y borrar siguen sin poder llamar al proveedor.
- `topics` implementa `TopicName` y `HasVerse` en `*Catalog` (`docs/topics/plan.md` §5.2) y **no importa** `favorites`. Go satisface interfaces de forma estructural, así que no hace falta ninguna referencia de `topics` a `favorites`.
- Ambos dependen sólo del núcleo compartido `bible` (registro de libros y versiones), que no importa a ninguno de los dos. `HasVerse` recibe un `bible.Book`, el mismo tipo que devuelve `bible.LookupBook` en la decodificación.
- `internal/app`, la raíz de composición que ya importa ambos paquetes, recibe `*topics.Catalog` en `Deps.Catalog` y lo pasa a `favorites.RegisterRoutes(v1, repo, d.Catalog)`. La aserción `var _ favorites.CatalogLookup = (*topics.Catalog)(nil)` vive en `internal/app` (o en uno de sus tests), nunca en `topics` ni en `favorites`, porque allí crearía el import que se quiere evitar.
- El catálogo es inmutable tras `LoadCatalog()` y se comparte entre goroutines sin locks.
- Orden de implementación: `topics.Catalog.HasVerse` (topics §6.1, tarea 15) antes que la tarea 10 de §6.1.

## 9. Cambios tras la revisión (ae3e553)

Revisión: [`review.md`](review.md), veredicto «Aprobado con observaciones», sin bloqueantes. Decisiones incorporadas a este plan y al [contrato](../contract.md):

| ID | Decisión | Dónde |
|---|---|---|
| F-01 | La decodificación del cuerpo ignora **un** BOM UTF-8 inicial (`EF BB BF`), como permite RFC 8259 §8.1. Dos BOM, un BOM tras espacios, sólo el BOM o UTF-16 → `400 INVALID_JSON`. El README indicará cómo crear cuerpos en PowerShell. La sugerencia opcional de rechazar UTF-8 inválido **no** se adopta en esta ronda. | §3 (decisión 10), §4.5 (paso 2), §4.7, §6.1 (tarea 9), U-F-24, I-F-20, M-F-11; contrato §1, §3 y E1 |
| F-02 | Se adopta la corrección sugerida: un favorito de versículo sólo se acepta si (`book`, `chapter`, `verse`) cae dentro de una referencia del catálogo embebido, de cualquier tema. Si no → `400 VALIDATION_ERROR` con la entrada `{"field":"verse","issue":"no es un versículo devuelto por la API: {Libro} {capítulo}:{versículo} no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`. Sólo se evalúa si `book`/`chapter`/`verse` no tienen otra incidencia, y se acumula con las demás. El `text` del cliente se sigue aceptando tal cual. Funciona sin red. Se aplica sólo al crear. Los ejemplos pasan de `Juan 3:16` a `Juan 15:16`. | §2, §3 (decisiones 3 y 9), §4.1, §4.2, §4.4, §4.5 (paso 7), §4.6, §4.7, §5 (fixtures), §6.1 (tarea 10), §8, U-F-25…U-F-27, I-F-21…I-F-23, M-F-4, M-F-12; contrato §2.3, §2.5, §3, §5 (E17) y §7 |
| T-02 (compartido) | Sin redirecciones de barra final: `/api/v1/favorites/` → `404 ROUTE_NOT_FOUND` en JSON. La configuración del router está en `docs/topics/plan.md` §5.5; aquí sólo se añaden las pruebas. | §3 (decisión 11), §6.1 (tarea 11), I-F-19, M-F-13; contrato §1 y E14 |

T-01 y T-03 sólo afectan al slice de temas ([`../topics/plan.md`](../topics/plan.md) §9). T-04 y T-05 sólo afectan al README y los corrige el Worker sin cambios de plan.

**T-12 (compartido, 2026-12-18).** Revisión de topics `50c4624`: I-F-8 describe ahora lo que hace su test desde `49b4bd1`, según la regla R5 de [`../topics/plan.md`](../topics/plan.md) §13.1. No hay ninguna tarea nueva en este slice.
