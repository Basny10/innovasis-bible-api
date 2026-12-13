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
| T-06 | `fix(readme): remove the anonymous data volume in M-T-12 cleanup (T-06)` (hallazgo de la re-verificación `18fa08b`) | README M-T-12: limpieza con `docker rm -fv rv-port` y después `docker rmi rv-api`. `-v` borra también el volumen anónimo que el `VOLUME ["/data"]` de la imagen crea para el contenedor. Es el único comando del README que ejecuta la imagen de la API sin `--rm` ni volumen con nombre: los `docker run` de los tests usan `golang:1.27` con `--rm`, y compose monta el volumen con nombre `favorites-data`. | M-T-12 ejecutado tal cual dice el README: `healthy` a los 5 s y `{"status":"ok"}`; durante la prueba, `/data` era el volumen anónimo `d84b23f9ab5e…`. Tras la limpieza ese volumen ya no existe. Los volúmenes huérfanos (`docker volume ls -q -f dangling=true`) eran 301 antes y 301 después, y el total 322 antes y después, con listas idénticas. Tampoco quedaron imágenes ni contenedores nuevos. |

### Desviaciones de esta ronda

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| T-C1 | §6.1, tarea 12: asunto `fix(bibleapi): reject incomplete or inexact ranges (T-01)`. | Asunto `fix(topics): require exact verse range from provider (T-01)`. | Es el ejemplo literal del coordinador para esta ronda. El cambio es el mismo. |
| T-C2 | §6.1, tarea 15: commit propio `feat(topics): Catalog.HasVerse for favorites (F-02)`. | `HasVerse` y U-CAT-4 van en el commit `fix:` de F-02. | El coordinador pidió un único commit `fix:` por hallazgo. El orden se respeta: `HasVerse` llega junto con su único consumidor. |
| T-C3 | I-T-18: proveedor que en `nvi` omite el último versículo de cada rango. | Tabla de 6 mutaciones en `nvi` (omite el último, el primero, hueco, sobra uno, repetido, objeto para un rango) × 5 temas. En cada caso: `nvi` → `502 invalid_payload` sin `verses`, `rv1960` → `200` con el total de §4.2, y nunca dos `200` con tuplas distintas. | Cubre la propiedad pedida ("rv1960 y nvi nunca devuelven referencias distintas") con todas las formas de rango inexacto, no sólo una. |
| T-C4 | — | Pruebas extra: `TestRewritingProviderIdentity` comprueba que el proveedor que reescribe respuestas (usado por I-T-18/I-T-19) es fiel cuando no cambia nada, para que esas pruebas no pasen por un defecto del propio proveedor de prueba. | Validez de las pruebas. |
| T-06 | M-T-12 (§7.3): limpiar con `docker rm -f rv-port`. | El README limpia con `docker rm -fv rv-port` y luego `docker rmi rv-api`. El plan no se ha editado: su M-T-12 sigue diciendo `docker rm -f rv-port`. | Sin `-v`, cada ejecución deja un volumen anónimo huérfano para `/data` (hallazgo T-06 de `18fa08b`). Mis comprobaciones de T-03 (`rv-port`, `rv-default` y `rv-oldcheck`, hacia las 05:03Z) dejaron tres de esos volúmenes; el coordinador ya los ha borrado. |

Contrapruebas de mutación (cambio revertido después de cada una): sin la comprobación de cantidad de T-01 fallan U-API-3, U-API-9, `TestT01PartialRange`, I-T-18 e I-T-19; con `RedirectTrailingSlash = true` fallan I-T-20 e I-F-19 (301); con `HasVerse` usando `verse < r.To` fallan U-CAT-4, I-F-22 y las pruebas de integración que guardan `Juan 15:16`.

Verificación final con Docker Compose (perfil `fake`, imágenes construidas desde `199f8e2`): `api` pasó a `healthy` a los 4 s con el healthcheck nuevo. T-02: `GET /api/v1/topics/`, `/api/v1/topics/soul/verses/`, `/health/` y `/API/v1/topics`, y `POST /api/v1/favorites/` → `404 ROUTE_NOT_FOUND` con `Content-Type: application/json; charset=utf-8` y sin `Location`. T-01 con el proveedor falso, que devuelve rangos exactos: `soul` 5, `election` 6, `baptism` 5, `holy-supper` 11 y `clothing` 6 versículos, iguales en `rv1960` y `nvi`. Al terminar se eliminaron los contenedores, la red, el volumen y las imágenes del proyecto (`docker compose --profile fake down -v --rmi local`), además de las dos imágenes de la primera ronda que llevaban el nombre del directorio (`scratch-2026-12-07-5cfc3b-*`, anteriores a `name:` en compose).

