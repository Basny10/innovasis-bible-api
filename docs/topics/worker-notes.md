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

## NVI con YouVersion (2026-12-15)

Implementación de [`plan.md`](plan.md) §12 (decisiones D18–D31, tareas 33–43) y del contrato actualizado en `2ff62e4`. La decisión del usuario está en [`../challenge.md`](../challenge.md), «Actualización del entorno (2026-12-15)».

| Tarea | Commit |
|---|---|
| 37 | `bb8ca40` chore(docker): keep .env out of the build context |
| 33 | `8dd29e3` feat(bible): USFM book codes |
| 34 | `8292ee9` refactor(provider): shared plain-text rules L5–L7 |
| 35 | `705f22a` feat(secret): redacted secret type |
| 36 | `d676594` feat(config): YouVersion settings |
| 38 | `ce5c958` feat(fakeprovider): emulate YouVersion Platform |
| 39 | `7d375ac` feat(youversion): YouVersion Platform client |
| 40 | `0901dc6` feat(youversion): response cache that follows Cache-Control |
| 41 | `19eb12f` feat(topics): per-version fallbacks, attribution and retryAfter |
| 42 | `61f66e2` test(live): opt-in YouVersion checks |
| 43 | `d3a1d99` docs(readme): NVI through YouVersion |
| — | `49b4bd1` test: network errors from a server that hangs up (Y-D19) |

Antes de cada commit: `gofmt -l .` vacío, `go vet ./...` (también con `-tags live`) y `go test -race -count=1 ./...` en `golang:1.27`. El `.env` de la copia de trabajo queda tapado por un archivo vacío, así que el contenedor nunca lo ve. En este equipo, Smart App Control bloquea los binarios de test que `go test` compila en Windows, así que todas las pruebas corren en Docker.

**La clave.** Ningún paso leyó, imprimió ni copió el `.env` de la copia de trabajo. Ninguna prueba usó la clave real ni hizo peticiones a `api.youversion.com`, y nunca se ejecutó `docker compose config` ni `docker inspect`. Los tests usan el canario `canario-clave-0123456789`. Las demos con Compose usan la clave de marcador `clave-de-prueba`, con `YOUVERSION_BASE_URL` apuntando al falso.

**Texto bíblico.** La comprobación automática de las rondas anteriores no se pudo repetir: sus capturas de referencia ya no existen, y no se volvieron a descargar para no traer texto real al equipo. En su lugar:
- Todos los textos nuevos del proveedor falso y de los fixtures son marcadores: `[NVI] {Libro} {c}:{v} — texto de prueba, YouVersion`, `[NVI] Atribución de marcador del proveedor falso`, `Texto …`.
- Ninguna línea añadida desde `2ff62e4` en el código, el README, `.env.example` o `docker-compose.yml` contiene vocabulario típico de un versículo (`Dios`, `Señor`, `Jesús`, `Cristo`, `Espíritu`, `pecado`, `salvación`, `sangre`, `gracia`…): 0 coincidencias.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| Y-D1 | Tarea 37 (`.dockerignore`) después de las tareas 33–36. | Fue el primer commit de la ronda. | Orden del orquestador: la copia de trabajo tiene un `.env` con la clave del usuario. Antes del cambio, el `COPY . .` de la etapa de compilación lo habría metido en la caché de construcción. |
| Y-D2 | LT-5 y LT-4 (act.), «con una ejecución anotada en `worker-notes.md`». | Sin ejecución con clave. Sólo `go vet -tags live ./...` y el enlazado de los binarios (`go test -tags live -run '^$'`). Además, LT-5 sin clave, en un contenedor sin red (`--network none`): `SKIP` «YouVersion inactivo: no key», 0 peticiones. | Orden del orquestador: nada de clave real ni de peticiones a YouVersion. Él ejecutará las pruebas en vivo cuando la licencia de Biblica del usuario esté activa. Lo mismo vale para M-T-22 y para la segunda parte de M-T-23. |
| Y-D3 | M-T-7 (act.) y la primera parte de M-T-23, con los proveedores reales. | Con el Bible API falso sin datos (`FAKE_PROVIDER_EMPTY=true`), y `YOUVERSION_ENABLED=false` o la clave vacía. | Es el mismo camino del código (Bible API falla y YouVersion está inactivo), sin red ni clave. |
| Y-D4 | Pruebas manuales con `docker compose` (§12.6.4). | Proyecto `-p innovasis-worker`, con los puertos 18080/18081 puestos por un archivo de override fuera del repo (`ports: !override`) y `--env-file` hacia un archivo con la clave de marcador. | El usuario tiene su copia de la API en marcha (proyecto `innovasis-bible-api`, puerto 8080), y el `name:` de `docker-compose.yml` es ese mismo proyecto: sin `-p`, un `down` habría actuado sobre su contenedor. El `--env-file` evita que la interpolación lea el `.env`. |
| Y-D5 | §12.4.4: tres cabeceras por petición. | El transporte del cliente lleva `DisableCompression`. | Si no, Go añade `Accept-Encoding: gzip` y la petición llevaría cuatro. |
| Y-D6 | D28: un `YOUVERSION_BASE_URL` inválido da un error claro. | Si el valor lleva `@`, `?` o `#`, el mensaje no lo muestra. | Puede llevar credenciales o una clave en la consulta. Los demás errores sí muestran la URL. |
| Y-D7 | C3: hace falta `max-age`. | Un `max-age` (o `s-maxage`) repetido, o que no sea un entero de segundos, no se guarda. Un valor enorme se acota a 2147483648 s. | Lectura conservadora: ante la duda, sin caché. El tope es el que recomienda RFC 9111 §1.2.2. |
| Y-D8 | D24: `Retry-After` en segundos, ≥ 1. | Se aceptan ceros a la izquierda (`0030` → 30 s). `0` y `000` no valen, y el tope es 86 400 s. | Sólo dígitos, como dice D24. |
| Y-D9 | U-FAKE-7: los pasajes que no existen → `404`. | El falso también da `404` a un id que no está en su forma canónica (`JHN.015.016`, `JHN.15.+16`). | Lo trata como un pasaje que no existe: el cliente sólo pide la forma canónica. |
| Y-D10 | U-FAKE-7. | El falso comprueba `format` antes que la edición y el pasaje: `format=html` da `422` aunque la edición no exista. | Un orden fijo, documentado en `internal/fakeprovider/youversion.go`. |
| Y-D11 | M-T-20 y M-T-21 cuentan las peticiones en `docker compose logs fakeprovider`. | `fakeprovider.LogRequests` escribe una línea por petición (`fake request method=… path=… status=…`), sin cuerpos, cabeceras ni consulta; `cmd/fakeprovider` lo usa. | El falso no registraba sus peticiones. Va en el paquete para poder probarlo (`TestLogRequests`). |
| Y-D12 | — | Tests que el plan no pide: `TestStartupAttrs` (`cmd/api`: la línea de arranque lleva los campos de YouVersion y nunca la clave), `TestLogRequests` y `TestObserveHook` (el gancho de LT-5). | Cubren código nuevo que las tablas de §12.6 no nombran. |
| Y-D13 | D22: `copyright` o, si está vacío o ausente, `promotional_content`. | Los dos campos deben ser cadenas (o `null`) aunque baste el primero: otro tipo → `invalid_payload`. | Una respuesta con un tipo inesperado no tiene la forma documentada. |
| Y-D14 | D25: la caché por tema (D14) no se aplica a YouVersion. | `Source.CacheTTL` documenta que un `Attributor` debe tener `0`, porque esa caché sólo guarda versículos, no la atribución. `NewTopicsService` conecta YouVersion con `0`. | Si no, un acierto saldría sin `attribution`. |
| Y-D15 | M-T-23: `youversionOff="disabled"`. | La línea muestra `youversionOff=disabled` (y `youversionOff="no key"`). | El `TextHandler` de `slog` sólo pone comillas a los valores con espacios o caracteres especiales. El README muestra la salida real. |
| Y-D16 | LT-4 (act.). | La mitad `nvi` es un subtest (`TestLiveTopicsEndToEnd/nvi`). Con clave, antes de la primera petición comprueba que los 5 temas cuestan como mucho 38 peticiones (D30). | Así, un `t.Skip` por `403` o `429` no oculta el resultado de `rv1960`. |
| Y-D17 | LT-5: anotar estado, latencia y cabeceras «mediante una función interna del cliente». | Campo `observe` de `youversion.Client`, `nil` en producción. Recibe cada respuesta: estado, latencia y cabeceras, y el cuerpo sólo de un `2xx`. LT-5 usa el cuerpo de los metadatos para saber de qué campo salió la atribución, y nunca lo imprime. | El plan no fija la forma. |
| Y-D18 | R4: `-count=20` de `topics`, `app`, `bolls` y `bibleapi`. | También `youversion`. | Sus tests de serie, plazo y pausa dependen del tiempo. |
| Y-D19 | U-API-7, I-T-13, U-BOL-9, U-YV-7 e I-T-36: la URL de un servidor `httptest` ya cerrado → `network`. U-API-10, I-F-8 e I-T-39 usaban lo mismo. | `hangUpServer`, en los tests de `app`, `bibleapi`, `bolls` y `youversion`: un servidor que cierra cada conexión en cuanto llega la petición y que conserva su puerto hasta el final del test. El cliente recibe un error de transporte (`EOF` o `connection reset`, en vez de `connection refused`) y lo clasifica como `network`, igual que antes. Commit `49b4bd1`. | El puerto de un servidor cerrado queda libre en el acto. Con cinco paquetes `-race` en paralelo (el `-count=20` de R4), el servidor de otro test lo tomó y respondió. R4 falló en `app` y `youversion`, y una tanda de prueba dio `kind = invalid_payload` en `bolls` y en `bibleapi`: un `invalid_payload` sólo sale de una respuesta, así que respondió otro servidor (ver «R4» abajo). El criterio (AC3) no cambia. El plan decía «servidor cerrado»; desde `bc2a4db`, la regla R5 (§13.1) adopta este servidor. |

