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
| Proveedores de texto (2026-12-09; ampliado el 2026-12-15 y el 2026-12-18) | **Bible API** es el proveedor principal de las dos versiones (`BIBLE_API_BASE_URL`). Si falla, cada versión tiene sus propios respaldos automáticos. El de `rv1960` es **bolls.life** (`FALLBACK_BASE_URL`). Los de `nvi` son, en este orden, **YouVersion Platform** (`YOUVERSION_BASE_URL`), sólo si el operador configura su clave `YOUVERSION_APP_KEY`, y **API Biblia en español** (`SPANISH_BIBLE_BASE_URL`), que no necesita clave. Reglas en §2.3. Toda respuesta `200` de §2.3 indica en `provider` qué proveedor sirvió el texto y, si es de la NVI, trae su crédito en `attribution`. |
| Autenticación | Ninguna. (La clave de YouVersion es del servidor, §6: los clientes no la envían ni la ven nunca.) |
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
| `GET` | `/api/v1/topics/{topicId}/verses?version=` | `200` | Sí: Bible API y, si falla, los respaldos de la versión (§2.3) | topics |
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
- Se consultan **todas** las referencias del tema en paralelo, primero en Bible API, con un plazo total por intento (`BIBLE_API_TIMEOUT`). **Política todo-o-nada**: si cualquier referencia falla, el intento completo falla y no se devuelve una lista parcial. Si el intento con Bible API falla, se prueban en orden los respaldos de la versión, descritos más abajo, hasta que uno responda bien: bolls.life para `rv1960`; YouVersion, si está activo, y después API Biblia en español para `nvi` (2026-12-18). Si no aplica ninguno o fallan todos, la petición responde `502`/`504`.
- **Rango exacto (T-01)**: para cada referencia `from..to` del catálogo, el proveedor (Bible API, bolls.life, YouVersion o API Biblia en español) debe devolver **exactamente** los versículos `from, from+1, …, to`: ni huecos, ni versículos de más, ni números repetidos. Una respuesta **objeto** de Bible API cuenta como **un único versículo**, así que sólo es válida para una referencia de un versículo (`from == to`). Un rango incompleto o inexacto es un fallo de ese proveedor (`invalid_payload`, E9); si no lo rescata ningún respaldo, la petición completa responde `502 PROVIDER_ERROR` con `details.reason = "invalid_payload"`. Nunca se devuelve `200` con menos versículos de los del catálogo.
- Orden de `verses`: orden de las referencias en el catálogo y, dentro de cada referencia, número de versículo ascendente.
- `rv1960` y `nvi` devuelven **exactamente las mismas referencias** (mismas tuplas libro/capítulo/versículo); sólo cambian `text`, `version`, `provider`, si interviene un respaldo, y `attribution`, que sólo va en `nvi`. La regla de rango exacto garantiza esto: si una versión no trae todos los versículos, la respuesta es `502`, no una lista distinta.
- **`provider`** (campo nuevo, 2026-12-09; `"youversion"` desde el 2026-12-15 y `"spanish-bible-api"` desde el 2026-12-18): `"bible-api"`, `"bolls.life"`, `"youversion"` o `"spanish-bible-api"`. Siempre presente en la respuesta `200`, a nivel superior, después de `version`. Todos los `verses` de una respuesta vienen de ese proveedor. Es un campo añadido: los clientes que ignoran campos desconocidos no cambian.
- **`attribution`** (campo nuevo, 2026-12-15; ampliado el 2026-12-18): cadena de texto plano, no vacía, con el crédito de la NVI. Está presente **si y sólo si** `"version":"nvi"`, sirva quien sirva el texto, a nivel superior, después de `provider`. Con `"provider":"youversion"` es la atribución (copyright) que da YouVersion para la edición servida. Los otros proveedores no envían ninguna, y con ellos es siempre esta línea: `Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc.` No lleva año, edición ni permiso, porque no se pueden comprobar. El cliente que muestre esos versículos debe mostrarla junto al texto. Las respuestas `rv1960` nunca llevan la clave `attribution`.
- Cada elemento de `verses` tiene la misma forma que el cuerpo de un favorito de tipo `verse` (sin `type`), de modo que el cliente puede guardarlo añadiendo `"type":"verse"`. Todos esos versículos están en el catálogo, por lo que siempre cumplen la regla de pertenencia de §2.5 (F-02). Por eso `provider` y `attribution` no se repiten dentro de cada versículo: el esquema de §3 no los admite. Tampoco se guardan en el favorito: quien muestre más tarde un versículo de la NVI, también desde sus favoritos, debe mostrar también su crédito.

```http
GET /api/v1/topics/holy-supper/verses?version=nvi

HTTP/1.1 200 OK
{
  "topic":       { "id": "holy-supper", "name": "Santa Cena" },
  "version":     "nvi",
  "provider":    "bible-api",
  "attribution": "Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc.",
  "verses": [
    { "book": "1 Corintios", "chapter": 11, "verse": 23, "text": "[nvi] 1 Corintios 11:23 — texto de prueba", "version": "nvi" },
    { "book": "1 Corintios", "chapter": 11, "verse": 24, "text": "[nvi] 1 Corintios 11:24 — texto de prueba", "version": "nvi" },
    { "book": "Lucas",       "chapter": 22, "verse": 19, "text": "[nvi] Lucas 22:19 — texto de prueba",       "version": "nvi" }
  ]
}
```

(Textos de ejemplo = marcadores del proveedor falso, que emula a los cuatro proveedores. Con los proveedores reales, `text` es el texto bíblico devuelto por el proveedor indicado en `provider`, limpio de marcado y con espacios en blanco colapsados. El repositorio no contiene texto bíblico real.)

#### Proveedor de respaldo: bolls.life (2026-12-09)

**Desviación consciente del enunciado.** El enunciado pide recuperar el texto «de Bible API». Desde 2026-12-09, Bible API responde `200` sin datos a toda lectura de versículos (`docs/challenge.md`, «Actualización del entorno (2026-12-09)»), y el usuario decidió añadir bolls.life (`https://bolls.life`, sin clave) como respaldo automático. Bible API sigue siendo el proveedor principal: se consulta siempre primero y, mientras responda bien, todo el texto sale de él. bolls.life sólo responde cuando Bible API falla, y la respuesta lo declara en `provider`. Con `FALLBACK_ENABLED=false` el servicio vuelve al comportamiento estricto del enunciado: sin bolls.life, sin YouVersion (2026-12-15) y sin API Biblia en español (2026-12-18).