## Proveedor de respaldo (2026-12-09)

Implementación de [`plan.md`](plan.md) §10 y del contrato actualizado en `8113b54` (tareas 16–23). Bible API sigue siendo el proveedor principal, ahora en `https://bibleapi.atticus64.deno.net`. bolls.life es el respaldo y **sólo sirve `rv1960`**: `version=nvi` devuelve el error documentado mientras Bible API no tenga datos, y nunca se sirve otra traducción con la etiqueta `nvi`.

| Tarea | Commit |
|---|---|
| 16 | `6191635` feat(bible): canonical book numbers |
| 17 | `2ae1b15` chore(provider): shared provider types and Book-based Passage |
| 18 | `c16c415` feat(config): new Bible API host and fallback settings |
| 19 | `c1b99b9` feat(bolls): bolls.life client with HTML cleaning |
| 20 | `5451a05` feat(fakeprovider): emulate bolls.life and an empty Bible API |
| 21 | `902cbf8` feat(topics): fall back to bolls.life and expose provider |
| 22 | `3eee861` test(live): opt-in checks against the real providers |
| 23 | `6d7f760` docs(readme): provider move, bolls.life fallback and live tests |

Antes de cada commit: `gofmt -l .` vacío, `go vet ./...` (también con `-tags live`) y `go test -race -count=1 ./...` dentro de `golang:1.27`, más una comprobación de que ningún archivo del repositorio contiene texto bíblico real. Esa comprobación compara secuencias de cuatro palabras con 66 textos reales de bolls.life capturados durante la planificación y guardados fuera del repositorio. Dio 0 coincidencias en todos los commits.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| R-D1 | §10.4.6: `cmd/api/main.go` crea las dos `topics.Source` y el cliente bolls. | El cableado vive en `app.NewTopicsService(catalog, cfg)` (`internal/app/providers.go`), con el mismo contenido que §10.4.6; `main` sólo la llama y registra `fallbackEnabled`, `fallbackBaseUrl` y `fallbackTimeout`. | Los tests de integración (I-T-*, I-F-*) y LT-4 usan exactamente el cableado de producción, sin copiarlo. Ningún test automático usa `config.Load()` ni las URLs reales: construyen un `config.Config` que apunta a servidores `httptest`. |
| R-D2 | Contrato §2.3/§5: los ejemplos muestran `details` con `reason` antes de `fallback`. | `details` es un mapa, así que `encoding/json` ordena sus claves: `fallback` sale antes que `reason`, `timeout` y `upstreamStatus`. Dentro de `fallback` el orden coincide con el contrato. | Sin diferencia semántica: un objeto JSON no tiene orden y el esquema del sobre (§4) no lo fija. |
| R-D3 | I-T-21: «por tema, tantas peticiones a cada ruta como referencias». | Se exige exactamente eso para `/get-paralel-verses/`; para `/api/read/`, entre 1 y el número de referencias. | El primer fallo de Bible API cancela las llamadas que aún no han salido (§5.4, U-SVC-4), así que no todas llegan siempre al servidor. La primera versión estricta falló así en `-race` (3 de 4 en dos temas). |
| R-D4 | §10.4.2: `bolls.NewClient(baseURL, nil)` crea un cliente que no sigue redirecciones. | Con un `*http.Client` propio también: se copia y se fuerza `CheckRedirect = http.ErrUseLastResponse`. | D11 se cumple con cualquier cliente (U-BOL-8 lo comprueba con un cliente personalizado). |
| R-D5 | D7: logs `provider fallback used` y `provider fallback failed`. | Además, sin respaldo se mantiene `provider error`, con un sufijo cuando el cliente se fue o la versión no la sirve el respaldo. Ningún log lleva texto bíblico: sólo tema, versión, proveedor, clase, referencia y el error del cliente (que tampoco lo incluye). | Diagnóstico de los casos en que no se intenta el respaldo. |
| R-D6 | LT-3: «si todas fallan con `invalid_payload` por datos vacíos». | «Datos vacíos» = causa `no verses` (array vacío) o `empty body` del cliente `bibleapi`. | Es lo que responde hoy el host nuevo a toda lectura (`[]`), según el contrato E9. |