### Verificación con Docker Compose (2026-12-17)

Proyecto `innovasis-worker`, perfil `fake`, con las tres URLs apuntando al falso y la clave de marcador (Y-D4). Las respuestas se resumieron con estado, `provider`, cantidad de versículos, tuplas, limpieza y un hash del cuerpo. Las peticiones a YouVersion se contaron con las líneas `fake request … path=/v1/…` del falso. Ninguna URL apunta a un proveedor real, así que el texto es siempre el marcador.

- **Arranque:** `youversion=on youversionBaseUrl=http://fakeprovider:8081 youversionBibleId=128 youversionTimeout=5s`, sin la clave.
- **Demo sana:** `holy-supper` con `nvi` → `200` `bible-api`, 11 versículos, sin la clave `attribution`; 0 peticiones a `/v1/`.
- **M-T-19** (`FAKE_PROVIDER_EMPTY=true`): `holy-supper` con `nvi` → `200`, `"provider":"youversion"` y `attribution` justo después; 11 versículos con las tuplas del catálogo y el marcador limpio. `election` con `nvi` → `200`, 6 versículos (empieza por Efesios 1:4, como el ejemplo del contrato). `rv1960` sigue en `bolls.life`. Peticiones a `/v1/`: 12 + 7 = 19.
- **M-T-20:** con `FAKE_YV_FAIL_STATUS=403` y con `401` → `502` con `fallback` = `{"provider":"youversion","reason":"upstream_status","upstreamStatus":403}` (y `401`), tras una sola petición a `/v1/`. Con `429`: `retryAfter` 30. Repetida a los 2 y 4 s (`soul` y `election`): 28 y 26, todavía 1 petición a `/v1/`. `rv1960` → `200`.
- **M-T-21:** sin `FAKE_YV_CACHE_CONTROL`, `soul` con `nvi` dos veces → 12 peticiones a `/v1/`. Con `public, max-age=60` → 6, y los dos cuerpos con el mismo hash. En el log de la API, las líneas `provider fallback used` de YouVersion llevan siempre `cache=off` (Y-D14).
- **M-T-23, primera parte, y M-T-7 sin clave** (Y-D3):
  - Con `YOUVERSION_ENABLED=false`: arranque `youversion=off youversionOff=disabled` (Y-D15), y `soul` con `nvi` → el `502` de siempre, con `fallback` = `{"provider":"bolls.life","reason":"unsupported_version"}`; 0 peticiones a `/v1/`.
  - Con la clave vacía: `youversionOff="no key"`, y el mismo `502`.
- **M-T-24** (tras la tarea 37): `ls -a /src` en la etapa `build` no lista ni `.env` ni `.env.example`.
- **Limpieza:** `docker compose -p innovasis-worker … down -v --rmi local`, después de listar el proyecto con `ps`. Se borraron sus 2 contenedores, su red, su volumen y sus 2 imágenes. El contenedor del usuario (`innovasis-bible-api-api-1`) siguió `healthy` todo el tiempo, y su imagen no se tocó. Al final de la ronda (R4 incluido) se compararon las listas de Docker con las del 2026-12-10. Las únicas diferencias son las del proyecto `innovasis-bible-api` del usuario, creado el 2026-12-14: su contenedor, su imagen, su red y su volumen. Hay 301 volúmenes huérfanos, antes y después.

### R4: ejecuciones repetidas con `-race` (2026-12-17)

En `golang:1.27`, sin red (`--network none`), sobre copias del árbol hechas con `git archive` (sin `.env`). El `-count=20` incluye `youversion` (Y-D18).

**Primera vuelta, en `d3a1d99`: falla.**

| Ejecución | Resultado |
|---|---|
| 5 × `go test -race -count=1 ./...`, solas | exit 0 en las 5: los 13 paquetes con tests `ok` |
| 5 × `go test -race -count=1 ./...`, cada una con otra suite completa `-race` a la vez en el mismo contenedor | exit 0 en las 5, y también en las 5 suites de carga |
| `go test -race -count=20 ./internal/topics ./internal/app ./internal/bolls ./internal/bibleapi ./internal/youversion` | **falla**: `TestIntegrationProviderNetworkError` (I-T-13, `app`) y `TestNetworkAndTimeout` (U-YV-7, `youversion`); los otros tres `ok` |

