# Contrato HTTP común · API Bíblica

Autor: Planner Agent. Fuente de verdad del comportamiento HTTP para ambos slices (`docs/topics/plan.md`, `docs/favorites/plan.md`). El Worker implementa exactamente esto; el Reviewer verifica contra esto (AC5). Cualquier cambio de contrato se hace primero aquí, con commit `plan:`.

## 1. Convenciones generales

| Aspecto | Decisión |
|---|---|
| Base path | `/api/v1` (todos los recursos de negocio). `GET /health` queda fuera del base path. |
| Formato | JSON UTF-8. Respuestas con `Content-Type: application/json; charset=utf-8` (salvo `204`, sin cuerpo). |
| Nombres de campos | `camelCase`. |
| Idioma | Mensajes de error (`message`) en español. Códigos de error (`code`) en `UPPER_SNAKE_CASE`, estables, en inglés. |
| Versiones bíblicas | `rv1960` (por defecto) y `nvi`. Comparación **exacta y sensible a mayúsculas**: `NVI`, `nvi ` o `kjv` son inválidas. |
| Autenticación | Ninguna. |
| Cuerpo de petición | Sólo `POST /api/v1/favorites`. No se exige `Content-Type`; el cuerpo se interpreta siempre como JSON en UTF-8. Límite: 64 KiB, contados sobre los bytes recibidos. |
| BOM en el cuerpo (F-01) | Si el cuerpo empieza por un BOM UTF-8 (bytes `EF BB BF`), el servidor **ignora ese único BOM** y decodifica el resto (RFC 8259 §8.1 permite al parser ignorarlo). Sólo se ignora un BOM y sólo en el byte 0: un segundo BOM, un BOM precedido de espacios, un cuerpo que sólo contiene el BOM o un cuerpo UTF-16 (BOM `FF FE` / `FE FF`) → `400 INVALID_JSON`. El BOM cuenta para el límite de 64 KiB. |
| Rutas desconocidas | `404 ROUTE_NOT_FOUND`. Método no permitido en ruta existente: `405 METHOD_NOT_ALLOWED`. |
| Redirecciones (T-02) | **Ninguna.** Las rutas se comparan de forma exacta: distinguen mayúsculas y no admiten barra final. `/api/v1/topics/`, `/api/v1/topics/soul/verses/`, `/health/`, `/api/v1/favorites/` (con cualquier método) o `/API/v1/topics` → `404 ROUTE_NOT_FOUND` con el sobre JSON. Nunca se responde `301`/`307`/`308` ni se envía cabecera `Location`. Los valores de parámetros no son parte de la ruta: `/api/v1/topics/SOUL/verses` sí casa con la ruta y responde `404 TOPIC_NOT_FOUND` (E6). |
| Pánicos | Se recuperan y responden `500 INTERNAL_ERROR` con el sobre común (nunca HTML ni texto plano). |

## 2. Endpoints

| Método | Ruta | Éxito | Llama al proveedor | Slice |
|---|---|---|---|---|
| `GET` | `/health` | `200` | No | topics (base) |
| `GET` | `/api/v1/topics` | `200` | No | topics |
| `GET` | `/api/v1/topics/{topicId}/verses?version=` | `200` | Sí | topics |
| `GET` | `/api/v1/favorites` | `200` | **No** | favorites |
| `POST` | `/api/v1/favorites` | `201` nuevo / `200` duplicado | **No** | favorites |
| `DELETE` | `/api/v1/favorites/{id}` | `204` | **No** | favorites |

### 2.1 `GET /health`

Indica que el proceso está vivo. No consulta al proveedor ni al disco.

```http
HTTP/1.1 200 OK
{"status":"ok"}
```

### 2.2 `GET /api/v1/topics`

Lista el catálogo local (embebido en el binario). Orden fijo: `soul`, `election`, `baptism`, `holy-supper`, `clothing`. Cada referencia incluye el libro (nombre canónico en español), capítulo, rango de versículos y una etiqueta legible.

```http
HTTP/1.1 200 OK
{
  "topics": [
    {
      "id": "holy-supper",
      "name": "Santa Cena",
      "references": [
        { "book": "1 Corintios", "chapter": 11, "verseStart": 23, "verseEnd": 26, "label": "1 Corintios 11:23-26" },
        { "book": "Lucas",       "chapter": 22, "verseStart": 19, "verseEnd": 20, "label": "Lucas 22:19-20" }
      ]
    }
  ]
}
```