| Regla | Decisión |
|---|---|
| Disparador | El intento con Bible API falla por **cualquier** motivo de proveedor: `upstream_status` (E8), `invalid_payload` (E9; incluye `200` con `[]` o con cuerpo vacío, que es el caso actual, y un rango incompleto o inexacto), `network` (E10) o plazo agotado (E11). Nunca se dispara por E5/E6, que no llaman a ningún proveedor, ni por un error interno (E16), ni cuando el cliente ya cerró la conexión. |
| Condiciones | `FALLBACK_ENABLED=true` (por defecto) y versión servida por el respaldo. |
| Versiones | Sólo `rv1960` (traducción `RV1960` de bolls.life). bolls.life lista NVI, pero la tiene retirada: para cualquier versículo devuelve un aviso del operador del sitio en lugar del texto (`docs/topics/plan.md` §10.2). Para `nvi` el respaldo **no se intenta**. Tampoco se sustituye por otra traducción: eso devolvería, con la etiqueta `nvi`, el texto de otra versión. `nvi` tiene sus propios respaldos, YouVersion (2026-12-15) y API Biblia en español (2026-12-18), en las subsecciones siguientes. |
| Alcance | Siempre el **tema completo**. Se piden otra vez todas sus referencias a bolls.life, en **una sola petición** por tema (`POST /get-verses/`, desde 2026-12-10), y se descarta todo lo que Bible API hubiera devuelto. Una respuesta **nunca mezcla** proveedores. |
| Validación | Las mismas reglas que con Bible API: todo-o-nada, rango exacto (T-01) y orden. Además, el texto de bolls.life es HTML y se limpia: cada `<br>` pasa a ser un espacio, se quitan las etiquetas `<i>`/`</i>`, se decodifican las entidades HTML y se colapsan los espacios en blanco. Cualquier otra etiqueta (p. ej. el enlace `<a>` del aviso de NVI retirada) o un texto vacío tras la limpieza invalida el versículo → `invalid_payload`. **Garantía (2026-12-10, T-08; precisada el 2026-12-13, T-11):** el `text` final nunca contiene `<`, `>` ni referencias de carácter HTML, con o sin `;` (ningún `&` seguido de una letra o de `#`); si queda alguno tras la limpieza (p. ej. de una etiqueta sin cerrar, de un `&lt;…&gt;` decodificado o de una doble codificación como `&amp;lt`) → `invalid_payload`. Reglas exactas en `docs/topics/plan.md` §10.5. |
| Plazos | Dos plazos **separados y secuenciales**, cada uno derivado del contexto de la petición: `BIBLE_API_TIMEOUT` (defecto `5s`) para el intento con Bible API y `FALLBACK_TIMEOUT` (defecto `5s`) para el intento con bolls.life. Peor caso: `BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT` (≈ 10 s con los valores por defecto). Caso actual: Bible API responde `[]` en menos de 1 s y bolls.life tarda ≈ 0,7 s en su única petición por tema; si el tema está en la caché, bolls.life no se llama. |
| Caché (2026-12-10) | Los éxitos de bolls.life se guardan **en memoria** por tema y versión durante `FALLBACK_CACHE_TTL` (defecto `24h`; `0` la desactiva; §6). Sólo se consulta cuando el intento con Bible API ya falló y el respaldo aplica, así que Bible API se sigue consultando primero en **cada** petición y, si vuelve a responder bien, su texto gana. Un acierto responde exactamente lo mismo que un intento nuevo. No se guardan errores ni respuestas de Bible API; nada se escribe en disco; la caché es de cada proceso y se pierde al reiniciar. |
| Límite de tasa (2026-12-10) | bolls.life limita la tasa: responde `429`, sin `Retry-After` ni cabeceras que indiquen el límite, y tras una ráfaga puede seguir haciéndolo varios minutos. Para no provocarlo, el servicio hace una petición por tema, usa la caché y **nunca reintenta**. Un `429` es un `upstream_status` del respaldo. Si Bible API también falló, la respuesta es su error con `details.fallback = {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}`. El error no se guarda en la caché, y el cliente puede repetir la petición pasados unos minutos. |
| Éxito del respaldo | `200` con `"provider":"bolls.life"` y la misma forma que con Bible API (`version` sigue siendo `rv1960`), también cuando la respuesta sale de la caché. |
| Fallo de ambos | Estado, `code`, `message` y `details.reason`/`details.upstreamStatus`/`details.timeout` son **los del intento con Bible API**, exactamente como sin respaldo (E8–E11). Se añade `details.fallback` con el resultado del respaldo (§5) o, si se intentaron varios, del último (2026-12-18). El respaldo sólo puede convertir un fallo en éxito; nunca cambia el estado ni el `code` de un fallo. |
| Respaldo no aplicable | Versión no servida (`nvi`) y ningún respaldo de la NVI activo: ni YouVersion (sin clave o con `YOUVERSION_ENABLED=false`) ni API Biblia en español (`SPANISH_BIBLE_ENABLED=false`). La respuesta es el error de Bible API + `details.fallback = {"provider":"bolls.life","reason":"unsupported_version"}`, sin llamar a ningún respaldo. Es exactamente el error documentado antes del 2026-12-15; desde el 2026-12-18 ya no aparece con la configuración por defecto. Con `FALLBACK_ENABLED=false`: error de Bible API **sin** `details.fallback`, idéntico al comportamiento anterior, para las dos versiones. |

```http
GET /api/v1/topics/holy-supper/verses

HTTP/1.1 200 OK
{
  "topic":    { "id": "holy-supper", "name": "Santa Cena" },
  "version":  "rv1960",
  "provider": "bolls.life",
  "verses": [
    { "book": "1 Corintios", "chapter": 11, "verse": 23, "text": "[RV1960] 1 Corintios 11:23 — texto de prueba, respaldo bolls", "version": "rv1960" },
    { "book": "1 Corintios", "chapter": 11, "verse": 24, "text": "[RV1960] 1 Corintios 11:24 — texto de prueba, respaldo bolls", "version": "rv1960" }
  ]
}
```

(Respuesta recortada. Los textos son marcadores del proveedor falso en su papel de bolls.life, ya limpios; el texto crudo que emite es `"[RV1960] 1 Corintios 11:23 —  texto de prueba,<br>respaldo bolls"`.)

Fallo de ambos (Bible API sin datos y bolls.life con `503`):

```http
GET /api/v1/topics/soul/verses

HTTP/1.1 502 Bad Gateway
{
  "error": {
    "code": "PROVIDER_ERROR",
    "message": "Bible API no respondió correctamente; inténtelo más tarde.",
    "details": {
      "reason": "invalid_payload",
      "fallback": { "provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": 503 }
    }
  }
}
```

`nvi` con Bible API sin datos, `SPANISH_BIBLE_ENABLED=false` y YouVersion inactivo (no se intenta ningún respaldo):

```http
GET /api/v1/topics/soul/verses?version=nvi

HTTP/1.1 502 Bad Gateway
{
  "error": {
    "code": "PROVIDER_ERROR",
    "message": "Bible API no respondió correctamente; inténtelo más tarde.",
    "details": {
      "reason": "invalid_payload",
      "fallback": { "provider": "bolls.life", "reason": "unsupported_version" }
    }
  }
}
```

#### Proveedor de respaldo de `nvi`: YouVersion Platform (2026-12-15)