Ese `-count=20` repetido en `d3a1d99` para ver los mensajes: 3 tandas sobre la copia de trabajo, bien; 6 sobre una copia, 2 fallan:
- `TestNetworkAndTimeout` (U-BOL-9, `bolls`): `kind = invalid_payload`.
- `TestErrorsNameTheProvider` (U-API-10, `bibleapi`): `network: got provider "bible-api" kind "invalid_payload"`.

Los cuatro fallos están en la llamada a un servidor ya cerrado, y un `invalid_payload` sólo sale de una respuesta. Los cinco binarios de test comparten la interfaz de bucle local del contenedor, así que otro servidor había tomado el puerto liberado. La corrección es Y-D19 (`49b4bd1`); el código de la API no cambia.

**Segunda vuelta, en `49b4bd1`: ningún fallo.**

| Ejecución | Resultado |
|---|---|
| 5 × `go test -race -count=1 ./...`, solas | exit 0 en las 5 |
| 5 × `go test -race -count=1 ./...`, cada una con otra suite completa `-race` a la vez | exit 0 en las 5, y también en las 5 suites de carga |
| `go test -race -count=20` de los mismos cinco paquetes | `ok` los 5 (15,6 s, 48,0 s, 7,9 s, 4,0 s y 8,9 s) |
| 6 × ese `-count=20` más (la tanda que en `d3a1d99` falló 2 de 6 veces) | 6/6 `ok` |
| `go test -race -count=1 -v ./...` | 203 tests (340 con subtests): 340 PASS, 0 FAIL, 0 SKIP |

**Contraprueba de Y-D19.** Se hizo en un solo contenedor, con un proceso aparte (`churn`, fuera del repo): 128 goroutines abren puertos `:0` sin pausa y responden 404 durante 3 ms en cada uno. Mientras tanto corrieron los tests de red: U-API-7 y U-API-10 con `-count=2000`, I-T-13 con `-count=2000`, y U-BOL-9 y U-YV-7 con `-count=200`. En total, 6400 ejecuciones por árbol.
- En `d3a1d99` fallaron 45 de 6400: 24 en U-API-10, 14 en I-T-13, 6 en U-API-7 y 1 en U-BOL-9. Todas dieron `upstream_status` 404, es decir, respondió `churn`.
- En `49b4bd1` fallaron 0 de 6400.

## Correcciones T-12, T-13 y T-14 (2026-12-19)

Implementación de [`plan.md`](plan.md) §13 (tareas 44–46) y del contrato actualizado en `bc2a4db`. Los hallazgos están en [`review.md`](review.md) §9.

| Tarea | Commit |
|---|---|
| 44 | `96f7a02` fix(test): refused connections in the provider clients (T-12) |
| 45 | `49723b0` fix(docker): keep .env files of any folder out of the build context (T-13) |
| 46 | `ff19d9b` fix(config): only loopback IPs and plain names over http (T-14) |

**R5 adopta Y-D19.** El plan describe ahora los errores de red como los prueban los tests desde `49b4bd1`. `hangUpServer` y sus casos no cambian; la tarea 44 sólo añade la conexión rechazada en los tres clientes.

**Aceptación de la tarea 44**, en `golang:1.27`:

```
$ go test -race -count=200 -run '^TestNetwork' ./internal/bibleapi ./internal/bolls ./internal/youversion
ok  	innovasis-bible-api/internal/bibleapi	1.351s
ok  	innovasis-bible-api/internal/bolls	12.065s
ok  	innovasis-bible-api/internal/youversion	22.446s
```

Son 600 ejecuciones sin ningún fallo. Contraprueba, en una copia del árbol: si los clientes toman una conexión rechazada por un `timeout`, en los tres paquetes falla el caso nuevo y sólo ése. Los mensajes de `bibleapi` y `bolls` muestran la causa: `dial tcp 127.0.0.1:1: connect: connection refused`.

**M-T-24 (act.)**, con la línea del README y en copias limpias. Cada copia tenía `.env.example` y los cuatro archivos con una clave inventada:

| Commit | Lo que encuentra `find` en `/src` |
|---|---|
| `49723b0`, con la corrección | `/src/cmd/api/main.go` y `/src/cmd/fakeprovider/main.go` |
| `96f7a02`, el anterior | esos dos, más `/src/cmd/api/.env` y `/src/internal/config/.env.local` |

Las copias y la imagen `rv-build` se borraron, y la lista de imágenes quedó como estaba.

**Tarea 46.** Los casos nuevos de U-CFG-6 se escribieron antes que la corrección. Con el código anterior daban 14 fallos (los 7 hosts, con `FALLBACK_ENABLED` vacío y con `false`), siempre porque el valor se aceptaba. Además, arranqué el binario real en un contenedor sin red y con una clave inventada:
- **Arranca con `youversion=on`:** `localhost`, `fakeprovider`, `fake_provider-2`, `127.0.0.1`, `[::1]` y `nas` por `http`, y la URL por defecto.
- **Termina con el error nuevo:** los 7 hosts de U-CFG-6, `example.com` y `[2001:db8::1]` por `http`.

**Suite** en `ff19d9b`: `go test -race -count=1 -v ./...` da 203 tests (340 con subtests): 340 PASS, 0 FAIL, 0 SKIP, y ninguna carrera. El número no cambia porque los casos nuevos van dentro de U-API-7, U-BOL-9, U-YV-7 y U-CFG-6. `go vet ./...` y `go vet -tags live ./...`, limpios.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| Y-D20 | §13.5, M-T-24 (act.): hacer la copia limpia y crear los cuatro archivos son dos comandos. | En el README son una sola línea, unida con `&&`. Los comandos son los mismos. | Si la copia falla, el segundo comando se ejecutaría en la copia de trabajo y sobrescribiría el `.env` con la clave real. Lo comprobé en una carpeta aparte con un `.env` inventado: al fallar `git archive` o `mktemp`, el archivo queda intacto. |

## NVI con API Biblia en español (2026-12-20)

Implementación de [`plan.md`](plan.md) §14 (decisiones D32–D42, tareas 48–56), de la tarea 47 (§13.4) y del contrato actualizado en `d8a8d1e`. La decisión del usuario está en [`../challenge.md`](../challenge.md), «Actualización del entorno (2026-12-18)». Estas notas describen el código de `6d679a2`, anterior a las correcciones de T-15, T-16 y T-17 (`1c5d4d0`).

