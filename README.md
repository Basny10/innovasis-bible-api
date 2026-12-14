# Innovasis Bible API

API REST en Go (Gin) que devuelve versículos en español por tema (Reina Valera 1960 o Nueva Versión Internacional) obtenidos de [Bible API](https://docs-bible-api.netlify.app/api/verses), con [bolls.life](https://bolls.life) como respaldo automático para `rv1960`, y permite guardar temas y versículos favoritos en un archivo JSON local.

- Especificación: [`docs/challenge.md`](docs/challenge.md)
- **Contrato HTTP (fuente de verdad)**: [`docs/contract.md`](docs/contract.md)
- Planes por slice: [`docs/topics/plan.md`](docs/topics/plan.md), [`docs/favorites/plan.md`](docs/favorites/plan.md)
- Notas del Worker (desviaciones del plan): [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md), [`docs/favorites/worker-notes.md`](docs/favorites/worker-notes.md)
- Flujo de agentes: [`AGENTS.md`](AGENTS.md)

> **Aviso sobre el proveedor (2026-12-09).** Bible API se mudó a `https://bibleapi.atticus64.deno.net`, el nuevo valor por defecto de `BIBLE_API_BASE_URL` (el host anterior, `bible-api.deno.dev`, ya no resuelve en DNS). Pero el host nuevo **no tiene datos de versículos**: toda lectura responde `200 []`. Por eso el servicio usa **bolls.life** como **respaldo automático**:
>
> - Bible API se consulta siempre primero. Si falla por cualquier motivo, falta de datos incluida, se pide el **tema completo** a bolls.life. Una respuesta nunca mezcla proveedores, y el campo `provider` (`"bible-api"` o `"bolls.life"`) dice cuál sirvió el texto.
> - El respaldo **sólo cubre `rv1960`**, porque bolls.life tiene retirada la NVI. Mientras Bible API no recargue sus datos, `?version=nvi` responde `502 PROVIDER_ERROR` con `details.fallback.reason: "unsupported_version"`. Nunca se sirve otra traducción con la etiqueta `nvi`.
> - **Límite de tasa de bolls.life (2026-12-10).** bolls.life limita la tasa: responde `429`, sin `Retry-After`, y el bloqueo dura minutos. El síntoma es un `502 PROVIDER_ERROR` con `details.fallback.upstreamStatus: 429`. Espere unos 5 minutos y repita; no lance M-T-7 justo después de las pruebas en vivo. Para no provocarlo, el respaldo pide cada tema en **una sola petición** (`POST /get-verses/`), sin reintentos, y guarda sus éxitos en una **caché en memoria**: un tema ya servido no vuelve a llamar a bolls.life durante `FALLBACK_CACHE_TTL` (por defecto `24h`) mientras el proceso siga vivo. Bible API se sigue consultando primero en cada petición.
> - Es una desviación consciente del enunciado («el texto se recupera de Bible API»), documentada en el contrato (§2.3). `FALLBACK_ENABLED=false` restaura el comportamiento estricto: sin respaldo, los versículos responden `502 PROVIDER_ERROR` con `reason: "invalid_payload"`.
> - Para una demo sin red use el **proveedor falso** incluido (`cmd/fakeprovider`). Emula a los dos proveedores con **texto de marcador** (`[rv1960] Juan 15:16 — texto de prueba`), nunca con texto bíblico real.
>
> Favoritos funciona siempre, con o sin proveedores.

## Requisitos

- **Docker** con Docker Compose v2 (`docker compose`), o
- **Go 1.27+** (para ejecutar sin Docker y correr los tests).

## Ejecutar con Docker

Desde un clon limpio:

```bash
git clone https://github.com/Basny10/innovasis-bible-api.git
cd innovasis-bible-api

# Proveedores reales (valores por defecto): Bible API y, como respaldo, bolls.life
docker compose up --build
```

Hoy (Bible API sin datos), `rv1960` responde `200` con `"provider":"bolls.life"`, salvo cuando bolls.life limita la tasa, y `nvi` responde `502` (ver el aviso).

Demo sin red: la API y el proveedor falso (perfil `fake`), con las dos URLs apuntando al falso:

```bash
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build
```

PowerShell:

```powershell
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_BASE_URL = "http://fakeprovider:8081"
docker compose --profile fake up --build
# Al terminar (Ctrl+C): en PowerShell las variables siguen definidas en toda la sesión
# y las heredarían los siguientes "docker compose". Quítelas:
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL
```

La API queda en `http://localhost:8080` y el proveedor falso en `http://localhost:8081`.

Otras variantes:

```bash
# Demo del respaldo sin red: el Bible API falso responde sin datos, como el real hoy,
# y responde el bolls.life falso (M-T-14)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build

# Comportamiento estricto del enunciado, sin respaldo (hoy: 502 "invalid_payload"; M-T-13)
FALLBACK_ENABLED=false docker compose up --build

# Otro proveedor compatible con Bible API
BIBLE_API_BASE_URL=https://mi-espejo-de-bible-api.example docker compose up --build

# 502 upstream_status y 504 timeout de Bible API, sin respaldo para aislarlos (M-T-8 y M-T-9)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_ENABLED=false FAKE_PROVIDER_FAIL_STATUS=500 docker compose --profile fake up --build
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_ENABLED=false FAKE_PROVIDER_DELAY=10s docker compose --profile fake up --build

# Fallan los dos: error de Bible API con details.fallback (M-T-15 y M-T-16)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503 docker compose --profile fake up --build
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s docker compose --profile fake up --build

# Caché del respaldo: como M-T-14, pero sin caché (M-T-17)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_EMPTY=true FALLBACK_CACHE_TTL=0 docker compose --profile fake up --build

# bolls.life limita la tasa (429), sin red (M-T-18)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_EMPTY=true FAKE_BOLLS_FAIL_STATUS=429 docker compose --profile fake up --build

# Detener (conserva los favoritos) / detener y borrar los favoritos
docker compose --profile fake down
docker compose --profile fake down -v
```

En bash, `VAR=valor docker compose …` sólo afecta a ese comando. En PowerShell, `$env:VAR` dura toda la sesión. Antes de cambiar de variante (en especial antes de probar los proveedores reales, M-T-7), detenga la demo y quite las variables:

```powershell
docker compose --profile fake down
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_ENABLED, Env:FALLBACK_BASE_URL, Env:FALLBACK_TIMEOUT, Env:FALLBACK_CACHE_TTL, Env:FAKE_PROVIDER_DELAY, Env:FAKE_PROVIDER_FAIL_STATUS, Env:FAKE_PROVIDER_EMPTY, Env:FAKE_BOLLS_DELAY, Env:FAKE_BOLLS_FAIL_STATUS -ErrorAction SilentlyContinue

# Proveedores reales: sin variables
docker compose up --build

# Demo del respaldo sin red (M-T-14)
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_BASE_URL = "http://fakeprovider:8081"; $env:FAKE_PROVIDER_EMPTY = "true"
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:FAKE_PROVIDER_EMPTY

# 502 upstream_status de Bible API sin respaldo (M-T-8; para el 504 de M-T-9, use $env:FAKE_PROVIDER_DELAY = "10s")
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_ENABLED = "false"; $env:FAKE_PROVIDER_FAIL_STATUS = "500"
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_ENABLED, Env:FAKE_PROVIDER_FAIL_STATUS
```

Para comprobar qué URLs usará la API: `docker compose config | Select-String "BIBLE_API_BASE_URL|FALLBACK_"` (PowerShell) o `docker compose config | grep -E "BIBLE_API_BASE_URL|FALLBACK_"` (bash).

La imagen se construye en varias etapas, corre como usuario no root (`uid 10001`) y guarda los favoritos en el volumen con nombre `favorites-data` montado en `/data` (`FAVORITES_FILE=/data/favorites.json`). Su `HEALTHCHECK` consulta `/health` en el `PORT` configurado (por defecto `8080`), así que con `docker run -e PORT=9090 -p 9090:9090 …` el contenedor también queda `healthy` (M-T-12).

## Ejecutar con Go

Dos terminales desde la raíz del repo:

```bash
# Terminal 1: proveedor falso en :8081 (emula a Bible API y a bolls.life)
go run ./cmd/fakeprovider

# Terminal 2: API en :8080 apuntando al proveedor falso
BIBLE_API_BASE_URL=http://localhost:8081 FALLBACK_BASE_URL=http://localhost:8081 go run ./cmd/api
```

PowerShell (terminal 2):

```powershell
$env:BIBLE_API_BASE_URL = "http://localhost:8081"; $env:FALLBACK_BASE_URL = "http://localhost:8081"
go run ./cmd/api
# Al terminar (Ctrl+C), quite las variables de la sesión:
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL
```

Sin variables, `go run ./cmd/api` usa los proveedores reales.

Los favoritos se guardan por defecto en `data/favorites.json` (relativo al directorio de trabajo; ignorado por Git).

## Variables de entorno

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. El `HEALTHCHECK` de la imagen consulta `/health` en este puerto. |
| `BIBLE_API_BASE_URL` | `https://bibleapi.atticus64.deno.net` | URL base del proveedor principal (la `/` final se recorta). Hoy responde `200` sin datos a toda lectura de versículos, así que el texto lo sirve el respaldo. Se mantiene por defecto para volver a Bible API sin cambios el día que recargue sus datos. Proveedor falso: `http://localhost:8081` (Go) o `http://fakeprovider:8081` (compose). |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo **total** (formato `time.ParseDuration`, > 0) del intento con Bible API: todas las referencias de un tema. |
| `FALLBACK_ENABLED` | `true` | Activa el respaldo bolls.life. Valores de `strconv.ParseBool` (`true`/`false`, `1`/`0`, `t`/`f`, `TRUE`/`FALSE`, `True`/`False`). Con `false` sólo se usa Bible API y los errores no llevan `details.fallback`. |
| `FALLBACK_BASE_URL` | `https://bolls.life` | URL base del respaldo (misma validación que `BIBLE_API_BASE_URL`). Habla la API de bolls.life (`POST {base}/get-verses/`, una petición por tema), así que sólo puede apuntar a bolls.life o al proveedor falso. |
| `FALLBACK_TIMEOUT` | `5s` | Plazo total (> 0) del intento con bolls.life. Los dos plazos son separados y uno sigue al otro: el peor caso de una petición es `BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT` (10 s por defecto). |
| `FALLBACK_CACHE_TTL` | `24h` | Vida (formato `time.ParseDuration`, ≥ 0) de cada éxito del respaldo en la caché en memoria, por tema y versión. `0` desactiva la caché. Sólo se consulta cuando Bible API ya falló, así que Bible API sigue respondiendo primero en cada petición. Es de cada proceso, se pierde al reiniciar y nunca se escribe en disco ni en los logs. |
| `FAVORITES_FILE` | `data/favorites.json`; en Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin. |

Una variable vacía equivale a no definida. Valores inválidos (`PORT` no numérico; un plazo no parseable o ≤ 0; `FALLBACK_CACHE_TTL` no parseable o < 0, como `-1s` o `1` sin unidad; una URL sin esquema `http`/`https` o sin host; `FALLBACK_ENABLED` fuera de los valores de `strconv.ParseBool`) hacen que el proceso termine al arrancar con un mensaje claro y código de salida ≠ 0. `FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT` y `FALLBACK_CACHE_TTL` se validan aunque el respaldo esté desactivado.

Proveedor falso (`cmd/fakeprovider`), que emula a los dos proveedores en el mismo puerto:

| Variable | Defecto | Efecto |
|---|---|---|
| `FAKE_PROVIDER_ADDR` | `:8081` | Dirección de escucha. |
| `FAKE_PROVIDER_DELAY` | `0s` | Retardo de cada lectura de Bible API (`/api/read/…`), para demostrar `504`. |
| `FAKE_PROVIDER_FAIL_STATUS` | vacío | Estado con el que responde cada lectura de Bible API (p. ej. `500`). |
| `FAKE_PROVIDER_EMPTY` | `false` | Con `true`, cada lectura de Bible API responde `200 []`, como el host real hoy (demo del respaldo sin red). |
| `FAKE_BOLLS_DELAY` | `0s` | Retardo de cada `POST /get-verses/` (bolls.life). |
| `FAKE_BOLLS_FAIL_STATUS` | vacío | Estado con el que responde cada `POST /get-verses/` (p. ej. `429`, como cuando bolls.life limita la tasa, o `503`). |

## Endpoints

Resumen; el detalle (cuerpos, esquemas JSON, tabla de errores y precedencias) está en [`docs/contract.md`](docs/contract.md).

| Método | Ruta | Éxito | Errores principales |
|---|---|---|---|
| `GET` | `/health` | `200 {"status":"ok"}` | — |
| `GET` | `/api/v1/topics` | `200` catálogo de 5 temas | — |
| `GET` | `/api/v1/topics/{topicId}/verses?version=rv1960\|nvi` | `200` versículos del tema y `provider` | `404 TOPIC_NOT_FOUND`, `400 INVALID_VERSION`, `502 PROVIDER_ERROR`, `504 PROVIDER_TIMEOUT` (con `details.fallback` cuando corresponde) |
| `GET` | `/api/v1/favorites` | `200 {"favorites":[…]}` | — |
| `POST` | `/api/v1/favorites` | `201` nuevo / `200` duplicado (devuelve el existente) | `400 INVALID_JSON`, `400 UNKNOWN_FAVORITE_TYPE`, `400 VALIDATION_ERROR`, `404 TOPIC_NOT_FOUND`, `413 PAYLOAD_TOO_LARGE`, `500 STORAGE_WRITE_FAILED` |
| `DELETE` | `/api/v1/favorites/{id}` | `204` | `404 FAVORITE_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |

Temas: `soul` (Alma), `election` (Elección), `baptism` (Bautismo), `holy-supper` (Santa Cena), `clothing` (Vestimenta). Sin `version` se usa `rv1960`; `nvi` devuelve exactamente las mismas referencias. Si cualquier referencia falla, la petición completa falla (todo o nada). Para cada referencia `desde-hasta` del catálogo, el proveedor debe devolver exactamente esos versículos, sin huecos, extras ni repetidos; si no, la respuesta es `502 PROVIDER_ERROR` con `reason: "invalid_payload"`, nunca una lista incompleta. Así `rv1960` y `nvi` no pueden devolver referencias distintas.

Respuesta (texto de marcador del proveedor falso en su papel de bolls.life, ya limpio):

```json
{"topic":{"id":"soul","name":"Alma"},"version":"rv1960","provider":"bolls.life","verses":[{"book":"Génesis","chapter":2,"verse":7,"text":"[RV1960] Génesis 2:7 — texto de prueba, respaldo bolls","version":"rv1960"}, …]}
```

Proveedor de respaldo (contrato §2.3):

- **Cuándo.** Cualquier fallo del intento con Bible API (red, estado no 2xx, payload inválido o vacío, rango inexacto, plazo vencido) activa el respaldo si `FALLBACK_ENABLED=true`, la versión es `rv1960` y el cliente sigue conectado.
- **Qué.** Se piden a bolls.life **todas** las referencias del tema, en **una sola petición** (`POST /get-verses/`) y sin reintentos (tampoco ante un `429`), y se descarta lo que hubiera devuelto Bible API: una respuesta nunca mezcla proveedores. El todo o nada y el rango exacto se aplican igual al respaldo.
- **Caché.** Los éxitos de bolls.life se guardan en memoria, por tema y versión, durante `FALLBACK_CACHE_TTL` (`24h`; `0` la desactiva). Sólo se consultan cuando el intento con Bible API ya falló y el respaldo aplica, y un acierto responde lo mismo que un intento nuevo (`200`, `"provider":"bolls.life"`). Los errores no se guardan. La línea `provider fallback used` del log lleva `cache=hit`, `cache=miss` o `cache=off`.
- **Texto.** De bolls.life se usa sólo `text`: los saltos `<br>` pasan a ser espacios, la cursiva `<i>` se quita conservando su contenido, se decodifican las entidades HTML y se colapsan los espacios. Cualquier otra etiqueta invalida el versículo (`invalid_payload`), y también lo invalida cualquier `<`, `>` o referencia de carácter HTML (un `&` seguido de una letra o de `#`, con o sin `;`) que quede tras la limpieza (una etiqueta sin cerrar, un `&lt;…&gt;` decodificado, una doble codificación como `&amp;lt`): el texto servido nunca lleva marcado. Un `&` seguido de un espacio o de un signo se conserva (`A & B`).
- **Plazos.** `BIBLE_API_TIMEOUT` y `FALLBACK_TIMEOUT` son separados, y el segundo empieza cuando termina el primer intento.
- **Si fallan los dos.** Estado, `code` y `details` son los del intento con Bible API (como sin respaldo), y `details.fallback` dice qué pasó con bolls.life:

```json
{"error":{"code":"PROVIDER_ERROR","message":"Bible API no respondió correctamente; inténtelo más tarde.","details":{"fallback":{"provider":"bolls.life","reason":"unsupported_version"},"reason":"invalid_payload"}}}
```

`details.fallback.reason` vale `upstream_status` (con `upstreamStatus`; `429` cuando bolls.life limita la tasa), `invalid_payload`, `network`, `timeout` (con `timeout`) o `unsupported_version` (`nvi`: bolls.life no se llama). Con `FALLBACK_ENABLED=false` no hay `details.fallback`.

Las rutas se comparan de forma exacta (distinguen mayúsculas y no admiten barra final) y nunca redirigen: `/api/v1/topics/`, `/health/`, `/api/v1/favorites/` o `/API/v1/topics` responden `404 ROUTE_NOT_FOUND` en JSON, sin `301`/`307` ni cabecera `Location`.

Todos los errores usan el mismo sobre:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "La solicitud contiene campos inválidos.", "details": { "fields": [ { "field": "chapter", "issue": "debe ser un entero entre 1 y 21 para Juan" } ] } } }
```

Cuerpos para crear favoritos:

```json
{"type":"topic","topicId":"baptism"}
{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}
```

Cada elemento de `verses` devuelto por `/topics/{id}/verses` se puede guardar tal cual añadiendo `"type":"verse"`. Al revés también: sólo se pueden guardar versículos que la API devuelve, es decir, que están dentro de alguna referencia del catálogo (`GET /api/v1/topics`). `Juan 15:16` o `1 Corintios 11:24` sí; `Juan 3:16` o `Salmos 150:176` no.

## Favoritos y persistencia

- Un único archivo JSON (`{"schemaVersion":1,"favorites":[…]}`), en orden de creación.
- Si el archivo no existe, la lista empieza vacía; se crea (con su directorio) en la primera escritura.
- Si el archivo existe pero está corrupto o tiene un `schemaVersion` desconocido, **la API no arranca** y el archivo no se toca.
- Cada escritura es atómica (archivo temporal en el mismo directorio → `fsync` → `rename`) y la memoria sólo cambia después de persistir: si la escritura falla se responde `500 STORAGE_WRITE_FAILED` y se conservan intactos los favoritos previos (en memoria y en disco).
- Duplicados: un tema por `topicId`; un versículo por (libro, capítulo, versículo, versión). La misma referencia en `rv1960` y `nvi` son dos favoritos. El duplicado responde `200` con el registro existente y no escribe en disco.
- `book` acepta el nombre canónico (`"1 Corintios"`) o el slug (`"1-corintios"`), sin distinguir mayúsculas; se guarda el nombre canónico.
- Favoritos **nunca** llama a un proveedor (ni a Bible API ni a bolls.life): el texto enviado por el cliente se guarda tal cual (validado y recortado).
- Un favorito de versículo sólo se acepta si (libro, capítulo, versículo) está dentro de una referencia de algún tema del catálogo, en cualquiera de las dos versiones. Si no, la respuesta es `400 VALIDATION_ERROR` con la entrada `{"field":"verse","issue":"no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, que se acumula con las demás incidencias (sólo aparece si `book`, `chapter` y `verse` son válidos por sí mismos). La comprobación usa el catálogo embebido, sin red. Los favoritos guardados antes de esta regla se siguen cargando, listando y borrando; volver a enviarlos da `400`.
- El cuerpo de `POST` debe ser JSON en UTF-8. Se ignora **un** BOM UTF-8 inicial (el que escribe, p. ej., `Set-Content -Encoding utf8`); dos BOM, un BOM tras espacios o un cuerpo en UTF-16 → `400 INVALID_JSON`. El BOM cuenta para el límite de 64 KiB.

Reiniciar sólo la API (los favoritos se conservan): `docker compose restart api`. Borrar los datos: `docker compose down -v`.

## Pruebas automáticas

Los tests no usan la red: los dos proveedores se simulan con `httptest` y los archivos con `t.TempDir()`. Las pruebas en vivo, que sí la usan, sólo se compilan con una etiqueta (ver más abajo).

```bash
go test ./...                 # unitarios + integración (router Gin completo)
go test -cover ./...          # con cobertura
go test -race ./...           # requiere cgo (Linux/macOS, o Windows con gcc)
```

Con Docker (incluye el detector de carreras, sin instalar Go), desde la raíz del repo. Use la variante de su terminal:

```bash
# Linux / macOS
docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -race ./...
```

```bash
# Git Bash (Windows): MSYS_NO_PATHCONV=1 evita que Git Bash convierta /src en
# C:/Program Files/Git/src, y pwd -W da la ruta del repo en formato Windows (C:/...)
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)":/src -w /src golang:1.27 go test -race ./...
```

```powershell
# PowerShell (Windows)
docker run --rm -v "${PWD}:/src" -w /src golang:1.27 go test -race ./...
```

Sin `MSYS_NO_PATHCONV=1`, la variante de Linux en Git Bash falla con `the working directory 'C:/Program Files/Git/src' is invalid`.

Organización:

- Unitarios por paquete: `internal/config`, `internal/apierr`, `internal/bible` (incluidos los números de libro), `internal/provider`, `internal/bibleapi` (formas objeto/array, cuerpo vacío, espacios, 502/504), `internal/bolls` (petición por lotes, limpieza del HTML, forma y rango exacto, estados sin reintento, redirecciones no seguidas, red y plazo), `internal/fakeprovider` (las dos rutas y sus opciones), `internal/topics` (catálogo, servicio concurrente todo-o-nada, lotes, respaldo: disparador, sin mezcla, plazos separados, `details.fallback`; caché con reloj falso; handler), `internal/favorites` (validación, almacén atómico con fallos inyectados, repositorio con rollback, handler).
- Integración: `internal/app/*_test.go` (router completo + proveedor falso + archivo real: reinicio, duplicados, fallo de escritura que conserva favoritos, listado con el proveedor caído). `topics_fallback_test.go` cubre el respaldo de extremo a extremo con el proveedor falso emulando a los dos proveedores. Los IDs de prueba del plan (`U-*`, `I-*`) aparecen como comentarios sobre cada test.

### Pruebas en vivo (opcionales)

LT-1…LT-4 ([`docs/topics/plan.md`](docs/topics/plan.md) §10.7.3 y §11.5.3) comprueban los proveedores reales:

- **LT-1.** bolls.life sirve las 20 referencias del catálogo en `rv1960`, en una sola petición, con texto limpio.
- **LT-2.** bolls.life sigue con la NVI retirada (una petición).
- **LT-3.** Bible API, en `rv1960` y `nvi`. Se salta mientras no tenga datos.
- **LT-4.** El servicio completo, de extremo a extremo, con `config.Load()`: como mucho 5 peticiones a bolls.life.

**Usan la red**, así que llevan la etiqueta de compilación `live`: no forman parte de `go test ./...` ni de los comandos anteriores. Respetan `BIBLE_API_BASE_URL` y `FALLBACK_BASE_URL`; sin ellas, usan los valores por defecto. Van de una en una, sin paralelismo, y `-p 1` hace que los paquetes también: como mucho **7 peticiones a bolls.life**, cada una tras una pausa de 5 s (≈ 1 min en total), y entre 50 y 80 a Bible API, que no tiene límite observado. Si bolls.life responde `429`, la prueba se salta («bolls.life limita la tasa (429): espere unos 5 minutos y repita») y las siguientes del paquete también, sin hacer peticiones. No imprimen texto bíblico: sólo referencias, cantidades y longitudes.

```bash
go test -tags live -run Live -count=1 -p 1 -v ./...

# Con Docker, Linux / macOS
docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

```bash
# Git Bash (Windows)
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)":/src -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