**La desviación consciente del enunciado se amplía.** Bible API sigue sin datos y bolls.life retiró la NVI (`docs/challenge.md`, «Actualización del entorno (2026-12-15)»). El usuario decidió servir la NVI real desde **YouVersion Platform** (`https://api.youversion.com`, API `v1`), que la publica con licencia de Biblica. Los límites de la subsección anterior no cambian:
- Bible API se consulta siempre primero, para las dos versiones.
- YouVersion sólo responde cuando Bible API falla, y sólo para `nvi`.
- La respuesta lo declara en `provider`.
- `FALLBACK_ENABLED=false` restaura el comportamiento estricto.

YouVersion necesita una **App Key** del operador, que es gratuita. Además, el operador debe aceptar en el Platform Portal la licencia de Biblica de la edición elegida; hasta entonces, YouVersion responde `403`.

**Desde el 2026-12-18 es una opción** para quien tenga clave y licencia; la NVI ya no depende de ella. Si está activo, se intenta antes que API Biblia en español (subsección siguiente), porque es el canal de la editorial. Si falla por cualquier motivo, también con un `403`, la NVI se pide a API Biblia en español.

| Regla | Decisión |
|---|---|
| Disparador | El mismo que el de bolls.life: el intento con Bible API falla por cualquier motivo de proveedor (E8–E11). Nunca se dispara por E5/E6, por un error interno (E16) ni con el cliente desconectado. |
| Condiciones | YouVersion está **activo** sólo si se cumplen las tres: `FALLBACK_ENABLED=true`, `YOUVERSION_ENABLED=true` (por defecto) y `YOUVERSION_APP_KEY` no vacía (§6). Si está inactivo, `nvi` pasa directamente a API Biblia en español (2026-12-18). La falta de clave no impide arrancar. |
| Versiones y edición | Sólo `nvi`. `rv1960` nunca va a YouVersion: su respaldo sigue siendo bolls.life. La edición es `YOUVERSION_BIBLE_ID`. Por defecto vale `128` («Nueva Versión Internacional 2025», español, de Biblica). También se admiten `2664` (la NVI 2015) y `1637` (la NVI en castellano peninsular). Con cualquier otro id el proceso no arranca, porque serviría otra traducción con la etiqueta `nvi`. Además, los metadatos de YouVersion deben repetir ese id. |
| Alcance y peticiones | Siempre el **tema completo**, sin mezclar proveedores. Primero se piden los metadatos de la edición (`GET /v1/bibles/{id}`), que confirman la licencia y dan la atribución. Si responden bien, se hace **una petición por versículo**: `GET /v1/bibles/{id}/passages/{LIBRO}.{capítulo}.{versículo}?format=text`, con el código USFM del libro (p. ej. `JHN.15.16`). Las peticiones de una referencia van en serie, y las referencias en paralelo: como mucho 4 peticiones a la vez. Un rango (`JHN.15.16-17`) no sirve: en formato texto llega como una sola cadena, sin límites entre versículos. Sin caché, un tema cuesta 1 petición más una por versículo: `soul` 6, `election` 7, `baptism` 6, `holy-supper` 12 y `clothing` 7. El catálogo completo cuesta 38. |
| Validación | Las mismas reglas: todo-o-nada, rango exacto (T-01) y orden. Cada respuesta de un versículo debe repetir en `id` el pasaje pedido (`"id":"JHN.15.16"`) y traer `content` como cadena. Del `content` se colapsan los espacios en blanco y se recortan los extremos. El resultado no puede quedar vacío ni contener `<`, `>` o referencias de carácter HTML (un `&` seguido de una letra o de `#`). No se decodifica nada: en formato texto **no se acepta ningún marcado**, ni siquiera `<br>` o `&amp;`. Cualquier violación, o un `204` sin cuerpo, → `invalid_payload`. Reglas exactas en `docs/topics/plan.md` §12. |
| Atribución | Sale de los metadatos, como indica YouVersion: `copyright` sin espacios en los extremos o, si está vacío o ausente, `promotional_content`, también recortado. Si ninguno trae texto, YouVersion pide no mostrar la versión → `invalid_payload`, sin pedir ningún versículo. La atribución elegida pasa la misma limpieza que el texto (con marcado → `invalid_payload`) y se devuelve en `attribution`. Los metadatos se piden en cada intento, salvo que la caché permita reutilizarlos, para que la atribución esté siempre al día. |
| Plazos | `YOUVERSION_TIMEOUT` (defecto `5s`) cubre todo el intento: metadatos y versículos. Es un plazo separado, posterior al de Bible API y derivado del contexto de la petición. Peor caso de `nvi` con YouVersion activo: `BIBLE_API_TIMEOUT + YOUVERSION_TIMEOUT + SPANISH_BIBLE_TIMEOUT` (≈ 20 s). |
| Caché | Sigue las reglas de YouVersion: cada URL es una entrada en memoria y sólo se reutiliza mientras su `Cache-Control` lo permita. Hace falta `max-age`, del que se descuenta `Age`; si además hay un `s-maxage` menor, manda ese. No se guarda nada con `no-store`, `no-cache`, `private` o `Vary: *`, ni sin `Cache-Control` o sin `max-age`. Sólo se guardan respuestas `200` válidas, nunca errores (`3xx`, `4xx` ni `5xx`). Nada se escribe en disco y no hay una vida propia configurable. La caché por tema del respaldo bolls.life (`FALLBACK_CACHE_TTL`) no se aplica a YouVersion. |
| Límite de tasa | YouVersion limita la tasa por clave y no publica cifras. Un `429` es un `upstream_status`, y su `Retry-After` (en segundos) se devuelve en `details.fallback.retryAfter` si es el último respaldo que se intentó. Mientras no pase ese tiempo, el servicio **no envía ninguna petición** a YouVersion. Las peticiones `nvi` que no se puedan servir desde su caché pasan al momento a API Biblia en español; si está desactivada, fallan con el mismo `details.fallback` y los segundos que quedan. Nunca se reintenta. |
| Clave | Sólo se lee del entorno (`YOUVERSION_APP_KEY`, p. ej. desde un `.env` que Git y Docker ignoran). Viaja sólo en la cabecera `X-YVP-App-Key`, sólo hacia `YOUVERSION_BASE_URL` y nunca siguiendo una redirección. Esa URL es HTTPS, salvo con los pocos hosts que admite §6, pensados para la propia máquina y los servicios de Compose. Nunca aparece en el repositorio, en los logs, en los mensajes de error ni en las respuestas. |
| Éxito del respaldo | `200` con `"provider":"youversion"` y `attribution`; `version` sigue siendo `nvi`. |
| Fallo | Se intenta API Biblia en español (2026-12-18), y el fallo de YouVersion queda en el log. Sólo con `SPANISH_BIBLE_ENABLED=false` es el último intento: entonces, como con bolls.life, la respuesta lleva el estado, `code`, `message` y `details.reason`/`upstreamStatus`/`timeout` de Bible API, más `details.fallback` con el resultado de YouVersion (§5). |