(El ejemplo muestra un solo tema recortado; la respuesta real trae los cinco con todas sus referencias. El catálogo completo está en `docs/topics/plan.md` §4.2.)

### 2.3 `GET /api/v1/topics/{topicId}/verses?version={rv1960|nvi}`

- `topicId`: uno de `soul`, `election`, `baptism`, `holy-supper`, `clothing`.
- `version`: opcional. **Ausente** → `rv1960`. Presente con valor `rv1960` o `nvi` → esa versión. Presente con cualquier otro valor (incluido vacío `?version=`) → `400 INVALID_VERSION`.
- Orden de validación: primero `topicId` (→ `404 TOPIC_NOT_FOUND`), después `version` (→ `400 INVALID_VERSION`). En ambos casos **no** se llama al proveedor.
- Se consultan **todas** las referencias del tema en paralelo con un plazo total (`BIBLE_API_TIMEOUT`). **Política todo-o-nada**: si cualquier referencia falla, la petición completa falla (`502`/`504`) y no se devuelve una lista parcial.
- **Rango exacto (T-01)**: para cada referencia `from..to` del catálogo, el proveedor debe devolver **exactamente** los versículos `from, from+1, …, to`: ni huecos, ni versículos de más, ni números repetidos. Una respuesta **objeto** cuenta como **un único versículo**, así que sólo es válida para una referencia de un versículo (`from == to`). Un rango incompleto o inexacto es un fallo del proveedor: la petición completa responde `502 PROVIDER_ERROR` con `details.reason = "invalid_payload"` (E9). Nunca se devuelve `200` con menos versículos de los del catálogo.
- Orden de `verses`: orden de las referencias en el catálogo y, dentro de cada referencia, número de versículo ascendente.
- `rv1960` y `nvi` devuelven **exactamente las mismas referencias** (mismas tuplas libro/capítulo/versículo); sólo cambian `text` y `version`. La regla de rango exacto garantiza esto: si una versión no trae todos los versículos, la respuesta es `502`, no una lista distinta.
- Cada elemento de `verses` tiene la misma forma que el cuerpo de un favorito de tipo `verse` (sin `type`), de modo que el cliente puede guardarlo añadiendo `"type":"verse"`. Todos esos versículos están en el catálogo, por lo que siempre cumplen la regla de pertenencia de §2.5 (F-02).

```http
GET /api/v1/topics/holy-supper/verses?version=nvi

HTTP/1.1 200 OK
{
  "topic":   { "id": "holy-supper", "name": "Santa Cena" },
  "version": "nvi",
  "verses": [
    { "book": "1 Corintios", "chapter": 11, "verse": 23, "text": "[nvi] 1 Corintios 11:23 — texto de prueba", "version": "nvi" },
    { "book": "1 Corintios", "chapter": 11, "verse": 24, "text": "[nvi] 1 Corintios 11:24 — texto de prueba", "version": "nvi" },
    { "book": "Lucas",       "chapter": 22, "verse": 19, "text": "[nvi] Lucas 22:19 — texto de prueba",       "version": "nvi" }
  ]
}
```

(Textos de ejemplo = marcadores del proveedor falso; con el proveedor real `text` es el texto bíblico devuelto por Bible API, con espacios en blanco colapsados.)

### 2.4 `GET /api/v1/favorites`

Devuelve la lista local completa en orden de creación (más antiguo primero). Lista vacía → `{"favorites": []}` (nunca `null`). Funciona aunque Bible API esté caída: **jamás** llama al proveedor.

```http
HTTP/1.1 200 OK
{
  "favorites": [
    {
      "id": "3f1c9a2e-8b4d-4c6a-9f10-2d7e5b8a1c34",
      "type": "topic",
      "createdAt": "2026-12-07T18:00:00Z",
      "topicId": "baptism",
      "name": "Bautismo"
    },
    {
      "id": "b7e2d4f1-0a9c-4e3b-8d21-6c5f9e7a3b02",
      "type": "verse",
      "createdAt": "2026-12-07T18:01:00Z",
      "book": "Juan",
      "chapter": 15,
      "verse": 16,
      "text": "[rv1960] Juan 15:16 — texto de prueba",
      "version": "rv1960"
    }
  ]
}
```