```powershell
# PowerShell (Windows)
docker run --rm -v "${PWD}:/src" -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

Resultado del 2026-12-13: LT-1, LT-2 y LT-4 pasan y LT-3 se salta («Bible API sin datos»), con 7 peticiones a bolls.life y ningún `429`. El detalle está en [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md).

## Guía de pruebas manuales (curl)

Arranque la demo sin red: `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build` (en PowerShell, las variables como en «Ejecutar con Docker»). Las dos URLs apuntan al proveedor falso, para que ni el respaldo use la red.

En PowerShell use `curl.exe` (no el alias `curl`) y pase los cuerpos JSON en un archivo: `curl.exe -si -X POST localhost:8080/api/v1/favorites --data "@body.json"`. En Windows PowerShell 5.1, cree el archivo así:

```powershell
# UTF-8 sin BOM (recomendado: respeta "—" y las tildes)
[IO.File]::WriteAllText("$PWD\body.json", '{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}')
curl.exe -si -X POST localhost:8080/api/v1/favorites --data "@body.json"

# También vale Set-Content -Encoding utf8: escribe UTF-8 con BOM, y la API ignora un BOM inicial
'{"type":"topic","topicId":"election"}' | Set-Content -Encoding utf8 body.json
curl.exe -si -X POST localhost:8080/api/v1/favorites --data "@body.json"
```

En PowerShell 5.1 evite: `Out-File` y `>` (escriben UTF-16 → `400 INVALID_JSON`); `Set-Content` sin `-Encoding` (escribe ANSI, así que `—` y las tildes llegan corruptas como `�`); y canalizar el JSON a `curl.exe` (`… | curl.exe --data "@-"`), porque PowerShell 5.1 lo convierte a ASCII y los caracteres no ASCII llegan como `?`.

En Git Bash para Windows, el `curl` que trae Git (`/mingw64/bin/curl`) corrompe los caracteres no ASCII pasados con `-d '…'`: el `—` de M-F-4 se guarda como `�` (la petición sigue dando `201`). Use el `curl.exe` de Windows (`/c/Windows/System32/curl.exe -d '…'`) o pase el cuerpo en un archivo UTF-8 (`curl --data-binary @body.json …`). Los cuerpos sólo ASCII, como los de temas, funcionan con cualquiera de los dos.

### Temas y versículos

| # | Comando | Esperado |
|---|---|---|
| M-T-1 | `curl -i localhost:8080/health` | `200 {"status":"ok"}` |
| M-T-2 | `curl -s localhost:8080/api/v1/topics` | 5 temas con sus referencias |
| M-T-3 | `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; done` | cada uno `200`, `"version":"rv1960"`, `"provider":"bible-api"`, ≥ 1 versículo |
| M-T-4 | `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | mismas referencias, textos `[nvi] …`, `"provider":"bible-api"` |
| M-T-5 | `curl -i "localhost:8080/api/v1/topics/soul/verses?version=kjv"` | `400 INVALID_VERSION` |
| M-T-6 | `curl -i localhost:8080/api/v1/topics/love/verses` | `404 TOPIC_NOT_FOUND` |
| M-T-7 | Proveedores reales. `docker compose --profile fake down`; en PowerShell, además, la línea `Remove-Item Env:…` de «Ejecutar con Docker» (si no, la API seguiría apuntando al proveedor falso). Luego `docker compose up --build` (sin perfil fake ni variables), `curl -s localhost:8080/api/v1/topics/soul/verses` y `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"`. Después, repetir `curl -s localhost:8080/api/v1/topics/soul/verses` y mirar `docker compose logs api` | Sin `version`: `200`, `"version":"rv1960"`, `"provider":"bolls.life"`, 5 versículos (Génesis 2:7 … Eclesiastés 12:7) con texto real limpio: sin `<`, `>`, entidades ni dobles espacios. Con `nvi`: `502 PROVIDER_ERROR`, `reason: "invalid_payload"` y `details.fallback.reason: "unsupported_version"`. En la repetición, la misma respuesta, y la línea `provider fallback used` lleva `cache=hit` (bolls.life no recibe otra petición). Si la respuesta es `502` con `details.fallback.upstreamStatus: 429`, bolls.life está limitando la tasa: espere unos 5 minutos y repita (no lance M-T-7 justo después de las pruebas en vivo). Si Bible API recupera sus datos: `"provider":"bible-api"` y `nvi` → `200` |
| M-T-8 | arrancar con `FAKE_PROVIDER_FAIL_STATUS=500 FALLBACK_ENABLED=false` + perfil fake (en PowerShell, quite después las variables) | `502`, `reason: "upstream_status"`, `upstreamStatus: 500`, sin `details.fallback` (con respaldo, ver M-T-15) |
| M-T-9 | arrancar con `FAKE_PROVIDER_DELAY=10s FALLBACK_ENABLED=false` + perfil fake (en PowerShell, quite después las variables) | `504 PROVIDER_TIMEOUT` tras ~5 s, sin `details.fallback` (con respaldo, ver M-T-16) |
| M-T-11 | `curl -si localhost:8080/api/v1/topics/` y `curl -si localhost:8080/api/v1/topics/soul/verses/` | `404 ROUTE_NOT_FOUND` en JSON, sin `Location` ni cuerpo HTML |
| M-T-12 | `docker build --target api -t rv-api .`, `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api`, esperar ~30 s, `docker inspect --format '{{.State.Health.Status}}' rv-port` y `curl -s localhost:9090/health`; limpiar con `docker rm -fv rv-port` y `docker rmi rv-api` (`-v` borra también el volumen anónimo que el `VOLUME /data` de la imagen crea para el contenedor) | `healthy` y `{"status":"ok"}`; tras la limpieza no queda ningún volumen nuevo |
| M-T-13 | Sin respaldo: `FALLBACK_ENABLED=false docker compose up --build` (sin perfil fake) y `curl -i localhost:8080/api/v1/topics/soul/verses` | `502 PROVIDER_ERROR`, `reason: "invalid_payload"`, sin `details.fallback` (comportamiento estricto del enunciado) |
| M-T-14 | Respaldo sin red: `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build` y `curl -s localhost:8080/api/v1/topics/holy-supper/verses` | `200`, `"provider":"bolls.life"`, 11 versículos `[RV1960] … — texto de prueba, respaldo bolls` (sin `<br>` ni dobles espacios) |
| M-T-15 | Como M-T-14, pero con `FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503` en lugar de `FAKE_PROVIDER_EMPTY` | `502`, `reason: "upstream_status"`, `upstreamStatus: 500` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":503}` |
| M-T-16 | Como M-T-14, pero con `FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s` en lugar de `FAKE_PROVIDER_EMPTY` | `504 PROVIDER_TIMEOUT` tras ≈ 10 s (5 s + 5 s), `details.timeout: "5s"` y `details.fallback.reason: "timeout"` |
| M-T-17 | Caché sin red: como M-T-14, `curl -s localhost:8080/api/v1/topics/soul/verses` dos veces y `docker compose logs api`. Después, lo mismo arrancando además con `FALLBACK_CACHE_TTL=0` | dos `200` iguales con `"provider":"bolls.life"`; la primera línea `provider fallback used` lleva `cache=miss` y la segunda, `cache=hit`. Con `FALLBACK_CACHE_TTL=0`, las dos llevan `cache=off` |
| M-T-18 | `429` sin red: como M-T-14, pero con `FAKE_BOLLS_FAIL_STATUS=429` además de `FAKE_PROVIDER_EMPTY=true` | `502`, `reason: "invalid_payload"` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}`; repetir la petición da lo mismo (el error no se guarda en la caché) |

### Favoritos

| # | Comando | Esperado |
|---|---|---|
| M-F-1 | `curl -s localhost:8080/api/v1/favorites` | `{"favorites":[]}` |
| M-F-2 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"topic","topicId":"baptism"}'` | `201` |
| M-F-3 | repetir M-F-2 | `200`, mismo `id` |
| M-F-4 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}'` y lo mismo con `"version":"nvi"` | `201` y `201` (dos favoritos) |
| M-F-5 | `docker compose restart api` y `curl -s localhost:8080/api/v1/favorites` | los 3 favoritos con los mismos `id` |
| M-F-6 | `curl -si -X DELETE localhost:8080/api/v1/favorites/<id>` dos veces | `204`, luego `404 FAVORITE_NOT_FOUND` |
| M-F-7 | `docker compose stop fakeprovider` y `curl -s localhost:8080/api/v1/favorites` | `200` con la lista |
| M-F-8 | `-d '{"type":"x"}'`, `-d '{'`, `-d '{"type":"topic","topicId":"love"}'`, versículo con `"version":"kjv"` | `400 UNKNOWN_FAVORITE_TYPE`, `400 INVALID_JSON`, `404 TOPIC_NOT_FOUND`, `400 VALIDATION_ERROR` |
| M-F-9 | `docker compose exec -u root api chmod 0555 /data`, `POST` de un favorito nuevo, `GET`, `docker compose exec -u root api chmod 0755 /data`, `POST` de nuevo | `500 STORAGE_WRITE_FAILED`; el `GET` muestra la lista previa intacta; tras restaurar, `201` |
| M-F-10 | `FAVORITES_FILE=./tmp/fav.json go run ./cmd/api`, crear favoritos, `Ctrl+C`, arrancar de nuevo y listar | persisten |
| M-F-11 | PowerShell 5.1: `'{"type":"topic","topicId":"election"}' \| Set-Content -Encoding utf8 body.json` y `curl.exe -si -X POST localhost:8080/api/v1/favorites --data "@body.json"`; repetir el `curl.exe` | `201` (el BOM se ignora); luego `200`, mismo `id` |
| M-F-12 | `curl -si -X POST localhost:8080/api/v1/favorites -d '{"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}'` | `400 VALIDATION_ERROR` con una sola entrada `field:"verse"`: `no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)` |
| M-F-13 | `curl -si -X POST localhost:8080/api/v1/favorites/ -d '{"type":"topic","topicId":"soul"}'` | `404 ROUTE_NOT_FOUND` en JSON, sin `307` ni `Location` |

En Git Bash para Windows, anteponga `MSYS_NO_PATHCONV=1` a los `docker compose exec … /data` para que la ruta no se traduzca.

## Estructura

```
cmd/api             binario de la API
cmd/fakeprovider    proveedor falso de Bible API y bolls.life (texto de marcador)
internal/app        router Gin, middlewares, cableado de proveedores y tests de integración
internal/apierr     sobre común de errores y códigos
internal/bible      versiones y registro de los 66 libros (con su número canónico)
internal/bibleapi   cliente HTTP de Bible API (proveedor principal)
internal/bolls      cliente HTTP de bolls.life (respaldo) y limpieza de su HTML
internal/config     configuración por variables de entorno
internal/fakeprovider handler del proveedor falso
internal/provider   tipos comunes de los proveedores (referencia, versículo, clases de error)
internal/topics     slice 1: catálogo embebido, servicio con respaldo, caché del respaldo y handler
internal/favorites  slice 2: validación, archivo JSON atómico, repositorio y handler
docs/               especificación, contrato, planes y revisiones
```