```http
GET /api/v1/topics/election/verses?version=nvi

HTTP/1.1 200 OK
{
  "topic":       { "id": "election", "name": "Elección" },
  "version":     "nvi",
  "provider":    "youversion",
  "attribution": "[NVI] Atribución de marcador del proveedor falso",
  "verses": [
    { "book": "Efesios", "chapter": 1, "verse": 4, "text": "[NVI] Efesios 1:4 — texto de prueba, YouVersion", "version": "nvi" },
    { "book": "Efesios", "chapter": 1, "verse": 5, "text": "[NVI] Efesios 1:5 — texto de prueba, YouVersion", "version": "nvi" }
  ]
}
```

(Respuesta recortada. Los textos y la atribución son marcadores del proveedor falso en su papel de YouVersion, ya limpios. Con YouVersion real, `attribution` es la nota de copyright de la edición configurada.)

Licencia aún no aceptada en el Platform Portal, con Bible API sin datos y `SPANISH_BIBLE_ENABLED=false` (por defecto, la respuesta es un `200` de API Biblia en español):

```http
GET /api/v1/topics/soul/verses?version=nvi

HTTP/1.1 502 Bad Gateway
{
  "error": {
    "code": "PROVIDER_ERROR",
    "message": "Bible API no respondió correctamente; inténtelo más tarde.",
    "details": {
      "reason": "invalid_payload",
      "fallback": { "provider": "youversion", "reason": "upstream_status", "upstreamStatus": 403 }
    }
  }
}
```

En ese mismo caso, con YouVersion limitando la tasa (`Retry-After: 30`), `details.fallback` es `{"provider":"youversion","reason":"upstream_status","upstreamStatus":429,"retryAfter":30}`.

#### Proveedor de respaldo de `nvi`: API Biblia en español (2026-12-18)

**La desviación consciente del enunciado se amplía otra vez.** Bible API sigue sin datos, y YouVersion sólo sirve la NVI a quien tiene clave y licencia (`docs/challenge.md`, «Actualización del entorno (2026-12-18)»). El usuario decidió servirla desde **API Biblia en español** (`https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev`), que no necesita cuenta ni clave. Así, `?version=nvi` devuelve la NVI real con la configuración por defecto. Los límites de las subsecciones anteriores no cambian:
- Bible API se consulta siempre primero, para las dos versiones.
- API Biblia en español sólo responde cuando falla Bible API y, si está activo, también YouVersion. Sólo sirve `nvi`.
- La respuesta lo declara en `provider`.
- `FALLBACK_ENABLED=false` restaura el comportamiento estricto.

**Es un proyecto independiente.** No indica con qué licencia sirve los textos ni qué edición de la NVI usa, y no garantiza el servicio: puede desaparecer o retirar la NVI. Si ocurre, `nvi` responde `502`, nunca otra traducción.

| Regla | Decisión |
|---|---|
| Disparador | El mismo que el de los otros respaldos: el intento anterior falla por cualquier motivo de proveedor. Nunca se dispara por E5/E6, por un error interno (E16) ni con el cliente desconectado. |
| Condiciones | Está **activo** si `FALLBACK_ENABLED=true` y `SPANISH_BIBLE_ENABLED=true`, los dos valores por defecto (§6). |
| Orden | Para `nvi`: Bible API; después, YouVersion, si está activo; y por último, API Biblia en español. Se usa el primero que responde bien. |
| Versiones | Sólo `nvi`. La API también tiene RVR1960, pero `rv1960` nunca va a ella: su único respaldo sigue siendo bolls.life. |
| Alcance y peticiones | Siempre el **tema completo**, sin mezclar proveedores. Se hace **una petición por referencia**: `GET /api/books/spa-NVI:{OSIS}/verses/{capítulo}:{desde}-{hasta}?version=NVI`, con el código OSIS del libro (p. ej. `spa-NVI:1Cor` y `11:23-26`). **Un solo versículo se pide junto con el anterior**, o con el siguiente si es el 1 (desde el 2026-12-20): para Juan 15:16 se pide `15:15-16`, y sólo se devuelve el 16. Sin caché, cada tema cuesta 4 peticiones, y el catálogo completo, 20. Van como mucho 4 a la vez en todo el proceso, aunque lleguen varias peticiones `nvi` juntas. |
| Validación | Las mismas reglas: todo-o-nada, rango exacto (T-01) y orden. **Nunca otra traducción:** el `id` de cada versículo debe ser exactamente `spa-NVI:{OSIS}.{capítulo}.{versículo}`, y sus números de capítulo y de versículo, los pedidos. Además, dos versículos de una misma respuesta no pueden traer el mismo texto: es la señal de un aviso puesto en lugar de una traducción retirada. Cada respuesta trae al menos dos, así que se comprueba a sí misma, aunque otras del tema salgan de una caché. Cualquier violación → `invalid_payload`, también en el versículo que no se devuelve. |
| Texto | Se usa `cleanText`, que empieza con el número del versículo pegado al texto. Ese número se quita; si no lo hay, el texto se usa tal cual. Si queda cualquier otra cifra antes de la primera letra (en el versículo 16, `17Texto` o `16 17Texto`) → `invalid_payload`, porque el texto puede ser de otro versículo. Después, como con YouVersion, se colapsan los espacios en blanco y se recortan los extremos; un resultado vacío o con marcado → `invalid_payload`, sin decodificar nada. Reglas exactas en `docs/topics/plan.md` §14 y §15. |
| Crédito | La API no envía ninguno: `attribution` lleva la línea fija descrita más arriba. |
| Plazos | `SPANISH_BIBLE_TIMEOUT` (defecto `10s` desde el 2026-12-20; antes, `5s`) cubre todo el intento, también la espera de turno. Es un plazo separado, posterior a los anteriores y derivado del contexto de la petición. Peor caso de `nvi`: `BIBLE_API_TIMEOUT + SPANISH_BIBLE_TIMEOUT` (≈ 15 s); con YouVersion activo se suma `YOUVERSION_TIMEOUT` (≈ 20 s). |
| Caché | En memoria y por URL, con las mismas reglas de `Cache-Control` que YouVersion (subsección anterior). La API permite hoy 4 h (`public, max-age=14400`). La caché por tema del respaldo bolls.life (`FALLBACK_CACHE_TTL`) no se aplica. |
| Límite de tasa | La API no publica ninguno. Un `429` es un `upstream_status`. Si trae un `Retry-After` válido, vale lo mismo que con YouVersion: `details.fallback.retryAfter`, y ninguna petición hasta que pase ese tiempo. Nunca se reintenta. |
| Éxito del respaldo | `200` con `"provider":"spanish-bible-api"` y `attribution`; `version` sigue siendo `nvi`. |
| Fallo | Como con los otros respaldos: el error de Bible API, más `details.fallback` con el resultado de API Biblia en español, que es siempre el último que se intenta (§5). |

```http
GET /api/v1/topics/election/verses?version=nvi

HTTP/1.1 200 OK
{
  "topic":       { "id": "election", "name": "Elección" },
  "version":     "nvi",
  "provider":    "spanish-bible-api",
  "attribution": "Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc.",
  "verses": [
    { "book": "Efesios", "chapter": 1, "verse": 4, "text": "[NVI] Efesios 1:4 — texto de prueba, API Biblia en español", "version": "nvi" },
    { "book": "Efesios", "chapter": 1, "verse": 5, "text": "[NVI] Efesios 1:5 — texto de prueba, API Biblia en español", "version": "nvi" }
  ]
}
```

