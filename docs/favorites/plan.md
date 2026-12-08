# Slice 2 · Favoritos con persistencia en archivo JSON

Autor: Planner Agent. Estado: listo para implementar **después** del slice 1 (`docs/topics/plan.md`). Contrato: [`docs/contract.md`](../contract.md).

## 1. Objetivo

Permitir guardar como favorito un **tema del catálogo** o un **versículo devuelto por la API**, listar todos y eliminar cualquiera por ID, en una única lista local persistida en un archivo JSON que sobrevive a reinicios, funciona sin el proveedor, no admite duplicados y, ante un fallo de escritura, informa al cliente y conserva intactos los favoritos previos.

Criterios cubiertos: **AC2**, **AC3** (parte de favoritos), **AC4**, **AC5** (parte de contrato/README/Docker).

## 2. Alcance

Dentro:

- `GET /api/v1/favorites`, `POST /api/v1/favorites`, `DELETE /api/v1/favorites/{id}`.
- Paquete `internal/favorites` (modelo, validación, repositorio en memoria + persistencia atómica, handler).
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
{"type":"verse","book":"Juan","chapter":3,"verse":16,"text":"[rv1960] Juan 3:16 — texto de prueba","version":"rv1960"}
```

Decisiones clave (normativas, ya reflejadas en el contrato):

1. **Duplicados**: clave natural `topic:{topicId}` o `verse:{bookName canónico}:{chapter}:{verse}:{version}`. Si ya existe → **`200 OK` con el registro existente sin modificar**, sin escritura en disco. Nuevo → `201 Created`. El cliente distingue “creado” de “ya existía” por el estado. `text` no forma parte de la clave (reenviar con otro texto no crea ni actualiza nada).
2. **Mismo versículo en `rv1960` y `nvi` = dos favoritos** (la versión forma parte de la clave).
3. **El servidor confía en el `text` enviado** por el cliente (validado no vacío, ≤ 2000 caracteres, recortado) y **no consulta al proveedor**: guardar, listar y borrar funcionan con Bible API caída. Riesgo aceptado: un cliente podría guardar un texto que no coincide con la Biblia; es su lista local, sin autenticación ni multiusuario, por lo que no hay superficie de abuso relevante.
4. `book` se acepta como nombre canónico o slug (case-insensitive, vía `bible.LookupBook`) y se guarda como nombre canónico; así `"juan"` y `"Juan"` son el mismo favorito.
5. `topicId` inexistente → `404 TOPIC_NOT_FOUND` (mismo código que en `/topics/{id}/verses`). El favorito de tema guarda `name` (copia del catálogo).
6. IDs: UUID v4 (`crypto/rand`, sin dependencias), generados por el servidor, persistidos → estables entre reinicios. `createdAt` en UTC RFC 3339 (segundos).
7. **AC4**: escritura atómica (temporal + `Sync` + `Rename`) y **cambio en memoria sólo después de persistir con éxito** (equivale a rollback: el estado en memoria nunca diverge del disco). Fallo → `500 STORAGE_WRITE_FAILED`.
8. Archivo inexistente al arrancar → lista vacía. Archivo corrupto → el proceso no arranca (no se sobrescribe información que no se pudo leer).

## 4. Diseño

### 4.1 Paquetes y archivos

```
internal/favorites/model.go        // Favorite, Type, clave natural
internal/favorites/decode.go       // decodificación + validación del cuerpo → CreateInput o *apierr.Error
internal/favorites/store.go        // Persister interface + FileStore (lectura y escritura atómica)
internal/favorites/repository.go   // Repository: estado en memoria + mutex + persistencia
internal/favorites/handler.go      // RegisterRoutes(rg, repo, topics TopicLookup)
internal/favorites/*_test.go
internal/app/router.go             // Deps.Favorites, Deps.Topics lookup
internal/app/router_test.go        // integración (ampliada)
cmd/api/main.go                    // favorites.NewFileStore(cfg.FavoritesFile) + favorites.NewRepository(...)
```

Dependencias entre paquetes: `favorites` importa `bible` y `apierr`; **no** importa `topics` ni `bibleapi` (la ausencia de `bibleapi` garantiza por construcción que el listado no llama al proveedor). La validación de temas se hace con una interfaz definida en `favorites` y satisfecha por `*topics.Catalog`.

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
func (f Favorite) Key() string // "topic:baptism" | "verse:Juan:3:16:rv1960"

type TopicLookup interface { TopicName(id string) (string, bool) }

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

1. `http.MaxBytesReader(w, body, 64<<10)`; leer todo. `*http.MaxBytesError` → `413 PAYLOAD_TOO_LARGE`.
2. `dec := json.NewDecoder(bytes.NewReader(b))`; decodificar en `map[string]json.RawMessage`. Error (vacío, no objeto, sintaxis) → `400 INVALID_JSON`. Tras el objeto, `dec.More()`/token extra → `INVALID_JSON`.
3. `type`: ausente, `null`, no string o ∉ {`topic`,`verse`} → `400 UNKNOWN_FAVORITE_TYPE`.
4. Según el tipo, conjunto de claves permitidas (`topic`: `type, topicId`; `verse`: `type, book, chapter, verse, text, version`). Para cada clave **desconocida** → issue `"campo no permitido"`. Para cada clave **requerida** ausente o `null` → issue `"es obligatorio"`. Para cada clave presente, `json.Unmarshal` del `RawMessage` en su tipo Go (`string`/`int`); error de tipo (incluye `"3"`, `3.5`, `3.0`) → issue `"debe ser un entero"`/`"debe ser una cadena"`.
5. Reglas semánticas (sólo si el tipo Go fue correcto):
   - `topicId`: regex `^[a-z][a-z0-9-]{0,63}$`.
   - `book`: `bible.LookupBook` → si no existe, issue `"libro desconocido"`.
   - `chapter`: `1 ≤ chapter ≤ book.Chapters` (si el libro es válido; si no, `1 ≤ chapter ≤ 150`).
   - `verse`: `1 ≤ verse ≤ 176`.
   - `text`: `strings.TrimSpace` no vacío; `utf8.RuneCountInString ≤ 2000`.
   - `version`: `bible.ParseVersion` (exacto: `rv1960`|`nvi`).
6. Si hay issues → `400 VALIDATION_ERROR` con `details.fields` ordenado por `field`.
7. Handler, para `topic`: `TopicLookup.TopicName(topicId)`; no existe → `404 TOPIC_NOT_FOUND` con `details.topicId`.
8. Construir `CreateInput` con `Book = book.Name` (canónico), `Text` recortado.

### 4.6 Handler

- `GET /favorites` → `200 {"favorites": repo.List()}`.
- `POST /favorites` → decodificar/validar → `repo.Add` → `created ? 201 : 200` con el favorito. `*StorageError` → log con causa + `500 STORAGE_WRITE_FAILED` (`message`: `"No se pudo guardar el favorito; los favoritos anteriores se conservan."`).
- `DELETE /favorites/:id` → `repo.Delete`: `nil` → `204` sin cuerpo (`c.Status(204)`); `ErrNotFound` → `404 FAVORITE_NOT_FOUND`; `*StorageError` → `500 STORAGE_WRITE_FAILED`.

### 4.7 Arranque y Docker

- `cmd/api/main.go`: `store := favorites.NewFileStore(cfg.FavoritesFile)`; `repo, err := favorites.NewRepository(store)`; error → `log` + `os.Exit(1)`. Pasar `catalog` como `TopicLookup`.
- `Dockerfile` (etapa `api`): `RUN mkdir -p /data && chown app:app /data`, `ENV FAVORITES_FILE=/data/favorites.json`, `VOLUME ["/data"]` (antes de `USER app`). Un volumen con nombre se inicializa con la propiedad del directorio de la imagen → el usuario no root puede escribir.
- `docker-compose.yml`: servicio `api` con `volumes: ["favorites-data:/data"]` y `volumes: { favorites-data: {} }` a nivel raíz.
- README: sección “Favoritos y persistencia” (ruta del archivo, formato, qué pasa si no existe o está corrupto, cómo reiniciar con `docker compose restart api`, cómo borrar datos con `docker compose down -v`), y pruebas manuales §5.3.

## 5. Plan de pruebas

Sin red. Temporales con `t.TempDir()`. Reloj e IDs inyectados en tests unitarios para aserciones deterministas. Aserciones sobre estado HTTP y `error.code`.

### 5.1 Tests unitarios

| ID | Paquete/archivo | Test | Verifica | AC |
|---|---|---|---|---|
| U-F-1 | model | `Key()` | `topic:baptism`; `verse:Juan:3:16:rv1960`; misma ref en `nvi` → clave distinta | AC2 |
| U-F-2 | decode | topic válido | `CreateInput{Type: topic, TopicID: "baptism"}` | AC2 |
| U-F-3 | decode | verse válido con `book:"juan"` y con `"1-CORINTIOS"` | `Book` canónico `Juan` / `1 Corintios`; `text` recortado | AC2 |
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

### 5.2 Tests de integración (router Gin completo + proveedor falso `httptest` + `t.TempDir()`)

Helper (ampliación del de slice 1): `newTestApp(t, opts)` → `dir := t.TempDir()`, `file := filepath.Join(dir, "data", "favorites.json")`, proveedor falso con contador de peticiones, `FileStore` real (o envuelto por un `Persister` con interruptor de fallo `failing atomic.Bool`), router completo. Función `restart()` que construye un **nuevo** `Repository` + router sobre el mismo archivo (simula reinicio del proceso).

| ID | Escenario | Esperado | AC |
|---|---|---|---|
| I-F-1 | Arranque sin archivo → `GET /favorites` | 200 `{"favorites":[]}`; el archivo **no** se crea por listar | AC2 |
| I-F-2 | `POST {"type":"topic","topicId":"baptism"}` → `GET` → `DELETE /{id}` → `GET` | 201 con `id`,`createdAt`,`name:"Bautismo"`; listado con 1; 204 sin cuerpo; listado vacío | AC2 |
| I-F-3 | Flujo extremo a extremo de versículo: `GET /topics/holy-supper/verses?version=nvi`, tomar `verses[0]`, añadir `"type":"verse"`, `POST` | 201; el favorito tiene exactamente `book/chapter/verse/text/version` del versículo; luego `DELETE` → 204 | AC2 |
| I-F-4 | Duplicado de tema: mismo `POST` dos veces | 1.º 201, 2.º **200** con el mismo `id`; `GET` → 1 registro; el `mtime`/contenido del archivo no cambia en el 2.º | AC2 |
| I-F-5 | Duplicado de versículo con `book:"juan"` y luego `book:"Juan"` y texto distinto | 2.º → 200, mismo `id`, `text` original | AC2 |
| I-F-6 | Mismo versículo en `rv1960` y `nvi` | ambos 201, ids distintos, `GET` → 2 | AC2 |
| I-F-7 | **Reinicio**: crear 1 tema + 1 versículo, `restart()`, `GET` | mismos 2 registros, mismos `id`, `createdAt`, orden; `DELETE` tras reinicio funciona y persiste (otro `restart()` → 1) | AC2 |
| I-F-8 | **Listado sin proveedor**: proveedor falso cerrado (o base URL inválida) → `GET /favorites`, `POST` y `DELETE` | 200/201/204; contador de peticiones al proveedor = 0 | AC2 |
| I-F-9 | Errores de entrada vía HTTP: cuerpo `{`, `[]`, sin `type`, `type:"chapter"`, verse sin `text`, `version:"kjv"`, `chapter:"3"`, campo extra | 400 con `INVALID_JSON` / `UNKNOWN_FAVORITE_TYPE` / `VALIDATION_ERROR` según contrato; `GET` sin cambios | AC3 |
| I-F-10 | `{"type":"topic","topicId":"love"}` | 404 `TOPIC_NOT_FOUND`, `details.topicId:"love"` | AC3 |
| I-F-11 | `DELETE /favorites/no-existe` y `DELETE` de un UUID válido inexistente | 404 `FAVORITE_NOT_FOUND` | AC3 |
| I-F-12 | `PUT /favorites/{id}` | 405 `METHOD_NOT_ALLOWED` | AC3 |
| I-F-13 | **AC4 con persister inyectado**: crear A (ok), activar `failing`, `POST` B | 500 `STORAGE_WRITE_FAILED`; `GET` → sólo A; `restart()` → sólo A; desactivar `failing`, `POST` B → 201 | AC4 |
| I-F-14 | **AC4 en borrado**: crear A, activar `failing`, `DELETE A` | 500 `STORAGE_WRITE_FAILED`; `GET` → A sigue; `restart()` → A sigue | AC4 |
| I-F-15 | **AC4 con `FileStore` real (sin mocks), multiplataforma**: crear A (archivo en `dir/data/favorites.json`); luego hacer que el directorio sea inescribible **sin depender de permisos**: renombrar `dir/data` a `dir/data.bak` y crear un **archivo regular** llamado `dir/data` → `POST` B | 500 `STORAGE_WRITE_FAILED` (falla `MkdirAll`/`CreateTemp`); `GET` → sólo A; restaurar el directorio y `restart()` → sólo A, archivo JSON válido | AC4 |
| I-F-16 | Archivo corrupto en disco al construir la app | `NewRepository` devuelve error (la app no arranca) y el archivo no se modifica | AC4 |
| I-F-17 | Duplicado con persister en modo `failing` | 200 con el existente (no se escribe ⇒ no falla) | AC2, AC4 |
| I-F-18 | Todas las respuestas de error | cumplen el esquema del sobre de contract §4 | AC3, AC5 |

### 5.3 Pruebas manuales (curl)

Con `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build`. En Windows usar `curl.exe` y comillas dobles escapadas, o un archivo con `--data @body.json`.

| # | Comando | Esperado | AC |
|---|---|---|---|
| M-F-1 | `curl -s localhost:8080/api/v1/favorites` | `{"favorites":[]}` | AC2 |
| M-F-2 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"topic","topicId":"baptism"}'` | 201 | AC2 |
| M-F-3 | repetir M-F-2 | **200**, mismo `id` | AC2 |
| M-F-4 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"verse","book":"Juan","chapter":3,"verse":16,"text":"[rv1960] Juan 3:16 — texto de prueba","version":"rv1960"}'` y lo mismo con `"version":"nvi"` | 201 y 201 (dos favoritos) | AC2 |
| M-F-5 | `docker compose restart api` → `curl -s localhost:8080/api/v1/favorites` | los 3 favoritos con los mismos ids | AC2 |
| M-F-6 | `curl -si -X DELETE localhost:8080/api/v1/favorites/<id>` y repetir | 204, luego 404 `FAVORITE_NOT_FOUND` | AC2, AC3 |
| M-F-7 | `docker compose stop fakeprovider` → `GET /favorites` | 200 con la lista (proveedor no necesario) | AC2 |
| M-F-8 | `-d '{"type":"x"}'`, `-d '{'`, `-d '{"type":"topic","topicId":"love"}'`, verse con `"version":"kjv"` | 400 `UNKNOWN_FAVORITE_TYPE`, 400 `INVALID_JSON`, 404 `TOPIC_NOT_FOUND`, 400 `VALIDATION_ERROR` | AC3 |
| M-F-9 | **AC4**: `docker compose exec -u root api chmod 0555 /data` → `POST` nuevo favorito → `GET` → `docker compose exec -u root api chmod 0755 /data` → `POST` de nuevo | 500 `STORAGE_WRITE_FAILED`; `GET` muestra la lista previa intacta; tras restaurar permisos el `POST` da 201 | AC4 |
| M-F-10 | Con Go: `FAVORITES_FILE=./tmp/fav.json go run ./cmd/api`, crear favoritos, `Ctrl+C`, volver a arrancar, listar | persisten | AC2, AC5 |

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

## 7. Definición de terminado

- [ ] Endpoints, estados (201 nuevo / 200 duplicado / 204 borrado), `code` y formas coinciden con `docs/contract.md` §2.4–2.6, §3, §5, §7.
- [ ] Los esquemas JSON del contrato están reflejados en la validación; cada restricción tiene al menos un test.
- [ ] El paquete `favorites` no importa `bibleapi` ni `topics`; I-F-8 demuestra 0 llamadas al proveedor.
- [ ] Escritura atómica (temporal en el mismo dir + `Sync` + `Rename`) y estado en memoria modificado sólo tras persistir; I-F-13, I-F-14 y I-F-15 pasan.
- [ ] Reinicio conserva ids, orden y contenido (I-F-7); archivo ausente → lista vacía; archivo corrupto → no arranca.
- [ ] Todos los tests U-F-* e I-F-* existen (con su ID en el nombre o comentario) y pasan sin red; `go test -race ./...` pasa en Linux/Docker.
- [ ] Imagen Docker corre como usuario no root y persiste en el volumen `/data`; M-F-1…M-F-9 verificados.
- [ ] README actualizado (favoritos, persistencia, variables, guía manual) y ejecutable desde un clon limpio.
- [ ] Commits pequeños con identidad `Worker Agent` y prefijos de `AGENTS.md`.