### 2.5 `POST /api/v1/favorites`

Cuerpo: ver esquemas JSON en §3. Respuestas:

| Caso | Estado | Cuerpo |
|---|---|---|
| Favorito nuevo | `201 Created` | El favorito creado (con `id`, `createdAt`). |
| Duplicado (ya existe la misma clave natural) | `200 OK` | El favorito **existente**, sin modificar (mismo `id`, `createdAt` y `text` originales). No se escribe en disco. |

Clave natural para detectar duplicados:

- `topic`: `topicId`.
- `verse`: (`book` canónico, `chapter`, `verse`, `version`). El `text` **no** forma parte de la clave. La misma referencia en `rv1960` y en `nvi` son **dos favoritos distintos**.

Ejemplo tema:

```http
POST /api/v1/favorites
{"type":"topic","topicId":"baptism"}

HTTP/1.1 201 Created
{"id":"3f1c9a2e-8b4d-4c6a-9f10-2d7e5b8a1c34","type":"topic","createdAt":"2026-12-07T18:00:00Z","topicId":"baptism","name":"Bautismo"}
```

Ejemplo versículo (Juan 15:16 pertenece a la referencia `Juan 15:16` del tema `election`):

```http
POST /api/v1/favorites
{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}

HTTP/1.1 201 Created
{"id":"b7e2d4f1-0a9c-4e3b-8d21-6c5f9e7a3b02","type":"verse","createdAt":"2026-12-07T18:01:00Z","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}
```

Repetir exactamente la misma petición de versículo → `200 OK` con el mismo `id` `b7e2d4f1-…`.

Ejemplo de versículo que la API nunca devuelve (F-02):

```http
POST /api/v1/favorites
{"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}

HTTP/1.1 400 Bad Request
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "La solicitud contiene campos inválidos.",
    "details": {
      "fields": [
        { "field": "verse", "issue": "no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)" }
      ]
    }
  }
}
```

Reglas del servidor (normativas):