(Respuesta recortada. Los textos son marcadores del proveedor falso en su papel de API Biblia en español, ya limpios; el texto crudo que emite es `"4[NVI] Efesios 1:4 —  texto de prueba, API Biblia en español"`.)

Fallan todos: Bible API sin datos, YouVersion activo y con `403`, y API Biblia en español con `503`:

```http
GET /api/v1/topics/soul/verses?version=nvi

HTTP/1.1 502 Bad Gateway
{
  "error": {
    "code": "PROVIDER_ERROR",
    "message": "Bible API no respondió correctamente; inténtelo más tarde.",
    "details": {
      "reason": "invalid_payload",
      "fallback": { "provider": "spanish-bible-api", "reason": "upstream_status", "upstreamStatus": 503 }
    }
  }
}
```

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
| E8 | Bible API responde con estado no 2xx | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"upstream_status","upstreamStatus":500}` (+ `fallback`, ver abajo) |
| E9 | Bible API responde 2xx con payload inválido: JSON roto, cuerpo vacío o `null` (así responde upstream cuando el versículo no existe), `[]` (lo que responde hoy a toda lectura el host `bibleapi.atticus64.deno.net`, 2026-12-09), objeto/array con `verse` vacío o `number` fuera del rango pedido, tipos incorrectos; **o con un rango incompleto o inexacto (T-01)**: los números devueltos no son exactamente `from..to` porque falta alguno, sobra alguno o se repite alguno. Un objeto cuenta como un único versículo, así que un objeto como respuesta a un rango (`from < to`) también es E9 | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"invalid_payload"}` (+ `fallback`) |
| E10 | Error de red con Bible API: DNS no resuelve (como el antiguo host `bible-api.deno.dev`), conexión rechazada, conexión cortada | `GET /topics/{id}/verses` | 502 | `PROVIDER_ERROR` | `{"reason":"network"}` (+ `fallback`) |
| E11 | Se agota el plazo `BIBLE_API_TIMEOUT` del intento con Bible API antes de obtener todas las referencias | `GET /topics/{id}/verses` | 504 | `PROVIDER_TIMEOUT` | `{"timeout":"5s"}` (+ `fallback`) |
| E12 | Falla la escritura atómica del archivo de favoritos (crear temporal, escribir, `fsync`, renombrar) | `POST /favorites` (nuevo), `DELETE /favorites/{id}` | 500 | `STORAGE_WRITE_FAILED` | — (la causa se registra en el log, no se expone) |
| E13 | Duplicado | `POST /favorites` | **200** (no es error) | — | Cuerpo = favorito existente |
| E14 | Ruta inexistente, incluidas las variantes con barra final o con otras mayúsculas de una ruta existente (T-02: sin redirecciones, ver §1) | cualquiera | 404 | `ROUTE_NOT_FOUND` | — |
| E15 | Método no permitido en una ruta existente | cualquiera | 405 | `METHOD_NOT_ALLOWED` | — |
| E16 | Pánico / error inesperado | cualquiera | 500 | `INTERNAL_ERROR` | — |

**E8–E11 con respaldo (2026-12-09; YouVersion desde el 2026-12-15 y API Biblia en español desde el 2026-12-18).** Las filas E8–E11 describen el fallo del intento con Bible API, que fija el estado, el `code` y `details.reason`/`upstreamStatus`/`timeout`. Si `FALLBACK_ENABLED=true`, `details` lleva además `fallback`, con el resultado del respaldo de la versión pedida (§2.3). `rv1960` sólo tiene uno, bolls.life. `nvi` tiene dos, YouVersion y API Biblia en español, y `fallback` describe **el último que se intentó**; los fallos anteriores quedan sólo en el log:

| Situación del respaldo | `details.fallback` |
|---|---|
| Se intentó y falló por estado no 2xx | `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":503}` |
| Se intentó y falló por payload inválido (forma, rango inexacto, marcado no permitido, texto vacío) | `{"provider":"bolls.life","reason":"invalid_payload"}` |
| Se intentó y falló por red | `{"provider":"bolls.life","reason":"network"}` |
| Se intentó y se agotó `FALLBACK_TIMEOUT` | `{"provider":"bolls.life","reason":"timeout","timeout":"5s"}` |
| No se intentó porque ningún respaldo activo sirve la versión (`nvi` con `SPANISH_BIBLE_ENABLED=false` y YouVersion inactivo) | `{"provider":"bolls.life","reason":"unsupported_version"}` |
| (YouVersion) Se intentó y falló por estado no 2xx: `401` (clave no válida), `403` (licencia de la edición no aceptada), `404`, `412`, `422`, `5xx`, o un `3xx`, que nunca se sigue | `{"provider":"youversion","reason":"upstream_status","upstreamStatus":403}` |
| (YouVersion) Limitó la tasa (`429`), o sigue vigente el `Retry-After` de un `429` anterior y no se envió ninguna petición | `{"provider":"youversion","reason":"upstream_status","upstreamStatus":429,"retryAfter":30}`. `retryAfter` son los segundos que faltan (entero ≥ 1) y sólo aparece si YouVersion envió `Retry-After` en segundos |
| (YouVersion) Se intentó y falló por payload inválido (`204` sin cuerpo, forma, `id` distinto del pasaje pedido, texto vacío o con marcado, metadatos sin atribución utilizable) | `{"provider":"youversion","reason":"invalid_payload"}` |
| (YouVersion) Se intentó y falló por red | `{"provider":"youversion","reason":"network"}` |
| (YouVersion) Se intentó y se agotó `YOUVERSION_TIMEOUT` | `{"provider":"youversion","reason":"timeout","timeout":"5s"}` |
| (API Biblia en español) Se intentó y falló por estado no 2xx: `404`, `422`, `429`, `5xx`, o un `3xx`, que nunca se sigue | `{"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":503}`. Con un `429` que traiga `Retry-After` en segundos, también `retryAfter`, como con YouVersion |
| (API Biblia en español) Se intentó y falló por payload inválido (forma, rango inexacto, `id` de otra traducción o de otro versículo, otro número antes del texto, textos repetidos, texto vacío o con marcado) | `{"provider":"spanish-bible-api","reason":"invalid_payload"}` |
| (API Biblia en español) Se intentó y falló por red | `{"provider":"spanish-bible-api","reason":"network"}` |
| (API Biblia en español) Se intentó y se agotó `SPANISH_BIBLE_TIMEOUT` | `{"provider":"spanish-bible-api","reason":"timeout","timeout":"10s"}` |

Con `FALLBACK_ENABLED=false` no hay `details.fallback`. Si un respaldo responde bien, no hay error: `200` con su nombre en `provider` (§2.3). Las filas de YouVersion sólo se ven con `SPANISH_BIBLE_ENABLED=false`: con API Biblia en español activa, el último intento de `nvi` es siempre el suyo. `details` sigue siendo un objeto abierto en el esquema del sobre (§4), así que `fallback`, y dentro de él `retryAfter`, son añadidos compatibles.