| Tarea | Commit |
|---|---|
| 47 | `15e491b` docs(readme): Docker ignores .env.example too |
| 48 | `800427d` feat(bible): OSIS book codes and the NVI credit |
| 49 | `0221b59` refactor(upstream): shared Cache-Control cache and Retry-After pause |
| 50 | `8efb53c` feat(config): API Biblia en español settings |
| 51 | `7925d1a` feat(fakeprovider): emulate API Biblia en español |
| 52 | `1c24cae` feat(spanishbible): API Biblia en español client |
| 53 | `a08e3d9` feat(topics): try every fallback of a version and credit the NVI |
| — | `3ca2112` test(spanishbible): watchdog for a call that waits for its turn (Y-D27) |
| 54 | `0ba9b77` feat(app): serve nvi through API Biblia en español |
| 55 | `ff39eef` test(live): opt-in checks of API Biblia en español |
| 56 | `d758dfa` docs(readme): the NVI works without a key |
| — | `c2f32c0` fix(test): answers without a body survive other tests closing their servers (Y-D28) |
| — | `6d679a2` test(app): the per-topic cache is only for bolls.life (Y-D28) |

**El objetivo se cumple.** En un clon limpio, sin `.env` ni variables, `docker compose up --build` sirve la NVI real en los cinco temas (M-T-7, más abajo).

Antes de cada commit de código: `gofmt -l .` vacío, `go vet ./...` (también con `-tags live`) y `go test -race -count=1 ./...` en `golang:1.27`, con el `.env` de la copia de trabajo tapado por un archivo vacío.

**La clave.** Ningún paso leyó, imprimió ni copió el `.env`. LT-4 y LT-6 corrieron sin clave, y las pruebas con Compose, en un clon sin `.env`. La clave de marcador sólo se usó contra el proveedor falso. M-T-22 y la segunda parte de M-T-23 necesitan la clave real, así que las hace el orquestador.

**Texto bíblico.** De las respuestas reales sólo se miraron el estado, `provider`, `attribution`, las tuplas, la cantidad y la longitud de los versículos, y si están limpios. Ninguna de las 3682 líneas añadidas fuera de `docs/` desde `d8a8d1e` contiene vocabulario típico de un versículo ni una dirección de correo.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| Y-D21 | §14.4.3 no habla de la clave de la caché por tema (D14). | La clave incluye también el nombre del respaldo. | Con varios respaldos por versión, lo que sirvió uno no debe salir con el nombre de otro. Lo prueba `TestFallbackChainCache`. Hoy sólo bolls.life usa esa caché. |
| Y-D22 | §14.4.5 no fija cómo se nombra la referencia en los errores y el log. | Es el rango tal como se envía, también con un solo versículo, que desde T-15 sale con su vecino: `spa-NVI:John 15:15-16` para Juan 15:16 (D43). Un error por la pausa de un `429` conserva esa referencia. | Identifica la petición exacta. |
| Y-D23 | §14.4.5 no dice qué transporte HTTP usa el cliente. | El de Go por defecto, que pide respuestas comprimidas, como los clientes de Bible API y bolls.life. | El plan pide las cabeceras «como los otros clientes». Sólo `youversion` tiene un transporte propio, porque §12.4.4 fija sus cabeceras exactas. |
| Y-D24 | Tarea 56: los comentarios de `docker-compose.yml`. | Los del servicio `api` van en la tarea 54, con las variables que describen. | Si no, `0ba9b77` habría dejado comentarios falsos. |
| Y-D25 | LT-4 (act.) recorre los temas en `nvi`. | `rv1960` y `nvi` son dos subtests, y un `504` con `details.fallback` se trata como el `502`. Sin ningún respaldo de `nvi` activo, esa mitad se salta. El test cuenta las peticiones con un transporte propio. | Un `429` de bolls.life habría saltado también la parte de `nvi`. Así, el presupuesto de D40 se mide en lugar de suponerse. |
| Y-D26 | §14.4.8: la lista general de `Remove-Item Env:` añade `SPANISH_BIBLE_*` y `FAKE_SB_*`, y todas las demos van en bash y en PowerShell. | La lista general usa comodines: `Remove-Item Env:BIBLE_API_*, Env:FALLBACK_*, …`. En PowerShell hay tres demos completas y la regla para las demás (definir, arrancar, quitar). «Ejecutar con Docker» queda dividida en subsecciones. | La lista no caduca cuando se añade una variable. Comprobado en PowerShell 5.1, también cuando no hay ninguna definida. Las demos sólo se diferencian en las variables. |
| Y-D27 | U-SB-9…U-SB-13. | Más casos que los del plan: un `203` no se guarda en la caché, media respuesta, un cuerpo que se queda a medias y más valores de `Cache-Control`. La llamada que espera turno tiene un vigilante propio (`3ca2112`). | Sin el vigilante, un cliente que no devolviera el turno dejaba el test colgado en lugar de fallar (regla R3). |
| Y-D28 | §14.5 termina en la tarea 56. | Dos commits más, sólo de tests: `c2f32c0` y `6d679a2`. | R4 encontró un test que fallaba a veces, y una mutación, un hueco en I-T-38 e I-T-48. Los detalles, en «Suite, repeticiones y mutaciones». |

### Pruebas en vivo (una ejecución, 2026-12-20)

Sin clave, en `golang:1.27`:

```
go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd' -count=1 -p 1 -v ./internal/spanishbible ./internal/app
```

| ID | Resultado | Detalle |
|---|---|---|
| LT-6 | PASS (4,2 s) | 3 peticiones: Juan 15:16 (NVI, 901 ms), Salmos 42:1-2 (NVI, 659 ms) y Juan 15:16 (RVR1960, 604 ms). Las tres `200`, con el rango exacto, texto limpio y `Cache-Control: public, max-age=14400`, sin `Age` ni `Vary`. El número sigue pegado al texto en los 4 versículos. Los dos textos de Juan 15:16 son distintos. |
| LT-4, `nvi` | PASS (8,2 s) | 20 peticiones a API Biblia en español. Los 5 temas → `200`, `spanish-bible-api`, atribución de 91 caracteres y 5, 6, 5, 11 y 6 versículos limpios y sin cifra inicial, en 758, 590, 660, 589 y 601 ms. |
| LT-4, `rv1960` | PASS (27,5 s, con las pausas entre temas) | 5 peticiones a bolls.life y ningún `429`. Los 5 temas → `200`, `bolls.life`, sin `attribution`: el primero en 1,5 s y el resto en ≈ 0,26 s. |

En total, 23 peticiones a la API; el presupuesto es de 25 (D40).

Antes hubo un ensayo contra el proveedor falso, para no gastar la ejecución real en un error del test. Con todo sano, las dos pasan con 3 y 20 peticiones. Con un `503`, un plazo vencido, un fallo de red o el respaldo desactivado, se saltan. Con un `404` o con otra traducción, fallan. Con un `403` de YouVersion, LT-4 pasa, servida por `spanish-bible-api`.

### Verificación con Docker Compose (2026-12-20)

En un clon de `ff39eef` hecho en una carpeta nueva y sin `.env`; los commits posteriores sólo cambian documentación, `.env.example` y tests. Los comandos son los del README, con otro nombre de proyecto (`-p innovasis-worker`) y otros puertos (28080 y 28081), para no tocar la copia del usuario.