- **Sólo versículos devueltos por la API (F-02)**: la tupla (`book`, `chapter`, `verse`) debe caer dentro de alguna referencia del **catálogo embebido** de cualquier tema, es decir, debe existir una referencia con el mismo libro y capítulo y `from ≤ verse ≤ to` (catálogo en `docs/topics/plan.md` §4.2). Es exactamente el conjunto de versículos que puede devolver `GET /api/v1/topics/{topicId}/verses`, en cualquiera de las dos versiones. La comprobación es local, sin red: guardar sigue funcionando con Bible API caída.
  - Si no se cumple → `400 VALIDATION_ERROR` con **una** entrada en `details.fields`, en el campo `verse`:
    `{"field":"verse","issue":"no es un versículo devuelto por la API: {Libro} {capítulo}:{versículo} no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, donde `{Libro}` es el nombre canónico (aunque el cliente haya enviado el slug), p. ej. `Juan 3:16`, `Salmos 150:176` o `1 Corintios 11:27`.
  - Precedencia: la regla sólo se evalúa si `book`, `chapter` y `verse` **no tienen ninguna otra incidencia** (libro conocido, capítulo dentro del libro, versículo entre 1 y 176). Así un campo nunca recibe dos entradas, y un libro desconocido o un capítulo fuera de rango no generan además la entrada de catálogo. Las incidencias de `text`, `version` y de campos desconocidos no impiden la comprobación: todas se acumulan en el mismo `VALIDATION_ERROR`, ordenadas por nombre de campo.
  - La regla se aplica **sólo al crear**. Los favoritos ya guardados que no la cumplan (creados antes de esta regla) se cargan, se listan y se pueden borrar con normalidad; el archivo no se considera corrupto. Reenviar uno de ellos responde `400` (la validación va antes que la detección de duplicados).
- **Confianza en el texto del cliente**: el servidor guarda el `text` enviado tal cual (validado: no vacío tras recortar espacios, ≤ 2000 caracteres; se guarda recortado). **No** vuelve a consultar Bible API ni compara el texto con el proveedor, para que guardar funcione aunque el proveedor esté caído. Se documenta como decisión consciente: el favorito es una “nota” del usuario de lo que la API le devolvió. Lo que sí se restringe es la referencia (regla anterior).
- `book` se acepta como nombre canónico (`"1 Corintios"`, `"Génesis"`) o como slug del proveedor (`"1-corintios"`, `"genesis"`), sin distinguir mayúsculas; se **guarda y devuelve siempre el nombre canónico**. Libro desconocido → `400 VALIDATION_ERROR`.
- `chapter` debe estar entre 1 y el número de capítulos del libro (según el registro de libros, ver `docs/topics/plan.md` §4.1). `verse` entre 1 y 176. Ambas comprobaciones se hacen antes que la regla de catálogo.
- `text` se guarda recortado (`strings.TrimSpace`).
- `topicId` con formato válido pero inexistente en el catálogo → `404 TOPIC_NOT_FOUND`. El favorito de tema guarda una copia del `name` del tema.
- `id`: UUID v4 generado por el servidor (`crypto/rand`), estable para siempre (persistido). `createdAt`: RFC 3339 en UTC, precisión de segundos.
- Campos desconocidos → `400 VALIDATION_ERROR` (los esquemas usan `additionalProperties: false`).

### 2.6 `DELETE /api/v1/favorites/{id}`

| Caso | Estado |
|---|---|
| Existe y se borró y persistió | `204 No Content` (sin cuerpo) |
| No existe (incluye IDs con formato no UUID: los IDs son opacos) | `404 FAVORITE_NOT_FOUND` |
| Falla la escritura del archivo | `500 STORAGE_WRITE_FAILED`; el favorito **sigue existiendo** en memoria y en disco. |

## 3. Esquemas JSON (draft 2020-12) para crear favoritos

Esquema único del cuerpo de `POST /api/v1/favorites` con discriminador `type`. El Worker puede copiarlo a `docs/schemas/favorite-create.schema.json` si lo desea, pero la validación en Go es manual (no se requiere librería de JSON Schema); los tests deben cubrir cada restricción.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://innovasis-bible-api.local/schemas/favorite-create.json",
  "title": "Crear favorito",
  "type": "object",
  "required": ["type"],
  "properties": {
    "type": { "enum": ["topic", "verse"] }
  },
  "oneOf": [
    { "$ref": "#/$defs/topicFavorite" },
    { "$ref": "#/$defs/verseFavorite" }
  ],
  "$defs": {
    "topicFavorite": {
      "title": "Favorito de tema",
      "type": "object",
      "additionalProperties": false,
      "required": ["type", "topicId"],
      "properties": {
        "type": { "const": "topic" },
        "topicId": {
          "type": "string",
          "pattern": "^[a-z][a-z0-9-]{0,63}$",
          "description": "Id de un tema del catálogo (GET /api/v1/topics). Si el formato es válido pero no existe en el catálogo, el servidor responde 404 TOPIC_NOT_FOUND."
        }
      }
    },
    "verseFavorite": {
      "title": "Favorito de versículo",
      "description": "Restricción adicional que JSON Schema no puede expresar (depende del catálogo embebido): la tupla (book, chapter, verse) debe estar dentro de alguna referencia del catálogo de temas (GET /api/v1/topics). Si no, el servidor responde 400 VALIDATION_ERROR con la entrada {\"field\":\"verse\",\"issue\":\"no es un versículo devuelto por la API: …\"} (contrato §2.5). Un documento válido según este esquema puede, por tanto, ser rechazado por el servidor.",
      "type": "object",
      "additionalProperties": false,
      "required": ["type", "book", "chapter", "verse", "text", "version"],
      "properties": {
        "type": { "const": "verse" },
        "book": {
          "type": "string",
          "minLength": 1,
          "maxLength": 40,
          "description": "Nombre canónico en español (p. ej. \"1 Corintios\") o slug del proveedor (p. ej. \"1-corintios\"), sin distinguir mayúsculas. Debe ser uno de los 66 libros del registro."
        },
        "chapter": {
          "type": "integer",
          "minimum": 1,
          "maximum": 150,
          "description": "Además debe ser <= número de capítulos del libro."
        },
        "verse": {
          "type": "integer",
          "minimum": 1,
          "maximum": 176,
          "description": "Además (no expresable en JSON Schema): book + chapter + verse debe pertenecer a una referencia del catálogo; ver la descripción de verseFavorite."
        },
        "text": {
          "type": "string",
          "minLength": 1,
          "maxLength": 2000,
          "pattern": "\\S",
          "description": "Texto tal como lo devolvió GET /topics/{id}/verses. No puede ser sólo espacios."
        },
        "version": { "enum": ["rv1960", "nvi"] }
      }
    }
  }
}
```