Pruebas extra, no pedidas por el plan: `TestWithFallback` (`apierr`: `WithFallback` copia y no modifica el error original), `TestHandlerProviderField` (`provider` en el nivel superior, justo después de `version`, una sola vez), `TestVersesUnknownTopic` (con respaldo, 404 sin llamar a ningún proveedor), `TestBollsRewriterIdentity` (el respaldo que reescribe respuestas en I-T-27/I-T-28 es fiel cuando no cambia nada) y `TestNewTopicsServiceWiring` (`FALLBACK_BASE_URL` se respeta: el respaldo puede estar en otro servidor). I-T-6 comprueba ahora también los cuatro campos del nivel superior.

### Pruebas en vivo (una ejecución, 2026-12-10)

`go test -tags live -run Live -count=1 -v ./...` dentro de `golang:1.27`, con los valores por defecto. Sin la etiqueta, `go test -list Live ./...` no encuentra ninguna prueba.

| ID | Resultado | Detalle |
|---|---|---|
| LT-1 | PASS | 20/20 referencias en `rv1960` con rango exacto y texto limpio: 33 versículos. |
| LT-2 | PASS | 20/20 referencias pedidas como `NVI` → `invalid_payload` por la etiqueta `<a>` del aviso de traducción retirada. |
| LT-3 | SKIP | 40/40 llamadas (20 en `rv1960` y 20 en `nvi`) sin datos: `invalid_payload`, array vacío. |
| LT-4 | PASS | Los 5 temas sin `version` → `200`, `provider: bolls.life`, con 5, 6, 5, 11 y 6 versículos (el primero en ≈ 1,8 s y el resto en ≈ 0,25 s). Con `nvi` → 5 × `502` `invalid_payload` con `fallback.reason: unsupported_version`, en ≈ 70 ms. |

### Verificación con Docker Compose (2026-12-10)

Imágenes construidas desde `3eee861` (el commit del README no cambia la imagen). Las respuestas se resumieron con un script que sólo muestra estado, tiempo, `provider`, cantidad de versículos, si las tuplas coinciden con el catálogo y si el texto está limpio, sin imprimir ningún texto real.

- **Proveedores reales, sin variables (M-T-7).** `api` quedó `healthy` a los 3 s y el log de arranque muestra los valores por defecto. TLS a los dos hosts funciona con la imagen `alpine:3` sin añadir paquetes.
  - Los 5 temas sin `version` → `200`, `provider: bolls.life`, con 5, 6, 5, 11 y 6 versículos. Las tuplas `(book, chapter, verse)` son las del catálogo y el texto está limpio: sin `<`, `>`, entidades, dobles espacios ni espacios en los extremos. El primero tardó ≈ 1,6 s y los demás ≈ 0,25 s. `?version=rv1960` da lo mismo.
  - `?version=nvi` → 5 × `502` `invalid_payload` con `fallback: {provider: bolls.life, reason: unsupported_version}`, en ≈ 70 ms.
  - `kjv` → `400 INVALID_VERSION` y `love` → `404 TOPIC_NOT_FOUND`.
  - Logs: 6 × `provider fallback used` y 5 × `provider error, fallback does not serve this version`, sin texto bíblico.
  - Favoritos: lista vacía `200`, tema `201`, duplicado `200`, versículo en `rv1960` y en `nvi` `201`, lista con 3, `DELETE` `204` y después `404`.
- **M-T-13 (`FALLBACK_ENABLED=false`).** `soul` → `502` con `details` = `{"reason":"invalid_payload"}`, sin `fallback`; con `nvi`, igual. Los favoritos siguen ahí tras recrear el contenedor.
- **Perfil `fake`.**
  - **Demo sana** (las dos URLs al falso): los 5 temas → `200` `provider: bible-api` con texto de marcador, y `nvi` → `200` `bible-api` (M-T-3, M-T-4). M-T-11 → `404 ROUTE_NOT_FOUND`.
  - **M-T-14** (`FAKE_PROVIDER_EMPTY=true`): los 5 temas → `200` `provider: bolls.life`, con el marcador limpio `[RV1960] … — texto de prueba, respaldo bolls` (`holy-supper`, 11 versículos). `nvi` → `502` con `unsupported_version`.
  - **M-T-15:** `502` `upstream_status` 500 con `fallback` `upstream_status` 503; con `nvi`, `fallback` `unsupported_version`.
  - **M-T-16:** `504` `timeout: 5s` con `fallback: {reason: timeout, timeout: 5s}`. El log de Gin de la API registra 10 s; `curl` en Windows midió 9,7 s porque el reloj de la VM de Docker adelantaba respecto del host tras una suspensión del equipo. Con `nvi`: `504` a los 5 s con `unsupported_version`.
  - **M-T-8 y M-T-9** (`FALLBACK_ENABLED=false`): `502` `upstream_status` 500 y `504` `timeout: 5s` (5 s en el log), los dos sin `fallback`.
  - **M-F-7:** con `fakeprovider` detenido, la lista de favoritos responde `200` y crear uno responde `201`.