| Prueba | Resultado |
|---|---|
| **M-T-7**, proveedores reales, sin clave | Los 5 temas con `nvi` → `200`, `spanish-bible-api`, la línea de D36 y 5, 6, 5, 11 y 6 versículos con las tuplas del catálogo, limpios y sin número inicial; el primero en 2,9 s y el resto en ≈ 0,27 s. Los 5 con `rv1960` → `200`, `bolls.life`, sin `attribution`; al repetir `soul`, `cache=hit`. Arranque: `youversion=off youversionOff="no key" spanishBible=on` |
| M-T-14 y M-T-25 | `holy-supper` → `200` con 11 versículos de marcador: `bolls.life` en `rv1960`, y `spanish-bible-api` con la línea de D36 en `nvi` |
| M-T-19 | `200`, `youversion`, su atribución de marcador y 11 versículos |
| M-T-20 | `502` con `details.fallback` de `youversion` y `403`, y después `401`. Con `429`, `retryAfter` 30 y, 2 s más tarde, 28, con una sola petición a `/v1/` |
| M-T-21 | 6 peticiones a `/v1/` en dos respuestas iguales; sin la cabecera, 12 |
| M-T-26 | El mismo cuerpo que en M-T-25. En el log, `provider fallback failed` con `fallback=youversion` y el estado 403; después, `provider fallback used` con `fallback=spanish-bible-api` |
| M-T-27 | `502`: primero, `invalid_payload`; con `FAKE_SB_FAIL_STATUS=503`, `upstream_status` y `503`, de `spanish-bible-api` en los dos casos |
| M-T-28 | 4 peticiones a `/api/books/` en dos respuestas iguales |
| M-T-29 | `FALLBACK_ENABLED=false` → `502` sin `details.fallback`. `SPANISH_BIBLE_ENABLED=false YOUVERSION_ENABLED=false` → `502` con `{"provider":"bolls.life","reason":"unsupported_version"}`. En los dos, `spanishBible=off` |

También se ejecutaron con el comando nuevo las demás demos del README (M-T-3, M-T-4, M-T-8, M-T-9, M-T-13 y M-T-15…M-T-18), con el resultado de su tabla, y el bloque «Ejecutar con Go», dentro de un contenedor. Con una clave inventada en el `.env` de una copia, la configuración de Compose la contiene; con `--env-file fake.env`, no.

Limpieza: se borraron los contenedores, la red, el volumen y las imágenes del proyecto `innovasis-worker`. El contenedor del usuario siguió `healthy`.

### Suite, repeticiones y mutaciones (2026-12-20)

**Suite** en `6d679a2`: `go test -race -count=1 -v ./...` da 242 tests (396 con subtests): 396 PASS, 0 FAIL, 0 SKIP, y ninguna carrera. En `ff19d9b` eran 203 (340). `go vet ./...` y `go vet -tags live ./...`, limpios.

**R4**, en una copia del árbol y sin red:

| Commit | 5 suites solas | 5 con otra suite a la vez | `-race -count=20` de los 7 paquetes con plazos |
|---|---|---|---|
| `d758dfa` | todas pasan | las 10 pasan | un fallo: `TestInvalidShape` (U-SB-7), en `spanishbible` |
| `6d679a2` | todas pasan | las 10 pasan | todo pasa |

**El fallo intermitente era del test, no del cliente.** El servidor del test manda una respuesta vacía y se espera `invalid_payload`; una vez llegó un error de red, `http: CloseIdleConnections called`. Son dos causas juntas:
- La conexión de una respuesta sin cuerpo queda libre un instante antes de que el cliente reciba esa respuesta.
- `httptest.Server.Close` cierra las conexiones libres del transporte por defecto de Go, que comparten los tests en paralelo.

Así, un test que cerraba su servidor en ese instante rompía la respuesta de otro. El programa nunca llama a `CloseIdleConnections`, así que en producción no ocurre. Lo medí fuera del repositorio, mientras 6 goroutines abrían y cerraban servidores sin parar:

| Respuesta | Peticiones | Rotas |
|---|---|---|
| `200` vacía | 62 717 | 26 |
| `429` vacía | 62 821 | 20 |
| `200` vacía, con `Flush` | 57 728 | 0 |
| `429` con cuerpo | 58 413 | 0 |

`c2f32c0` lo corrige en todos los tests con el mismo problema:
- `bibleapi`, `bolls` y `spanishbible` ocultan `CloseIdleConnections` en su `TestMain`. Con una respuesta `204` y el cliente de `spanishbible`, antes se rompían 12 de 67 654; después, ninguna de 105 497.
- En `app`, la respuesta vacía de I-T-11 va con `Flush`, y el `429` de I-T-47 lleva cuerpo.
- `youversion` no lo necesita, porque su cliente tiene un transporte propio.

**Mutaciones:** un cambio pequeño en el código cada vez, en copias del árbol, para ver si algún test lo detecta.
- Tarea 52: los tests detectan las 28.
- Tareas 53 y 54: al principio, 16 de 17. La que sobrevivió aplicaba al proveedor nuevo la caché por tema de bolls.life. Desde `6d679a2`, I-T-48 corre con `FALLBACK_CACHE_TTL` de 1 h y la detecta. I-T-38 tenía el mismo hueco con YouVersion, y también queda cerrado.

## Correcciones T-15, T-16 y T-17 (2026-12-20 y 2026-12-21)

Implementación de [`plan.md`](plan.md) §15 (tareas 57–60), con los hallazgos de [`review.md`](review.md) §10.6 y la observación de §10.7. Después, la sugerencia T-18 y tres detalles de la revisión de las tareas 54–56 (en `7b0a3a5`). El orquestador me los pasó antes de que estuvieran en `review.md`; son documentación y un test, sin cambio de plan.

| Tarea | Commit |
|---|---|
| 57 | `c307a7f` fix(spanishbible): ask for two verses when a reference has one (T-15) |
| 58 | `0e1969a` fix(spanishbible): no other number before the text (T-16) |
| 59 | `7bba6c4` fix(test): cache before turns, pauses only on 429 and the body limit (T-17) |
| 60 | `4f6b889` fix(config): 10 s for API Biblia en español by default |
| T-18 | `285faf2` fix(readme): run only the NVI live tests (T-18) |
| Detalles 1 y 2 | `35e93c1` docs(readme): the PowerShell cleanup of M-T-8 and M-T-9, and strict mode |
| Detalle 3 | `ff87bd5` test(api): the startup line does not depend on the key (D27) |
| Pruebas en vivo | `2f5fa7b` docs(readme): live results of the NVI tests, 2026-12-21 |

**Primero los tests.** Antes de cada corrección, sus tests fallaron con el código anterior:
- **Tarea 57:** U-SB-14 e I-T-50. I-T-50 daba `200` en `soul`, con el aviso como texto: es T-15 tal cual.
- **Tarea 58:** el código anterior aceptaba los 13 casos nuevos de U-SB-5 que deben dar `invalid_payload`.
- **Tarea 60:** U-CFG-1 y `TestStartupAttrs` encontraban `5s`.
- **Tarea 59:** sólo añade tests. Sus mutaciones, abajo, muestran que cubren lo que les toca.