Notas de interpretación:

- `chapter` y `verse` deben ser números JSON enteros sin parte decimal: `"3"` (cadena), `3.5` y `3.0` → `VALIDATION_ERROR` en ese campo (`encoding/json` no decodifica `3.0` en un `int`; el Worker debe traducir ese `*json.UnmarshalTypeError` a una entrada de `details.fields`, no a `INVALID_JSON`).
- `null` en cualquier campo requerido equivale a ausente → `VALIDATION_ERROR`.
- **Límite del esquema (F-02)**: JSON Schema no puede expresar la pertenencia al catálogo, porque depende de datos del servidor (el catálogo embebido) y no de la forma del documento. Por eso el esquema es **necesario pero no suficiente**: el servidor aplica además la regla de §2.5 y responde `400 VALIDATION_ERROR` (E17) si la referencia no está en el catálogo. Lo mismo ocurre con `chapter` ≤ capítulos del libro y con la existencia de `topicId` (E6).
- **BOM (F-01)**: el esquema describe el documento JSON ya decodificado; un BOM UTF-8 inicial no forma parte del documento y se ignora (ver §1).

## 4. Formato común de errores

Todas las respuestas de error (4xx/5xx) usan este sobre:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "La solicitud contiene campos inválidos.",
    "details": {
      "fields": [
        { "field": "chapter", "issue": "debe ser un entero entre 1 y 21 para Juan" },
        { "field": "text",    "issue": "es obligatorio y no puede estar vacío" }
      ]
    }
  }
}
```

- `code` (string, obligatorio): uno de la tabla §5. Los clientes y los tests se basan en `code`, no en `message`.
- `message` (string, obligatorio): explicación en español para humanos.
- `details` (objeto, opcional): información estructurada según el código (ver tabla). Nunca contiene trazas, rutas absolutas del disco ni errores internos crudos.

Esquema del sobre (draft 2020-12):

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "https://innovasis-bible-api.local/schemas/error.json",
  "type": "object",
  "additionalProperties": false,
  "required": ["error"],
  "properties": {
    "error": {
      "type": "object",
      "additionalProperties": false,
      "required": ["code", "message"],
      "properties": {
        "code":    { "type": "string", "pattern": "^[A-Z][A-Z0-9_]+$" },
        "message": { "type": "string", "minLength": 1 },
        "details": { "type": "object" }
      }
    }
  }
}
```

## 5. Tabla de errores (caso → estado HTTP → `code`)