- **Limpieza.** `docker compose --profile fake down -v --rmi local`. Las listas de contenedores, imágenes, redes y volúmenes son idénticas a las de antes de empezar (24, 103, 10 y 322; 301 volúmenes huérfanos antes y después). Se conservan los volúmenes `gomodcache` y `gobuildcache` de los tests, como pidió el coordinador.

## Correcciones tras la revisión `c14d91f` (T-08, T-09, T-10)

Implementación de [`plan.md`](plan.md) §11 y del contrato actualizado en `20f0fc9` (tareas 24–31). Cada commit cita su hallazgo.

| Tarea | Commit | Hallazgo |
|---|---|---|
| 24 | `116e1dd` fix(bolls): reject markup left after cleaning (T-08) | T-08 |
| 25 | `25120c3` fix(test): deterministic timing assertions (T-09) | T-09 |
| 26 | `39cd068` fix(fakeprovider): emulate POST /get-verses/ (T-10) | T-10 |
| 27 | `b869217` fix(bolls): one POST /get-verses/ per topic (T-10) | T-10 |
| 28 | `eebc509` fix(config): FALLBACK_CACHE_TTL (T-10) | T-10 |
| 29 | `ab8120e` fix(topics): cache fallback results in memory (T-10) | T-10 |
| 30 | `3703a0a` fix(test): fewer, paced live requests to bolls.life (T-10) | T-10 |
| 31 | `86d8af3` docs(readme): bolls.life rate limit, cache and live tests (T-10) | T-10 |

Antes de cada commit, lo mismo que en la ronda anterior: `gofmt -l .` vacío, `go vet ./...` (también con `-tags live`), `go test -race -count=1 ./...` en `golang:1.27` y la comprobación de texto bíblico real en el repositorio (0 coincidencias en 65 archivos). `get-paralel-verses` ya no aparece en el código, en el proveedor falso ni en el README.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| C-D1 | R3: vigilante con `time.After(5 * time.Second)`. | `watchVerses` (`internal/topics/service_test.go`) usa 10 s (`watchdogLimit`). | U-SVC-3, U-SVC-4 y U-SVC-12 dan al intento el plazo de 5 s que fija §11.2. Con un vigilante también de 5 s, los dos competirían y un fallo podría salir como «colgado» en lugar de con su error real (`504` o `DeadlineExceeded`). 10 s sigue muy lejos de los 10 min de `go test`. |
| C-D2 | §11.2 rehace nueve tests. | También U-SVC-1 (orden de la salida): cada stub espera, por un canal, a que termine el siguiente, así que acaban en orden inverso al del catálogo. | R1: el orden se comprueba con sincronización. Antes dependía de retardos distintos por llamada. |
| C-D3 | I-T-24: respaldo sano → `200` en < 2 s. | Los 5 temas, cada uno en < 2 s. | Cubre el lote de cada tema. |
| C-D4 | R2 (a): el lado lento bloquea hasta que lo cancelan. | El proveedor falso (`/get-verses/`) y el servidor de U-BOL-9 leen el cuerpo de la petición antes de esperar. | El servidor HTTP de Go sólo detecta que el cliente se fue (y cancela `r.Context()`) después de leer el cuerpo hasta el final. Sin eso, el handler esperaba los 10 s enteros y el cierre de `httptest.Server` también. |
| C-D5 | U-SVC-14: un resultado con otra longitud → `invalid_payload`. | `provider.Error` con `Kind: invalid_payload` y `Ref` = id del tema. | No hay una referencia concreta que señalar. El cliente bolls nunca lo produce (ya comprueba la longitud); sólo un `BatchProvider` defectuoso. |
| C-D6 | U-BOL-10: `Passages` con `nvi` → 0 peticiones. | Además, un lote vacío devuelve un error (`errNoRefs`) sin hacer ninguna petición (también en U-BOL-10). | Un tema del catálogo nunca está vacío: un lote vacío sería un error de programación, y así no sale una petición inútil a bolls.life. |
| C-D7 | U-SVC-15…U-SVC-18. | En `internal/topics/cache_test.go`, con un principal que implementa `BatchProvider`: los «intentos del principal» se cuentan como lotes. | Separa la caché del resto del servicio. |
| C-D8 | El `Hook` distingue `/api/read/` de `/get-verses/` (§11.5.2). | Además, el espía lee (y repone) el cuerpo de cada `POST /get-verses/` y guarda su número de elementos. | I-T-21 exige un elemento por referencia. |
| C-D9 | Tarea 31: README según D17. | La frase de L7 en «Texto» del README entró con la tarea 24. | La regla y su documentación en el mismo commit. |