**Cada caso de `invalid_payload` sigue probando lo suyo.** Juan 15:16 sale ahora como `15:15-16`, así que una respuesta con sólo el versículo 16 ya es inválida por la cantidad. Por eso:
- **Los cuerpos fijos de Juan 15:16 llevan también el 15,** válido y con texto propio (`john16` en `client_test.go`, y U-SB-11 en `load_test.go`). El defecto que se prueba va siempre en el 16.
- **`checkInvalid` comprueba además la causa** con `errors.Is` (Y-D29). La comprobación ya sirvió. Con la mutación de la tarea 57, los casos inválidos de Juan 15:16 de U-SB-3…U-SB-7 seguían dando `invalid_payload`, pero por la cantidad y no por su causa. Sin ella, esos casos habrían pasado.

**La regla de T-16 no acepta nada nuevo.** Comparé la regla nueva con la anterior, fuera del repositorio, en 6 950 340 textos generados. Son todas las combinaciones de hasta 5 signos (cifras, guiones, espacio, punto, coma, `[`, letras, `¹` y `１`), solas, tras `16` y antes de `Texto`, para los versículos 1, 6, 16 y 17. La nueva no acepta ninguno que la anterior rechazara, y donde las dos aceptan da el mismo texto. Rechaza 2 306 122 más.

**Aceptación de la tarea 60.** En una copia limpia y sin `.env`, `docker compose -p innovasis-worker --env-file fake.env config`, filtrado por la variable, muestra `SPANISH_BIBLE_TIMEOUT: 10s`. La copia se borró.

**Detalle 1, en PowerShell 5.1.** Con la variante M-T-9 de la pista, la línea anterior daba 1 error y dejaba `FAKE_PROVIDER_DELAY` puesta. La nueva, con comodines como la lista general (Y-D26), da 0 errores y no deja nada con las dos variantes. Tampoco da errores sin ninguna variable puesta.

**Mutaciones**, cada una sola en una copia del árbol:

| Tarea | Mutación | La detectan |
|---|---|---|
| 57 | pedir otra vez un solo versículo | U-SB-1…U-SB-7, U-SB-11, U-SB-14 e I-T-50 |
| 58 | quitar el paso 2 de §15.2 | U-SB-5, U-SB-14 e I-T-45 |
| 59 | quitar la primera consulta a la caché | U-SB-12 (`TestCacheBeforeTurns`) |
| 59 | abrir la pausa con cualquier estado | U-SB-9 |
| 59 | subir el límite del cuerpo a 1 GiB | U-SB-7 |
| Detalle 3 | añadir a la línea de arranque la longitud de la clave | `TestStartupAttrs`, en los 3 casos con clave |
| Detalle 3 | añadir sus 4 primeros caracteres | igual. La búsqueda de la clave misma no detecta ninguna de las dos |

**Suite** en `ff87bd5`: `go test -race -count=1 -v ./...` da 245 tests (399 con subtests): 399 PASS, 0 FAIL, 0 SKIP, y ninguna carrera. En `6d679a2` eran 242 (396); los nuevos son U-SB-14, I-T-50 y `TestCacheBeforeTurns`. `gofmt`, `go vet ./...` y `go vet -tags live ./...`, limpios.

**R4** en `ff87bd5`, en una copia del árbol y sin red: las 5 suites solas y las 5 con otra suite a la vez pasan, y `-race -count=20` de los 7 paquetes con plazos también. Había que repetirlo, porque esta ronda añade tests de turnos y pausas (U-SB-9 y U-SB-12).

### Pruebas en vivo (una ejecución, 2026-12-21)

Corrieron el 2026-12-21 y no el 20: el equipo estuvo suspendido unas 31 h durante el commit de la tarea 60. Sin clave, en `golang:1.27`, con el filtro de T-18:

```
go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd/nvi' -count=1 -p 1 -v ./internal/spanishbible ./internal/app
```

| ID | Resultado | Detalle |
|---|---|---|
| LT-6 | PASS (3,9 s) | 3 peticiones, las tres `200` con `Cache-Control: public, max-age=14400` y sin `Age` ni `Vary`. Juan 15:16 sale como `15:15-16` (NVI, 873 ms) y sólo vuelve el 16. Después, Salmos 42:1-2 (NVI, 548 ms) y Juan 15:16 en RVR1960 (443 ms), que sigue como `15:16-16` porque va por `passage` (D43). Las tres traen texto limpio, y el número sigue pegado en los 5 versículos recibidos. |
| LT-4, `nvi` | PASS (9,4 s) | 20 peticiones a API Biblia en español. Los 5 temas → `200`, `spanish-bible-api`, atribución de 91 caracteres y 5, 6, 5, 11 y 6 versículos limpios, en 1,9 s, 608, 594, 589 y 643 ms. |

En total, 23 peticiones a la API y ninguna a bolls.life; el presupuesto es de 25 (D40). Nada falló, así que no repetí nada. El primer tema tardó 1,9 s (el 2026-12-20, 758 ms); los demás, como entonces, ≈ 0,6 s.

Antes hubo un ensayo sin red contra el proveedor falso, también con el filtro nuevo:
- **Con todo sano**, LT-6 hace 3 peticiones (Juan 15:16, ya como `15:15-16`) y la parte `nvi` de LT-4, 20. La parte `rv1960` no corre.
- **Se saltan** con un `503`, un plazo vencido, un fallo de red o el respaldo desactivado.
- **Fallan** con un `404` o con otra traducción.
- **Con un `403` de YouVersion**, LT-4 pasa, servida por `spanish-bible-api`.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| Y-D29 | §15.6: los casos de `invalid_payload` de U-SB-3…U-SB-7 no deben pasar porque falte el 15. | Además de los cuerpos con el 15, cada caso comprueba su causa. El error de cantidad tiene un centinela propio, `errCount`, como las demás causas. | Si un cuerpo falla por algo distinto de lo que se prueba, el caso lo dice. Es lo que §15 advierte. |
| Y-D30 | §15.5, tarea 58: `client.go`, U-SB-5 y el README. | También cambia `live_test.go`: LT-6 contaba los números pegados con `leadingNumber`, y ahora usa `leadingDigits`. | Sin el cambio, `go vet -tags live` no compila. Para un número pegado, la cuenta es la misma. |
| Y-D31 | Detalle 3: `TestStartupAttrs` debe notar que la línea de arranque lleve la longitud de la clave (D27). | Cada caso con clave compara la línea, sin la hora, con la de otra clave que no tiene nada en común con la primera, ni la longitud. | Buscar la longitud no sirve: la del canario, 24, también está en `fallbackCacheTtl=24h0m0s`. Comparar también detecta un prefijo o un hash. |
| Y-D32 | §14.6.3 ejecuta las dos mitades de LT-4, y §14.6.4 repite las comprobaciones manuales al terminar la tarea 60. | Por indicación del orquestador, sólo LT-6 y la parte `nvi` de LT-4, con el filtro de T-18, y ninguna comprobación manual. §15.6 dice que no hace falta repetirlas. | Ninguna petición a bolls.life, que limita la tasa. Ningún cambio de esta ronda toca `rv1960`. |