| # | Caso | Endpoint(s) | HTTP | `code` | `details` |
|---|---|---|---|---|---|
| E1 | Cuerpo no es JSON válido, está vacío, no es un objeto JSON (array, string…), o tiene datos extra tras el objeto. Se evalúa **después** de ignorar un único BOM UTF-8 inicial (F-01): un BOM inicial no es error; dos BOM, un BOM tras espacios, sólo el BOM o un cuerpo UTF-16 sí lo son | `POST /favorites` | 400 | `INVALID_JSON` | — |
| E2 | Cuerpo mayor de 64 KiB | `POST /favorites` | 413 | `PAYLOAD_TOO_LARGE` | `{"maxBytes":65536}` |
| E3 | `type` ausente, `null`, no string, o distinto de `topic`/`verse` | `POST /favorites` | 400 | `UNKNOWN_FAVORITE_TYPE` | `{"allowed":["topic","verse"]}` |
| E4 | Campos ausentes, de tipo incorrecto, fuera de rango, libro desconocido, capítulo > capítulos del libro, `text` vacío, `version` del cuerpo inválida, `topicId` con formato inválido, campos desconocidos | `POST /favorites` | 400 | `VALIDATION_ERROR` | `{"fields":[{"field":"…","issue":"…"}]}` (todas las violaciones, incluida E17, orden estable por nombre de campo) |
| E17 | (F-02; ID nuevo, colocado junto a E4 para no renumerar E5–E16) Favorito de versículo cuya tupla (`book`, `chapter`, `verse`) no está en ninguna referencia del catálogo embebido, p. ej. `Salmos 150:176` o `Juan 3:16`. Sólo se evalúa si `book`, `chapter` y `verse` no tienen otra incidencia | `POST /favorites` (tipo `verse`) | 400 | `VALIDATION_ERROR` | Entrada en `fields`: `{"field":"verse","issue":"no es un versículo devuelto por la API: {Libro} {capítulo}:{versículo} no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}` con `{Libro}` = nombre canónico; se acumula con las demás entradas de E4 |
| E5 | Query `version` presente y distinta de `rv1960`/`nvi` (incluye vacía y mayúsculas) | `GET /topics/{id}/verses` | 400 | `INVALID_VERSION` | `{"received":"kjv","allowed":["rv1960","nvi"]}` |
| E6 | `topicId` inexistente en el catálogo | `GET /topics/{id}/verses`, `POST /favorites` (tipo `topic`) | 404 | `TOPIC_NOT_FOUND` | `{"topicId":"…"}` |
| E7 | ID de favorito inexistente | `DELETE /favorites/{id}` | 404 | `FAVORITE_NOT_FOUND` | `{"id":"…"}` |
| E8 | Proveedor responde con estado no 2xx | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"upstream_status","upstreamStatus":500}` |
| E9 | Proveedor responde 2xx con payload inválido: JSON roto, cuerpo vacío o `null` (así responde upstream cuando el versículo no existe), `[]`, objeto/array con `verse` vacío o `number` fuera del rango pedido, tipos incorrectos; **o con un rango incompleto o inexacto (T-01)**: los números devueltos no son exactamente `from..to` porque falta alguno, sobra alguno o se repite alguno. Un objeto cuenta como un único versículo, así que un objeto como respuesta a un rango (`from < to`) también es E9 | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"invalid_payload"}` |
| E10 | Error de red: DNS no resuelve (caso actual de `bible-api.deno.dev`), conexión rechazada, conexión cortada | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"network"}` |
| E11 | Se agota el plazo total `BIBLE_API_TIMEOUT` antes de obtener todas las referencias | `GET /topics/{id}/verses` | 504 | `PROVIDER_TIMEOUT` | `{"timeout":"5s"}` |
| E12 | Falla la escritura atómica del archivo de favoritos (crear temporal, escribir, `fsync`, renombrar) | `POST /favorites` (nuevo), `DELETE /favorites/{id}` | 500 | `STORAGE_WRITE_FAILED` | — (la causa se registra en el log, no se expone) |
| E13 | Duplicado | `POST /favorites` | **200** (no es error) | — | Cuerpo = favorito existente |
| E14 | Ruta inexistente, incluidas las variantes con barra final o con otras mayúsculas de una ruta existente (T-02: sin redirecciones, ver §1) | cualquiera | 404 | `ROUTE_NOT_FOUND` | — |
| E15 | Método no permitido en una ruta existente | cualquiera | 405 | `METHOD_NOT_ALLOWED` | — |
| E16 | Pánico / error inesperado | cualquiera | 500 | `INTERNAL_ERROR` | — |

Reglas de precedencia:

1. `POST /favorites`: E2 (sobre los bytes recibidos, BOM incluido) → se ignora un BOM UTF-8 inicial → E1 → E3 → E4 y E17 (un único `VALIDATION_ERROR` que acumula todas las entradas; E17 sólo si `book`, `chapter` y `verse` no tienen otra incidencia) → E6 → (duplicado E13 / creación) → E12. E6 sólo aplica al tipo `topic` y E17 sólo al tipo `verse`, así que nunca coinciden.
2. `GET /topics/{id}/verses`: E6 → E5 → llamadas al proveedor → E11 tiene prioridad sobre E8–E10 si el plazo total ya expiró (`ctx.Err() == context.DeadlineExceeded`); si no, se devuelve el **primer** error ocurrido.
3. Un duplicado (E13) se resuelve sin escribir en disco, por tanto nunca produce E12.

Garantía de AC4: tras un `STORAGE_WRITE_FAILED`, `GET /api/v1/favorites` devuelve exactamente la lista previa a la operación fallida, y el archivo en disco conserva su contenido previo íntegro (JSON válido).

## 6. Configuración (variables de entorno)

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. El `HEALTHCHECK` de la imagen Docker consulta `/health` en este mismo puerto (T-03), no en un 8080 fijo. |
| `BIBLE_API_BASE_URL` | `https://bible-api.deno.dev` | URL base del proveedor (sin `/` final; se recorta si la trae). **Hoy ese host no resuelve en DNS**: para una demo funcional usar el proveedor falso (`http://localhost:8081` o `http://fakeprovider:8081` en compose). |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo total (formato `time.ParseDuration`, > 0) para obtener todas las referencias de un tema. |
| `FAVORITES_FILE` | `data/favorites.json` (relativo al directorio de trabajo); en la imagen Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin (estándar). |