Reglas de precedencia:

1. `POST /favorites`: E2 (sobre los bytes recibidos, BOM incluido) → se ignora un BOM UTF-8 inicial → E1 → E3 → E4 y E17 (un único `VALIDATION_ERROR` que acumula todas las entradas; E17 sólo si `book`, `chapter` y `verse` no tienen otra incidencia) → E6 → (duplicado E13 / creación) → E12. E6 sólo aplica al tipo `topic` y E17 sólo al tipo `verse`, así que nunca coinciden.
2. `GET /topics/{id}/verses`: E6 → E5 → intento con Bible API → si falla, un intento con cada respaldo activo de la versión, en orden (`rv1960`: bolls.life; `nvi`: YouVersion y API Biblia en español; §2.3) → el primero que responde bien da el `200`; si no responde bien ninguno, el error de Bible API con `details.fallback` del último que se intentó. Dentro de cada intento, E11 (o `fallback.reason = "timeout"`) tiene prioridad sobre los demás motivos si el plazo de ese intento ya expiró (`ctx.Err() == context.DeadlineExceeded`); si no, cuenta el **primer** error ocurrido.
3. Un duplicado (E13) se resuelve sin escribir en disco, por tanto nunca produce E12.

Garantía de AC4: tras un `STORAGE_WRITE_FAILED`, `GET /api/v1/favorites` devuelve exactamente la lista previa a la operación fallida, y el archivo en disco conserva su contenido previo íntegro (JSON válido).

## 6. Configuración (variables de entorno)

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. El `HEALTHCHECK` de la imagen Docker consulta `/health` en este mismo puerto (T-03), no en un 8080 fijo. |
| `BIBLE_API_BASE_URL` | `https://bibleapi.atticus64.deno.net` (desde 2026-12-09; antes `https://bible-api.deno.dev`, que ya no resuelve en DNS) | URL base del proveedor principal (sin `/` final; se recorta si la trae). **Hoy ese host responde `200` sin datos** a toda lectura de versículos (E9), así que el texto lo sirve el respaldo. Se mantiene por defecto para que el servicio vuelva a usar Bible API sin cambios el día que recargue sus datos. |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo total (formato `time.ParseDuration`, > 0) del intento con Bible API: obtener todas las referencias de un tema. |
| `FALLBACK_ENABLED` | `true` | Interruptor de **todos** los respaldos: bolls.life, YouVersion y API Biblia en español (§2.3). Valores de `strconv.ParseBool`: `true`/`false`, `1`/`0`, `t`/`f`, `TRUE`/`FALSE`, `True`/`False`. Con `false` el servicio sólo usa Bible API y los errores no llevan `details.fallback`. |
| `FALLBACK_BASE_URL` | `https://bolls.life` | URL base del respaldo (misma validación que `BIBLE_API_BASE_URL`; la `/` final se recorta). El cliente habla la API de bolls.life (`POST {base}/get-verses/` desde 2026-12-10; antes, `get-paralel-verses`), así que sólo puede apuntar a bolls.life o al proveedor falso (`http://localhost:8081` o `http://fakeprovider:8081`). |
| `FALLBACK_TIMEOUT` | `5s` | Plazo total (formato `time.ParseDuration`, > 0) del intento con bolls.life. Peor caso de la petición: `BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT`. |
| `FALLBACK_CACHE_TTL` | `24h` | (2026-12-10) Vida (formato `time.ParseDuration`, ≥ 0) de cada entrada de la caché en memoria de los éxitos de bolls.life (§2.3). `0` desactiva la caché. Sin efecto con `FALLBACK_ENABLED=false`. No afecta a YouVersion ni a API Biblia en español, cuyas cachés siguen el `Cache-Control` de cada respuesta. |
| `YOUVERSION_APP_KEY` | vacío | (2026-12-15) App Key de YouVersion Platform del operador, **secreta**. Sólo se lee del entorno, p. ej. desde un `.env` que Git y Docker ignoran (plantilla: `.env.example`). Se recortan los espacios de los extremos; el resto deben ser caracteres ASCII visibles, sin comillas. Vacía → YouVersion inactivo, y la NVI llega de API Biblia en español (2026-12-18). Nunca se registra, ni siquiera en parte, ni aparece en errores o respuestas. |
| `YOUVERSION_ENABLED` | `true` | (2026-12-15) Interruptor de YouVersion, con los valores de `strconv.ParseBool`. YouVersion sólo está activo con `FALLBACK_ENABLED=true`, `YOUVERSION_ENABLED=true` y clave. Con `false` se desactiva sin quitar la clave del `.env`. |
| `YOUVERSION_BASE_URL` | `https://api.youversion.com` | (2026-12-15) Origen de la API de YouVersion, **sin ruta**: el cliente añade `/v1/…`. Una ruta (p. ej. `/v1`), una consulta, un fragmento o credenciales en la URL son un error; la `/` final se recorta. Debe usar `https`, para que la clave no viaje sin cifrar. Se admite `http` sólo hacia una IP de loopback (`127.0.0.0/8` o `::1`, sin zona) o hacia un nombre sin puntos que empiece por una letra y sólo tenga letras ASCII, cifras, `-` o `_`: `localhost` o un servicio de Compose, como `http://fakeprovider:8081` (T-14). La API no distingue un servicio de Compose de otro equipo de la red con un nombre así (`http://nas:8081`); hacia ese equipo, la clave viajaría sin cifrar. |
| `YOUVERSION_BIBLE_ID` | `128` | (2026-12-15) Edición de la NVI en YouVersion: `128` («Nueva Versión Internacional 2025»), `2664` (NVI 2015) o `1637` (NVI en castellano peninsular). Cualquier otro valor es un error, porque serviría otra traducción como `nvi`. La licencia de Biblica de esa edición debe estar aceptada en el Platform Portal. |
| `YOUVERSION_TIMEOUT` | `5s` | (2026-12-15) Plazo total (formato `time.ParseDuration`, > 0) del intento con YouVersion: metadatos y todos los versículos del tema. Si se agota, la NVI se pide a API Biblia en español, con su propio plazo. |
| `SPANISH_BIBLE_ENABLED` | `true` | (2026-12-18) Interruptor de API Biblia en español, el respaldo de `nvi` que no necesita clave, con los valores de `strconv.ParseBool`. Está activa con `FALLBACK_ENABLED=true` y `SPANISH_BIBLE_ENABLED=true`. |
| `SPANISH_BIBLE_BASE_URL` | `https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev` | (2026-12-18) URL base de API Biblia en español, **con su ruta** (`/dev`): el cliente añade `/api/books/…`. Misma validación que `BIBLE_API_BASE_URL`; la `/` final se recorta. Sólo puede apuntar a esa API o al proveedor falso. |
| `SPANISH_BIBLE_TIMEOUT` | `10s` | (2026-12-18; `5s` hasta el 2026-12-20) Plazo total (formato `time.ParseDuration`, > 0) del intento con API Biblia en español: todas las referencias del tema. Peor caso de `nvi`: `BIBLE_API_TIMEOUT + SPANISH_BIBLE_TIMEOUT`, más `YOUVERSION_TIMEOUT` si YouVersion está activo. |
| `FAVORITES_FILE` | `data/favorites.json` (relativo al directorio de trabajo); en la imagen Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin (estándar). |