## Retirada de YouVersion (2026-12-22)

Implementación de [`plan.md`](plan.md) §16 (tareas 61–69), por la decisión del usuario del 2026-12-22 (`docs/challenge.md`, «Actualización del entorno (2026-12-22)»). La clave del usuario ya estaba borrada y no hay ningún `.env`; no creé ninguno.

| Tarea | Commit |
|---|---|
| 61 | `3cc37af` chore(app): stop wiring YouVersion |
| 62 | `2772f43` chore: remove the youversion package |
| 63 | `b037810` chore(config): remove the YOUVERSION_* settings and the secret package |
| 64 | `aa0263d` chore(topics): the credit of the version is the only attribution |
| 65 | `39075e2` chore(fakeprovider): remove the YouVersion routes |
| 66 | `7829d4f` chore: remove the YouVersion provider name and the USFM codes |
| 67 | `a2b9f4b` chore(compose): no YouVersion settings and no env template |
| 68 | `97e6a76` docs(readme): remove YouVersion |

**Cada commit deja la suite en verde, sin red.** Antes de cada uno corrieron `gofmt`, `go build ./...`, `go vet ./...`, `go vet -tags live ./...` y, en `golang:1.27` con `--network none`, `go test -race -count=1 ./...`. Pasaron 15 paquetes en la tarea 61, 14 en la 62 y 13 desde la 63, sin ningún fallo.

**Qué salió:**
- los paquetes `internal/youversion` (con LT-5) e `internal/secret`;
- las cinco `YOUVERSION_*` de `config`, `topics.Attributor`, `provider.NameYouVersion` y los códigos USFM de `internal/bible`;
- las rutas `/v1/…` y las `FAKE_YV_*` del proveedor falso;
- de compose, las `YOUVERSION_*` y `FAKE_YV_*`; además, `.env.example` y la excepción `!.env.example` de `.gitignore`;
- del README, lo que enumera la tarea 68.

Una `YOUVERSION_*` que siga en el entorno ya no cambia nada (D49): `config` sólo pide las 11 variables del contrato §6 que lee (U-CFG-10).

**Recuento.** En `97e6a76`, sin red, `go test -race -count=1 -v ./...` da 213 tests (350 con subtests): 350 PASS, 0 FAIL, 0 SKIP y ninguna carrera. Sin `-race`, lo mismo. En `4ad6281`, al empezar, eran 245 (399). Faltan 32: salen 33 tests de YouVersion y entra U-CFG-10; `TestLogRequests` sólo cambia de archivo. Por archivo, en funciones `Test…` y sin los archivos de la etiqueta `live`:

| Archivo | Antes | Después | Qué |
|---|---|---|---|
| `internal/youversion/*_test.go` | 12 | 0 | U-YV-1…U-YV-10 (D46) |
| `internal/secret/secret_test.go` | 2 | 0 | U-SEC-1 (D47) |
| `internal/config/youversion_test.go` | 3 | 0 | U-CFG-6…U-CFG-8 (D48) |
| `internal/config/config_test.go` | 6 | 7 | U-CFG-10, nuevo |
| `internal/fakeprovider/youversion_test.go` | 4 | 0 | U-FAKE-7…U-FAKE-9, y `TestLogRequests`… |
| `internal/fakeprovider/log_test.go` | 0 | 1 | …, que pasa a este archivo (D53) |
| `internal/bible/books_test.go` | 6 | 5 | U-BIB-5 (D56) |
| `internal/topics/fallbacks_test.go` | 4 | 3 | U-SVC-20 (D50) |
| `internal/app/topics_youversion_test.go` | 10 | 0 | I-T-32…I-T-41 |
| `internal/app/topics_spanish_test.go` | 9 | 8 | I-T-43 |

`go list ./...` da 14 paquetes, ninguno de YouVersion ni `secret`. `gofmt`, `go vet ./...` y `go vet -tags live ./...` quedan limpios.

**Mutaciones**, cada una sola en una copia de `97e6a76`, sin red (§16.2):

| Mutación | La detecta |
|---|---|
| M1: `LoadFrom` pide además `YOUVERSION_APP_KEY` y no la usa | U-CFG-10, por la lista de nombres pedidos. Los demás tests de `config` pasan |
| M2: `LoadFrom` pide además `YOUVERSION_TIMEOUT` y la valida, como antes de §16 | U-CFG-10, en sus dos mitades: la lista de nombres, y el resultado con un valor no válido en esa variable, que da un error en lugar de los defectos. Los demás tests de `config` pasan |

**R4** en `97e6a76`, en Docker y sin red, tardó 141 s. Pasan las 5 suites solas y las 5 con otra suite a la vez, con 13 paquetes cada vez. También pasa `-race -count=20` de los 9 paquetes de la lista: `topics`, `app`, `bolls`, `bibleapi`, `spanishbible`, `upstream`, `fakeprovider`, `config` y `cmd/api` (Y-D43).

**Búsqueda de §16.5.** En `97e6a76`, `git grep -nIiE 'youversion|yvp|fake_yv|usfm|(^|[^a-z])yv'`, con las exclusiones de §16.5, no encuentra nada. Este archivo está entre las exclusiones.

### Pruebas en vivo (una ejecución, 2026-12-22)

Tras la tarea 66, como pide §16.4, corrió una sola ejecución, sin clave y sin `.env`, en `golang:1.27` y con el comando de §14.6.3:

```
go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd' -count=1 -p 1 -v ./internal/spanishbible ./internal/app
```

| ID | Resultado | Detalle |
|---|---|---|
| LT-6 | PASS (3,9 s) | 3 peticiones, las tres `200` con `Cache-Control: public, max-age=14400` y sin `Age` ni `Vary`: Juan 15:16 como `15:15-16` (NVI, 868 ms), Salmos 42:1-2 (NVI, 505 ms) y Juan 15:16 en RVR1960 (477 ms). Texto limpio, y el número sigue pegado en los 5 versículos recibidos. |
| LT-4, `rv1960` | SKIP (27,7 s) | `soul`, `election`, `baptism` y `holy-supper` → `200`, `bolls.life`, con 5, 6, 5 y 11 versículos, en 1,5 s, 277, 260 y 361 ms. En `clothing`, bolls.life respondió `429`, y la subprueba se saltó («bolls.life limita la tasa (429)»). |
| LT-4, `nvi` | PASS (8,2 s) | Los 5 temas → `200`, `spanish-bible-api`, con la atribución de D36 (91 caracteres) y 5, 6, 5, 11 y 6 versículos, en 780, 587, 593, 574 y 623 ms. 20 peticiones a API Biblia en español. |

En total hubo 23 peticiones a API Biblia en español (3 + 20, las previstas) y 5 a bolls.life (4 `200` y el `429`), dentro del máximo de 5. El `429` es un fallo del proveedor, así que no repetí nada (Y-D41). La mitad `rv1960` no cambia con §16 (§16.3).