Valores inválidos (`PORT` no numérico, `BIBLE_API_TIMEOUT` no parseable o ≤ 0, `BIBLE_API_BASE_URL` sin esquema `http`/`https`) → el proceso termina al arrancar con mensaje claro y código de salida ≠ 0.

Proveedor falso (`cmd/fakeprovider`): `FAKE_PROVIDER_ADDR` (defecto `:8081`), `FAKE_PROVIDER_DELAY` (defecto `0s`, para demostrar `504`), `FAKE_PROVIDER_FAIL_STATUS` (defecto vacío; p. ej. `500` para demostrar `502`).

## 7. Formato del archivo de favoritos

```json
{
  "schemaVersion": 1,
  "favorites": [
    { "id": "…", "type": "topic", "createdAt": "2026-12-07T18:00:00Z", "topicId": "baptism", "name": "Bautismo" },
    { "id": "…", "type": "verse", "createdAt": "2026-12-07T18:01:00Z", "book": "Juan", "chapter": 15, "verse": 16, "text": "…", "version": "rv1960" }
  ]
}
```

- Archivo inexistente al arrancar → lista vacía (no se crea hasta la primera escritura; el directorio padre se crea con `MkdirAll` al escribir).
- Archivo existente pero corrupto o con `schemaVersion` desconocido → el proceso **no arranca** (error explícito); nunca se sobrescribe un archivo que no se pudo leer.
- La regla de pertenencia al catálogo (§2.5, E17) **no** se aplica al cargar: un favorito de versículo fuera del catálogo guardado en el archivo no lo convierte en corrupto.
- Escritura atómica: archivo temporal en el mismo directorio → escribir → `Sync` → `Close` → `os.Rename` sobre el destino. Ante cualquier fallo se borra el temporal y el destino queda intacto.

## 8. Trazabilidad a criterios de aceptación

| AC | Dónde se cumple en el contrato |
|---|---|
| AC1 | §2.3 (cinco temas, `rv1960` por defecto, `nvi` mismas referencias, garantizado por la regla de rango exacto). |
| AC2 | §2.4–2.6, §7 (crear/listar/eliminar ambos tipos, sólo versículos devueltos por la API, persistencia, duplicado = 200 sin nuevo registro). |
| AC3 | §1 (BOM, sin redirecciones), §5 (E1–E11, E14–E17). |
| AC4 | §2.6, §5 (E12 y garantía), §7 (escritura atómica). |
| AC5 | Este documento + `docs/*/plan.md` + README; el Reviewer contrasta implementación contra §1–§7. |

## 9. Historial de cambios

| Commit | Cambio | Secciones |
|---|---|---|
| `f6ffa32` | Versión inicial del contrato. | todas |
| `plan: address review findings T-01 T-02 T-03 F-01 F-02` | Correcciones tras la revisión `ae3e553`: **T-01** rango exacto del proveedor o `502 invalid_payload`; **T-02** sin redirecciones de barra final ni de ruta corregida, `404 ROUTE_NOT_FOUND`; **T-03** `HEALTHCHECK` en el `PORT` configurado; **F-01** se ignora un BOM UTF-8 inicial en el cuerpo; **F-02** un favorito de versículo debe estar en el catálogo (E17) y los ejemplos pasan de Juan 3:16 a Juan 15:16. | §1, §2.3, §2.4, §2.5, §3, §5, §6, §7, §8 |