Una variable vacía equivale a no definida (se usa el defecto). Los valores inválidos hacen que el proceso termine al arrancar, con un mensaje claro y código de salida ≠ 0:
- `PORT` no numérico.
- `BIBLE_API_TIMEOUT`, `FALLBACK_TIMEOUT`, `YOUVERSION_TIMEOUT` o `SPANISH_BIBLE_TIMEOUT` no parseables o ≤ 0.
- `FALLBACK_CACHE_TTL` no parseable o < 0.
- `BIBLE_API_BASE_URL`, `FALLBACK_BASE_URL` o `SPANISH_BIBLE_BASE_URL` sin esquema `http`/`https` o sin host.
- `YOUVERSION_BASE_URL` fuera de la regla de la tabla.
- `FALLBACK_ENABLED`, `YOUVERSION_ENABLED` o `SPANISH_BIBLE_ENABLED` fuera de los valores de `strconv.ParseBool`.
- `YOUVERSION_BIBLE_ID` distinto de `128`, `2664` y `1637`.
- `YOUVERSION_APP_KEY` con espacios interiores, comillas o caracteres que no sean ASCII visible. Su mensaje de error nombra la variable, pero **nunca muestra su valor**.

`FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT`, `FALLBACK_CACHE_TTL` y todas las `YOUVERSION_*` y `SPANISH_BIBLE_*` se validan aunque su respaldo esté desactivado o falte la clave. El log de arranque indica si YouVersion está activo y, si no, por qué (`fallback disabled`, `disabled` o `no key`), y si lo está API Biblia en español. Nunca incluye la clave.

**Archivo `.env` (2026-12-15).** Docker Compose lee el `.env` del directorio del proyecto para rellenar las variables de `docker-compose.yml`, y así la clave llega al contenedor `api`. Con `go run` o en las pruebas en vivo hay que cargarlo a mano en la sesión: el servicio sólo lee el entorno, nunca el archivo. `.env` y `.env.*` están en `.gitignore`, y desde el 2026-12-15 también en `.dockerignore`. Los dos los ignoran en cualquier carpeta del proyecto, no sólo en la raíz (T-13). `.env.example` es una excepción sólo para Git, que lo versiona como plantilla; Docker también lo ignora. Así, la clave no entra en el contexto de construcción de la imagen, ni siquiera en la etapa de compilación.

Proveedor falso (`cmd/fakeprovider`, emula a **los cuatro** proveedores en el mismo puerto):

| Variable | Defecto | Efecto |
|---|---|---|
| `FAKE_PROVIDER_ADDR` | `:8081` | Dirección de escucha. |
| `FAKE_PROVIDER_DELAY` | `0s` | Retardo de cada lectura de Bible API (`/api/read/…`), para demostrar `504`. |
| `FAKE_PROVIDER_FAIL_STATUS` | vacío | Estado con el que responde cada lectura de Bible API (p. ej. `500`, para demostrar `502`). |
| `FAKE_PROVIDER_EMPTY` | `false` | Con `true`, cada lectura de Bible API responde `200 []`, como el host real desde 2026-12-09 (para demostrar el respaldo sin red). |
| `FAKE_BOLLS_DELAY` | `0s` | Retardo de cada `POST /get-verses/` (bolls.life; antes del 2026-12-10, `get-paralel-verses`). Respeta la cancelación de la petición. |
| `FAKE_BOLLS_FAIL_STATUS` | vacío | Estado con el que responde cada `POST /get-verses/` (p. ej. `503`, o `429` para demostrar el límite de tasa). |
| `FAKE_YV_DELAY` | `0s` | (2026-12-15) Retardo de cada petición a las rutas de YouVersion (`/v1/…`). Respeta la cancelación de la petición. |
| `FAKE_YV_FAIL_STATUS` | vacío | (2026-12-15) Estado con el que responde cada petición a `/v1/…`, con el cuerpo de YouVersion para ese estado. `401` y `403` sirven para demostrar una clave no válida y una licencia no aceptada. `429` responde `text/plain` con `Retry-After: 30`. |
| `FAKE_YV_CACHE_CONTROL` | vacío | (2026-12-15) Valor de `Cache-Control` en cada respuesta `200` de `/v1/…`, p. ej. `public, max-age=60` para demostrar la caché. Vacío → sin cabecera, y por tanto sin caché. |
| `FAKE_SB_DELAY` | `0s` | (2026-12-18) Retardo de cada petición a la ruta de API Biblia en español (`/api/books/…`). Respeta la cancelación de la petición. |
| `FAKE_SB_FAIL_STATUS` | vacío | (2026-12-18) Estado con el que responde cada petición a `/api/books/…` (p. ej. `503`), con un cuerpo `application/problem+json`, como la API real. |
| `FAKE_SB_CACHE_CONTROL` | vacío | (2026-12-18) Valor de `Cache-Control` en cada respuesta `200` de `/api/books/…`, p. ej. `public, max-age=60` para demostrar la caché. Vacío → sin cabecera, y por tanto sin caché. |
| `FAKE_SB_OTHER_TRANSLATION` | `false` | (2026-12-18) Con `true`, las peticiones de la NVI reciben los `id` y los textos de marcador de RVR1960, para demostrar que el servicio responde `502` y nunca otra traducción. |

El proveedor falso exige la cabecera `X-YVP-App-Key` no vacía en `/v1/…` (si falta, `401`), pero acepta cualquier valor: en las demos se usa una clave de marcador, nunca la real.

**Archivo `fake.env` (2026-12-18).** Reúne las cuatro URLs base, todas hacia el proveedor falso de Compose y sin ninguna clave. Las demos sin red se arrancan con `docker compose --env-file fake.env --profile fake up --build`. Con `--env-file`, Compose no lee el `.env`, así que la clave real no entra en ellas. Las variables de la sesión o de la línea de comandos tienen prioridad sobre el archivo.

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
| AC1 | §2.3: los cinco temas, `rv1960` por defecto y, en `nvi`, las mismas referencias, garantizadas por la regla de rango exacto. Con Bible API sin datos, cada versión se sirve desde sus respaldos, sin configurar nada. **`rv1960`, desde bolls.life:** para no alcanzar su límite de tasa, el respaldo hace una petición por tema y guarda sus éxitos en memoria; tras una ráfaga, `rv1960` puede responder `502` con `upstreamStatus: 429` durante unos minutos. **`nvi`, desde API Biblia en español (2026-12-18):** sin clave. Con la clave del operador y la licencia de Biblica aceptada en el Platform Portal, responde antes YouVersion (2026-12-15); sin la licencia, su `403` no impide servir la NVI. Si API Biblia en español desaparece o retira la NVI, `nvi` responde `502`, nunca otra traducción. |
| AC2 | §2.4–2.6, §7 (crear/listar/eliminar ambos tipos, sólo versículos devueltos por la API, persistencia, duplicado = 200 sin nuevo registro). |
| AC3 | §1 (BOM, sin redirecciones), §5 (E1–E11 con `details.fallback`, también los de YouVersion y API Biblia en español, con `retryAfter`, y E14–E17). |
| AC4 | §2.6, §5 (E12 y garantía), §7 (escritura atómica). |
| AC5 | Este documento, `docs/*/plan.md` y el README; el Reviewer contrasta la implementación con §1–§7. Las desviaciones del enunciado (bolls.life, YouVersion y API Biblia en español) están documentadas en §2.3 y son visibles en cada respuesta (`provider`). El crédito de la NVI va en `attribution`. El límite de tasa de bolls.life, su síntoma y la espera necesaria constan en §2.3 y en el README. También constan allí los límites de API Biblia en español, cómo obtener y guardar la clave de YouVersion, que es opcional, y por qué nunca sale del servidor (§6). |