Antes hubo un ensayo sin red contra el proveedor falso, con el mismo comando y con el filtro de T-18:
- **Con todo sano**, pasan las dos. LT-6 hace 3 peticiones. LT-4 trae los 5 temas de `rv1960` de bolls.life (5 peticiones) y los de `nvi` de `spanish-bible-api`, con la atribución de 91 caracteres (20 peticiones).
- **Se saltan** con un `503`, un plazo vencido, un fallo de red o el respaldo desactivado.
- **Fallan** con un `404` o con otra traducción, como deben.
- **Con tres `YOUVERSION_*` de marcador** en el entorno, entre ellas `YOUVERSION_TIMEOUT=abc`, LT-4 pasa igual que sin ellas (D49), porque `config.Load()` ya no las lee.

### Verificación con Docker Compose (2026-12-22)

Siempre con `-p innovasis-worker` y, para levantar servicios, con los puertos 28080 y 28081 (`!override`). No toqué el contenedor del usuario.

- **Aceptación de la tarea 67.** Usé una copia limpia, con `YOUVERSION_APP_KEY=x` sólo en estos comandos. Corrí `docker compose config` con y sin `--env-file fake.env`, y cada uno con y sin `--profile fake` (Y-D40). Los cuatro terminan con `0`, y en su salida filtrada no hay ninguna línea con `YOUVERSION_` ni `FAKE_YV_`. El servicio `api` recibe las 10 variables de §6 que fija compose: todas menos `PORT` y `GIN_MODE`.
- **`git check-ignore .env .env.example cmd/api/.env.local`**, en la copia de trabajo y sin crear ninguno, lista las tres rutas.
- **M-T-24 (act.)**, en una copia limpia con la tarea 67 hecha, con `VALOR=inventado` en `.env`, `.env.example`, `.env.local`, `cmd/api/.env` e `internal/config/.env.local`. Tras `docker build --target build` (1 min 28 s), `find /src -name ".env*" -o -name main.go` da sólo `/src/cmd/fakeprovider/main.go` y `/src/cmd/api/main.go`. Borré la imagen (Y-D38).
- **M-T-25**, en un clon limpio, con `FAKE_PROVIDER_EMPTY=true`, `--env-file fake.env` y `--profile fake`. `holy-supper` con `nvi` → `200` de `spanish-bible-api`, con la atribución de D36 y 11 versículos con las tuplas del catálogo, limpios y con el texto de marcador del falso.
  - El log del falso registra 4 peticiones a `/api/read/`, 4 a `/api/books/` y ninguna a `/get-verses/` ni a `/v1/`.
  - El de la API, una línea `provider fallback used` con `fallback=spanish-bible-api cache=off`. Su línea de arranque lleva exactamente las claves de §16.3, con `spanishBible=on`.
- **Limpieza.** Con `down -v --rmi local`, Docker queda como antes: 25 contenedores, 104 imágenes, 11 redes y 323 volúmenes. El contenedor del usuario sigue `healthy`. Borré las copias temporales.

### Desviaciones / interpretaciones

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| Y-D33 | Tarea 61: sale `topics_youversion_test.go`. | Sus ayudas que usan otros tests se quedan: `writeYV` pasa a `topics_spanish_test.go` como `writeJSON`, y `nviPath`, `syncBuffer` y `captureLog`, a `topics_integration_test.go`. | Las usan otros tests de `internal/app`. Sin ellas, el paquete no compila. |
| Y-D34 | U-CFG-1 (act.): el caso de las variables en blanco ya no lleva `YOUVERSION_*`. | Ese caso lleva ahora las 11 variables que lee `config`, también `PORT`, `BIBLE_API_TIMEOUT` y `FAVORITES_FILE`, que antes no estaban. | Es el mismo conjunto que U-CFG-10, y el README dice que una variable vacía equivale a no definida, sea cual sea. |
| Y-D35 | LT-4 (act.): la mitad `nvi`, siempre con la `attribution` de D36. | Exige que sea igual a la línea de D36, y ya no le aplica `cleanProblem`. | La igualdad ya lo garantiza: la línea fija no lleva marcado. `cleanProblem` hacía falta para la atribución de YouVersion, que podía variar. |
| Y-D36 | U-SVC-19 y U-SVC-21…U-SVC-25: respaldos de prueba de nombre neutro. U-SVC-26 no fija el nombre. | `nvi-test-b` en U-SVC-19, U-SVC-21, U-SVC-22 y como B de U-SVC-23…U-SVC-25, y `nvi-test-c` como C. El caso con respaldo de U-SVC-26 usa `spanishSource`, el respaldo real de `nvi`. | U-SVC-26 prueba el crédito de la versión, que no depende del respaldo. Con el real, el caso es el de producción. |
| Y-D37 | `TestLogRequests` (act.): una lectura de Bible API y una petición de API Biblia en español con consulta. | Además, una petición de API Biblia en español que da `404` (Juan 22). | Comprueba que el log da el estado real, y no siempre `200`. |
| Y-D38 | M-T-24 (act.), como en §13.5: `mktemp -d` y la etiqueta `rv-build`. | Una carpeta temporal de mi espacio de trabajo y la etiqueta `innovasis-worker-mt24`, borrada al terminar. | Una etiqueta propia no puede pisar una imagen del usuario con ese nombre. Los comandos son los mismos. |
| Y-D39 | Cada commit deja la suite en verde, sin red. | Las comprobaciones de cada commit corrieron en Docker con `--network none`, igual que el ensayo contra el proveedor falso, los recuentos, las mutaciones y R4. | Así, «sin red» queda garantizado, no sólo supuesto. |
| Y-D40 | Aceptación de la tarea 67: `docker compose config` con y sin `--env-file fake.env`. | También con `--profile fake` en los dos casos. | El perfil añade el servicio `fakeprovider`, que era donde estaban las `FAKE_YV_*`. |
| Y-D41 | §16.4: si algo falla por el proveedor, parar y avisar en lugar de repetir. | La mitad `rv1960` de LT-4 recibió un `429` de bolls.life en `clothing`, el último tema, y se saltó. No repetí nada ni lancé otra prueba en vivo, pero seguí con las tareas 67–69, que no usan la red. | Entendí «parar» como parar las pruebas en vivo. La mitad `rv1960` no cambia con §16, y sus otros 4 temas pasaron. LT-6 y la mitad `nvi`, que sí cambian, pasaron enteras. |
| Y-D42 | §16.2: una mutación, que `LoadFrom` lea una variable más. | Dos: leerla sin usarla (M1), y leerla y validarla (M2). | M2 es el caso de D49 (`YOUVERSION_TIMEOUT=abc` impedía arrancar) y prueba también la segunda mitad de U-CFG-10. |
| Y-D43 | §16 no pide repetir R4. | Lo repetí sin el paquete `youversion` y con `fakeprovider`, `config` y `cmd/api` en la lista de `-count=20`. | Esta ronda cambia tests de esos tres paquetes y de `topics` y `app`. |