Revisión de R1–R3 en todos los `_test.go` (sin contar las pruebas en vivo): cada `time.Since` restante tiene un límite superior ≥ 1 s frente a un lado lento de 5 o 10 s que respeta la cancelación, y los inferiores (50 o 100 ms) salen de los plazos. U-FAKE-3 y U-FAKE-5 ya cumplían R2. El único `time.Sleep` (20 ms en I-F-4) no mide nada: separa la marca `ModTime` del archivo para que una reescritura se notara.

Los ejemplos de §10.5 coinciden con los tests: los cinco válidos están literalmente en U-BOL-3 (sin el caso `&lt;i&gt;`, que pasó a inválido); los cuatro textos de L7 (`Texto A<br`, `Texto A < B`, `Texto &lt;i&gt;A&lt;/i&gt;` y `Texto A &amp;lt;br&amp;gt; B`), en U-BOL-11; `sup` y el vacío, en U-BOL-4. El aviso con `<a>` está en U-BOL-4 como `syntheticNotice`: la misma forma con otro texto de marcador.

Contrapruebas de mutación (en una copia, sin tocar el árbol): con el intento en serie (`SetLimit(1)`) fallan U-SVC-1, U-SVC-3 y U-SVC-4; sin cancelar a las demás llamadas, U-SVC-4 (3 × `DeadlineExceeded`); con el vencimiento inclusivo (una entrada todavía válida justo al cumplirse el TTL), U-SVC-16; si `get` devuelve el slice guardado, U-SVC-18.

### R4: ejecuciones repetidas con `-race` (2026-12-13)

En `golang:1.27`, sobre una copia del árbol en `3703a0a` (el commit del README no cambia ningún test). Ningún fallo.

| Ejecución | Resultado |
|---|---|
| 5 × `go test -race -count=1 ./...`, solas | 10/10 paquetes `ok` en cada una |
| 5 × `go test -race -count=1 ./...`, cada una con otra suite completa `-race` a la vez en el mismo contenedor | 10/10 `ok` en cada una, y también en las 5 suites de carga |
| `go test -race -count=20 ./internal/topics ./internal/app ./internal/bolls ./internal/bibleapi` | `ok` los 4 (5,6 s, 27,3 s, 2,6 s y 2,2 s) |
| `go test -race -count=1 -v ./...` | 165 tests (290 con subtests): 290 PASS, 0 FAIL, 0 SKIP |

Antes, tras la tarea 25 (`25120c3`), otras 5 ejecuciones completas en segundo plano: 50/50 paquetes `ok`.

### Pruebas en vivo (una ejecución, 2026-12-13)

`go test -tags live -run Live -count=1 -p 1 -v ./...` en `golang:1.27`, con los valores por defecto (≈ 1 min en total).

| ID | Resultado | Detalle |
|---|---|---|
| LT-1 | PASS | 1 petición a bolls.life: 20/20 referencias en `rv1960` con rango exacto y texto limpio, 33 versículos. |
| LT-2 | PASS | 1 petición: el lote de 20 referencias como `NVI` → `invalid_payload` por la etiqueta `<a>` del aviso. |
| LT-3 | SKIP | 40/40 llamadas a Bible API sin datos. |
| LT-4 | PASS | 5 peticiones a bolls.life, cada una tras 5 s: los 5 temas → `200`, `provider: bolls.life`, con 5, 6, 5, 11 y 6 versículos (el primero en 1,8 s, el resto en ≈ 0,25 s). `nvi` → 5 × `502` `invalid_payload` con `fallback.reason: unsupported_version`, sin llamar a bolls.life, con 250 ms entre peticiones. |

