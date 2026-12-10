# Innovasis Bible API

API REST en Go (Gin) que devuelve versículos en español por tema (Reina Valera 1960 o Nueva Versión Internacional) obtenidos de [Bible API](https://docs-bible-api.netlify.app/api/verses), y permite guardar temas y versículos favoritos en un archivo JSON local.

- Especificación: [`docs/challenge.md`](docs/challenge.md)
- **Contrato HTTP (fuente de verdad)**: [`docs/contract.md`](docs/contract.md)
- Planes por slice: [`docs/topics/plan.md`](docs/topics/plan.md), [`docs/favorites/plan.md`](docs/favorites/plan.md)
- Notas del Worker (desviaciones del plan): [`docs/favorites/worker-notes.md`](docs/favorites/worker-notes.md)
- Flujo de agentes: [`AGENTS.md`](AGENTS.md)

> **Aviso sobre el proveedor (2026-12-07).** El host documentado de Bible API, `https://bible-api.deno.dev`, **no resuelve en DNS**. Con la configuración por defecto, `GET /api/v1/topics/{id}/verses` responde `502 PROVIDER_ERROR` con `reason: "network"` (comportamiento documentado). Para una demo funcional use el **proveedor falso** incluido (`cmd/fakeprovider`), que imita la forma de las respuestas de Bible API pero devuelve **texto de marcador** (`[rv1960] Juan 15:16 — texto de prueba`), nunca texto bíblico real. Favoritos funciona siempre, con o sin proveedor.

## Requisitos

- **Docker** con Docker Compose v2 (`docker compose`), o
- **Go 1.27+** (para ejecutar sin Docker y correr los tests).

## Ejecutar con Docker

Desde un clon limpio:

```bash
git clone https://github.com/Basny10/innovasis-bible-api.git
cd innovasis-bible-api

# Demo funcional: API + proveedor falso (perfil "fake")
BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build
```

PowerShell:

```powershell
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"
docker compose --profile fake up --build
# Al terminar (Ctrl+C): en PowerShell la variable sigue definida en toda la sesión
# y la heredarían los siguientes "docker compose". Quítela:
Remove-Item Env:BIBLE_API_BASE_URL
```

La API queda en `http://localhost:8080` y el proveedor falso en `http://localhost:8081`.

Otras variantes:

```bash
# Proveedor real (hoy no resuelve en DNS → los versículos dan 502 "network"; favoritos funciona)
docker compose up --build

# Otro proveedor compatible con Bible API
BIBLE_API_BASE_URL=https://mi-espejo-de-bible-api.example docker compose up --build

# Demostrar 502 upstream_status y 504 timeout con el proveedor falso
BIBLE_API_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_FAIL_STATUS=500 docker compose --profile fake up --build
BIBLE_API_BASE_URL=http://fakeprovider:8081 FAKE_PROVIDER_DELAY=10s docker compose --profile fake up --build

# Detener (conserva los favoritos) / detener y borrar los favoritos
docker compose --profile fake down
docker compose --profile fake down -v
```

En bash, `VAR=valor docker compose …` sólo afecta a ese comando. En PowerShell, `$env:VAR` dura toda la sesión, así que antes de cambiar de variante (en especial antes de probar el proveedor real, M-T-7) detenga la demo y quite las variables:

```powershell
docker compose --profile fake down
Remove-Item Env:BIBLE_API_BASE_URL, Env:FAKE_PROVIDER_DELAY, Env:FAKE_PROVIDER_FAIL_STATUS -ErrorAction SilentlyContinue

# Proveedor real (502 "network"): sin variables
docker compose up --build

# 502 upstream_status con el proveedor falso (para el 504, use $env:FAKE_PROVIDER_DELAY = "10s")
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FAKE_PROVIDER_FAIL_STATUS = "500"
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FAKE_PROVIDER_FAIL_STATUS
```

Para comprobar qué URL usará la API: `docker compose config | Select-String BIBLE_API_BASE_URL` (PowerShell) o `docker compose config | grep BIBLE_API_BASE_URL` (bash).

La imagen se construye en varias etapas, corre como usuario no root (`uid 10001`) y guarda los favoritos en el volumen con nombre `favorites-data` montado en `/data` (`FAVORITES_FILE=/data/favorites.json`). Su `HEALTHCHECK` consulta `/health` en el `PORT` configurado (por defecto `8080`), así que con `docker run -e PORT=9090 -p 9090:9090 …` el contenedor también queda `healthy` (M-T-12).

## Ejecutar con Go

Dos terminales desde la raíz del repo:

```bash
# Terminal 1: proveedor falso en :8081
go run ./cmd/fakeprovider

# Terminal 2: API en :8080 apuntando al proveedor falso
BIBLE_API_BASE_URL=http://localhost:8081 go run ./cmd/api
```

PowerShell (terminal 2):

```powershell
$env:BIBLE_API_BASE_URL = "http://localhost:8081"
go run ./cmd/api
# Al terminar (Ctrl+C), quite la variable de la sesión:
Remove-Item Env:BIBLE_API_BASE_URL
```

Los favoritos se guardan por defecto en `data/favorites.json` (relativo al directorio de trabajo; ignorado por Git).

## Variables de entorno

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. |
| `BIBLE_API_BASE_URL` | `https://bible-api.deno.dev` | URL base del proveedor (la `/` final se recorta). Hoy ese host no resuelve: use `http://localhost:8081` (Go) o `http://fakeprovider:8081` (compose) para el proveedor falso. |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo **total** (formato `time.ParseDuration`, > 0) para obtener todas las referencias de un tema. Vencido → `504`. |
| `FAVORITES_FILE` | `data/favorites.json`; en Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin. |

Valores inválidos (`PORT` no numérico, `BIBLE_API_TIMEOUT` no parseable o ≤ 0, URL sin esquema `http`/`https`) hacen que el proceso termine al arrancar con un mensaje claro y código de salida ≠ 0.

Proveedor falso (`cmd/fakeprovider`): `FAKE_PROVIDER_ADDR` (defecto `:8081`), `FAKE_PROVIDER_DELAY` (defecto `0s`), `FAKE_PROVIDER_FAIL_STATUS` (defecto vacío; p. ej. `500`).

## Endpoints

Resumen; el detalle (cuerpos, esquemas JSON, tabla de errores y precedencias) está en [`docs/contract.md`](docs/contract.md).

| Método | Ruta | Éxito | Errores principales |
|---|---|---|---|
| `GET` | `/health` | `200 {"status":"ok"}` | — |
| `GET` | `/api/v1/topics` | `200` catálogo de 5 temas | — |
| `GET` | `/api/v1/topics/{topicId}/verses?version=rv1960\|nvi` | `200` versículos del tema | `404 TOPIC_NOT_FOUND`, `400 INVALID_VERSION`, `502 PROVIDER_ERROR`, `504 PROVIDER_TIMEOUT` |
| `GET` | `/api/v1/favorites` | `200 {"favorites":[…]}` | — |
| `POST` | `/api/v1/favorites` | `201` nuevo / `200` duplicado (devuelve el existente) | `400 INVALID_JSON`, `400 UNKNOWN_FAVORITE_TYPE`, `400 VALIDATION_ERROR`, `404 TOPIC_NOT_FOUND`, `413 PAYLOAD_TOO_LARGE`, `500 STORAGE_WRITE_FAILED` |
| `DELETE` | `/api/v1/favorites/{id}` | `204` | `404 FAVORITE_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |

Temas: `soul` (Alma), `election` (Elección), `baptism` (Bautismo), `holy-supper` (Santa Cena), `clothing` (Vestimenta). Sin `version` se usa `rv1960`; `nvi` devuelve exactamente las mismas referencias. Si cualquier referencia falla, la petición completa falla (todo o nada). Para cada referencia `desde-hasta` del catálogo, el proveedor debe devolver exactamente esos versículos, sin huecos, extras ni repetidos; si no, la respuesta es `502 PROVIDER_ERROR` con `reason: "invalid_payload"`, nunca una lista incompleta. Así `rv1960` y `nvi` no pueden devolver referencias distintas.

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
- Favoritos **nunca** llama a Bible API: el texto enviado por el cliente se guarda tal cual (validado y recortado).
- Un favorito de versículo sólo se acepta si (libro, capítulo, versículo) está dentro de una referencia de algún tema del catálogo, en cualquiera de las dos versiones. Si no, la respuesta es `400 VALIDATION_ERROR` con la entrada `{"field":"verse","issue":"no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, que se acumula con las demás incidencias (sólo aparece si `book`, `chapter` y `verse` son válidos por sí mismos). La comprobación usa el catálogo embebido, sin red. Los favoritos guardados antes de esta regla se siguen cargando, listando y borrando; volver a enviarlos da `400`.
- El cuerpo de `POST` debe ser JSON en UTF-8. Se ignora **un** BOM UTF-8 inicial (el que escribe, p. ej., `Set-Content -Encoding utf8`); dos BOM, un BOM tras espacios o un cuerpo en UTF-16 → `400 INVALID_JSON`. El BOM cuenta para el límite de 64 KiB.

Reiniciar sólo la API (los favoritos se conservan): `docker compose restart api`. Borrar los datos: `docker compose down -v`.

## Pruebas automáticas

Los tests no usan la red: el proveedor se simula con `httptest` y los archivos con `t.TempDir()`.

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

- Unitarios por paquete: `internal/config`, `internal/apierr`, `internal/bible`, `internal/bibleapi` (formas objeto/array, cuerpo vacío, espacios, 502/504), `internal/fakeprovider`, `internal/topics` (catálogo, servicio concurrente todo-o-nada, handler), `internal/favorites` (validación, almacén atómico con fallos inyectados, repositorio con rollback, handler).
- Integración: `internal/app/*_integration_test.go` (router completo + proveedor falso + archivo real: reinicio, duplicados, fallo de escritura que conserva favoritos, listado con el proveedor caído). Los IDs de prueba del plan (`U-*`, `I-*`) aparecen como comentarios sobre cada test.

## Guía de pruebas manuales (curl)

Arranque la demo: `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build`.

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
| M-T-3 | `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; done` | cada uno `200`, `"version":"rv1960"`, ≥ 1 versículo |
| M-T-4 | `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | mismas referencias, textos `[nvi] …` |
| M-T-5 | `curl -i "localhost:8080/api/v1/topics/soul/verses?version=kjv"` | `400 INVALID_VERSION` |
| M-T-6 | `curl -i localhost:8080/api/v1/topics/love/verses` | `404 TOPIC_NOT_FOUND` |
| M-T-7 | `docker compose --profile fake down`; en PowerShell, además `Remove-Item Env:BIBLE_API_BASE_URL` (si no, la API seguiría apuntando al proveedor falso y no probaría el real); luego `docker compose up --build` (sin perfil fake) y `curl -i localhost:8080/api/v1/topics/soul/verses` | `502 PROVIDER_ERROR`, `reason: "network"` |
| M-T-8 | arrancar con `FAKE_PROVIDER_FAIL_STATUS=500` + perfil fake (en PowerShell, quite después la variable) | `502`, `reason: "upstream_status"`, `upstreamStatus: 500` |
| M-T-9 | arrancar con `FAKE_PROVIDER_DELAY=10s` + perfil fake (en PowerShell, quite después la variable) | `504 PROVIDER_TIMEOUT` tras ~5 s |
| M-T-11 | `curl -si localhost:8080/api/v1/topics/` y `curl -si localhost:8080/api/v1/topics/soul/verses/` | `404 ROUTE_NOT_FOUND` en JSON, sin `Location` ni cuerpo HTML |
| M-T-12 | `docker build --target api -t rv-api .`, `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api`, esperar ~30 s, `docker inspect --format '{{.State.Health.Status}}' rv-port` y `curl -s localhost:9090/health`; limpiar con `docker rm -fv rv-port` y `docker rmi rv-api` (`-v` borra también el volumen anónimo que el `VOLUME /data` de la imagen crea para el contenedor) | `healthy` y `{"status":"ok"}`; tras la limpieza no queda ningún volumen nuevo |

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
cmd/fakeprovider    proveedor falso (texto de marcador)
internal/app        router Gin, middlewares y tests de integración
internal/apierr     sobre común de errores y códigos
internal/bible      versiones y registro de los 66 libros
internal/bibleapi   cliente HTTP de Bible API
internal/config     configuración por variables de entorno
internal/fakeprovider handler del proveedor falso
internal/topics     slice 1: catálogo embebido, servicio y handler
internal/favorites  slice 2: validación, archivo JSON atómico, repositorio y handler
docs/               especificación, contrato, planes y revisiones
```