## 9. Historial de cambios

| Commit | Cambio | Secciones |
|---|---|---|
| `f6ffa32` | Versión inicial del contrato. | todas |
| `plan: address review findings T-01 T-02 T-03 F-01 F-02` | Correcciones tras la revisión `ae3e553`: **T-01** rango exacto del proveedor o `502 invalid_payload`; **T-02** sin redirecciones de barra final ni de ruta corregida, `404 ROUTE_NOT_FOUND`; **T-03** `HEALTHCHECK` en el `PORT` configurado; **F-01** se ignora un BOM UTF-8 inicial en el cuerpo; **F-02** un favorito de versículo debe estar en el catálogo (E17) y los ejemplos pasan de Juan 3:16 a Juan 15:16. | §1, §2.3, §2.4, §2.5, §3, §5, §6, §7, §8 |
| `plan: default to the new Bible API host and add bolls.life fallback` | Cambio de entorno del 2026-12-09 (`docs/challenge.md`): `BIBLE_API_BASE_URL` pasa a `https://bibleapi.atticus64.deno.net`; respaldo automático bolls.life (sólo `rv1960`, tema completo, sin mezclar proveedores, rango exacto, limpieza de HTML); plazos separados `BIBLE_API_TIMEOUT` + `FALLBACK_TIMEOUT`; campo `provider` en la respuesta de §2.3; `details.fallback` en E8–E11 (estado y `code` siguen siendo los de Bible API); variables `FALLBACK_ENABLED`, `FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT` y `FAKE_PROVIDER_EMPTY`, `FAKE_BOLLS_DELAY`, `FAKE_BOLLS_FAIL_STATUS`. Desviación consciente del enunciado documentada en §2.3. | §1, §2, §2.3, §5, §6, §8 |
| `plan: decisions for T-08, T-09 and T-10` | Correcciones tras la revisión `c14d91f`. **T-08:** el `text` del respaldo nunca contiene `<`, `>` ni entidades HTML; si queda alguno, `invalid_payload`. **T-10:** bolls.life limita la tasa (`429`, sin `Retry-After`), así que el respaldo hace una sola petición por tema (`POST /get-verses/`), guarda sus éxitos en una caché en memoria que sólo se consulta tras fallar Bible API (`FALLBACK_CACHE_TTL`, defecto `24h`) y no reintenta; el proveedor falso emula la ruta nueva. T-09 sólo afecta a los tests (`docs/topics/plan.md` §11.2). | §2.3, §6, §8 |
| `plan: decision for T-11` | Tras la re-verificación `a02f6f2`, se precisa la garantía de T-08: «entidad HTML» es cualquier referencia de carácter, con o sin `;`, es decir, ningún `&` seguido de una letra o de `#` (`docs/topics/plan.md` §11.7). | §2.3 |
| `plan: serve nvi through YouVersion Platform` | Cambio de entorno del 2026-12-15 (`docs/challenge.md`), decidido por el usuario: YouVersion Platform pasa a ser el respaldo de `nvi`. Se activa con la clave del operador (`YOUVERSION_APP_KEY`, sólo desde el entorno y nunca expuesta). La edición se elige con `YOUVERSION_BIBLE_ID` (`128` por defecto; sólo `128`, `2664` y `1637`). Se hace una petición por versículo en formato texto, sin ningún marcado. El campo `attribution` va junto a `provider: "youversion"`. La caché sigue el `Cache-Control` de cada respuesta. Un `429` lleva `details.fallback.retryAfter` y abre una pausa sin peticiones. Sin clave, `nvi` mantiene el `502` documentado. Se añaden las variables `YOUVERSION_*` y `FAKE_YV_*`, y `.env` entra en `.dockerignore` (`docs/topics/plan.md` §12). | §1, §2, §2.3, §5, §6, §8 |
| `plan: decisions for T-12, T-13 and T-14` | Correcciones tras la revisión `50c4624`. **T-13:** Docker ignora `.env` y `.env.*` en cualquier carpeta del proyecto, no sólo en la raíz. **T-14:** por `http`, `YOUVERSION_BASE_URL` sólo admite una IP de loopback sin zona o un nombre sin puntos con letras ASCII, cifras, `-` y `_` que empiece por una letra. El contrato ya no dice que la clave nunca sale sin cifrar de la máquina, porque un nombre así también puede ser otro equipo de la red. T-12 sólo afecta a los tests (`docs/topics/plan.md` §13). | §2.3, §6 |
| `plan: serve nvi through API Biblia en español` | Decisión del usuario del 2026-12-18 (`docs/challenge.md`): API Biblia en español, que no necesita clave, sirve `nvi` cuando falla Bible API y, si está activo, también YouVersion, que queda como opción. El servicio prueba en orden todos los respaldos de la versión, y `details.fallback` describe el último que se intentó. `provider` gana el valor `"spanish-bible-api"`. `attribution` pasa a estar en toda respuesta `nvi`, con una línea fija cuando el proveedor no envía la suya. Se añaden las variables `SPANISH_BIBLE_*` y `FAKE_SB_*`, y el archivo `fake.env` para las demos sin red (`docs/topics/plan.md` §14). Además, §6 precisa que Docker ignora también `.env.example`: la excepción es sólo de Git. | §1, §2, §2.3, §5, §6, §8 |
| `plan: decisions for T-15, T-16 and T-17` | Correcciones tras la primera fase de la revisión (`1c5d4d0`), todas sobre API Biblia en español. **T-15:** un solo versículo se pide junto con un vecino, para que cada respuesta se compruebe a sí misma y ningún aviso salga como texto de la NVI. **T-16:** cualquier otra cifra antes de la primera letra → `invalid_payload`. **Plazo** (observación de la revisión): `SPANISH_BIBLE_TIMEOUT` pasa de `5s` a `10s` por defecto. T-17 sólo afecta a los tests (`docs/topics/plan.md` §15). | §2.3, §5, §6 |