En total, 7 peticiones a bolls.life y ningún `429`.

### Verificación con Docker Compose (2026-12-13)

Las respuestas se resumieron con un script que sólo muestra estado, tiempo, `provider`, cantidad de versículos, si las tuplas coinciden con el catálogo, si el texto está limpio y un hash SHA-256 del cuerpo, nunca el texto. Los logs se resumieron con sus campos `topic`, `version` y `cache`.

- **Proveedores reales, sin variables** (11 min después de las pruebas en vivo). El log de arranque muestra los valores por defecto, `fallbackCacheTtl=24h0m0s` incluido.
  - Los 5 temas, con 5 s entre peticiones → `200`, `provider: bolls.life`, con 5, 6, 5, 11 y 6 versículos, tuplas del catálogo y texto limpio. El primero tardó 1,5 s y los demás ≈ 0,25 s. Log: 5 × `cache=miss`, es decir, 5 peticiones a bolls.life.
  - `nvi` (`soul` y `holy-supper`) → `502` `invalid_payload` con `fallback.reason: unsupported_version`, en ≈ 80 ms.
  - **30 peticiones más** (los 5 temas, 6 veces, sin pausas) en 8 s → 30 × `200` `bolls.life`, cada cuerpo idéntico byte a byte al de la primera respuesta de su tema, en 74–112 ms (mediana 81 ms: sólo el intento con Bible API, que se sigue consultando primero). Log: 30 × `cache=hit` y los `cache=miss` siguen en 5: **ninguna petición nueva a bolls.life**.
  - **`FALLBACK_CACHE_TTL=0`** (contenedor recreado; arranque con `fallbackCacheTtl=0s`): `soul` 3 veces, con 5 s entre peticiones → 3 × `200`, el mismo cuerpo, en 1,4 s, 0,25 s y 0,26 s. Log: 3 × `cache=off`, 3 peticiones a bolls.life.
  - En total, 8 peticiones a bolls.life y ningún `429`.
- **Perfil `fake`.**
  - **Demo sana:** los 5 temas → `200` `provider: bible-api` con texto de marcador, y `nvi` → `200` `bible-api`; ninguna línea de respaldo en el log. El `POST /get-verses/` del falso responde a un lote de 2 referencias con 2 arrays interiores (4 y 1 versículos), a un objeto con `400 text/html`, y la ruta antigua `/get-paralel-verses/` da `404`.
  - **M-T-14:** los 5 temas → `200` `bolls.life` con el marcador limpio (`holy-supper`, 11 versículos); `nvi` → `502` con `unsupported_version`.
  - **M-T-17:** `soul` dos veces → los dos `200` con el mismo cuerpo; log `cache=miss` y después `cache=hit`. Los otros 4 temas, `miss`, y en la segunda pasada los 5 dan `hit`. Con `FAKE_BOLLS_DELAY=1s`, para que la petición a bolls.life se vea en el tiempo: el `miss` tarda 1,02 s y los dos `hit`, 8 y 7 ms. Con `FALLBACK_CACHE_TTL=0` (y el mismo retardo): las dos peticiones tardan 1,01 s cada una y el log muestra 2 × `cache=off`.
  - **M-T-18** (`FAKE_BOLLS_FAIL_STATUS=429`): `soul` dos veces y `holy-supper` → `502` con `details` = `{"fallback":{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429},"reason":"invalid_payload"}`; 3 × `provider fallback failed`, así que el error no se guarda.
  - **M-T-15:** `502` `upstream_status` 500 con `fallback` `upstream_status` 503; con `nvi`, `fallback` `unsupported_version`.
  - **M-T-16:** `504` en 10,03 s, con `timeout: 5s` y `fallback: {reason: timeout, timeout: 5s}`.
- **Limpieza.** `docker compose --profile fake down -v --rmi local`. Las listas de contenedores, imágenes, redes y volúmenes son idénticas a las de antes de empezar (24, 103, 10 y 322; 301 volúmenes huérfanos antes y después). Se conservan `gomodcache` y `gobuildcache`.
