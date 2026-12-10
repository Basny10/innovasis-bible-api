# Revisión · Slice 1 (topics + base del proyecto)

| Campo | Valor |
|---|---|
| Revisor | Reviewer Agent |
| Commit revisado | `414a723d275c501cf67b82258a8896660dfbf6ab` (`docs: fix agent-cycle evidence wording (T-07)`, rama `main`) |
| Revisiones anteriores | `ae3e553`, sobre `4e6ae3febd339e0d2fe839dc18be7a279915f132` (`docs: README and worker notes`); re-verificaciones `18fa08b`, sobre `5d6fff6`, y `8169e48`, sobre `69b830d` |
| Fecha | 2026-12-09 (`ae3e553` y `18fa08b`: 2026-12-07) |
| Veredicto | **Aprobado** |

Sin hallazgos bloqueantes.

- **Primera revisión:** 3 hallazgos no bloqueantes (T-01, T-04, T-05) y 2 sugerencias (T-02, T-03).
- **Primera re-verificación (§5.1–§5.3):** los cinco están corregidos, con evidencia propia. La enmienda del plan `7118bd2` es coherente con `docs/challenge.md`. Apareció una sugerencia nueva, T-06: la limpieza de M-T-12 en el README dejaba un volumen anónimo.
- **Segunda re-verificación (§5.4–§5.5):** T-06 está corregido (`822e627`). La tabla «Evidencia del ciclo» de `AGENTS.md` coincidía con Git en hashes, autores y recuentos, pero su texto tenía dos inexactitudes: sugerencia T-07.
- **Tercera re-verificación (§5.6):** T-07 está corregido (`414a723`). El texto de la sección coincide con el historial.
- **Abierto:** nada. Los siete hallazgos, T-01…T-07, están corregidos.

AC1, AC3 (temas, proveedor y rutas) y AC5 (contrato, README y Docker) se cumplen. Favoritos (AC2, AC4) se revisa en [`../favorites/review.md`](../favorites/review.md).

§1–§3 conservan la primera revisión tal como se hizo; §3 añade la columna de estado, T-06 y T-07. §4 y §5 reflejan las re-verificaciones: §5.1–§5.3 sobre `5d6fff6`, §5.4–§5.5 sobre `69b830d` y §5.6 sobre `414a723`.

## 1. Revisión del plan

### 1.1 Cobertura de la especificación

| Requisito de `docs/challenge.md` | Dónde lo cubren el plan o el contrato | Valoración |
|---|---|---|
| Catálogo local de 5 temas con los ids del enunciado | plan §4.2; U-CAT-1, U-CAT-2, I-T-2 | ✅ |
| Texto de cada referencia obtenido de Bible API | plan §4 y §5.3 (cliente); contrato §2.3 | ✅ |
| Cada resultado trae libro, capítulo, versículo, texto y versión | contrato §2.3; I-T-6 | ✅ |
| Sin `version` → `rv1960`; `nvi` → mismas referencias | plan §3; I-T-3…I-T-5 | ✅ (ver §1.3.1) |
| Códigos documentados para entradas inválidas, tema inexistente, fallos y timeouts (AC3) | contrato §5 (E5, E6, E8–E11, E14–E16) y sus reglas de precedencia; I-T-7…I-T-17 | ✅ |
| URL del proveedor configurable (el DNS del proveedor está caído) | contrato §6; plan §4.10; proveedor falso en §5.6 | ✅ |
| Docker y README utilizables desde un clon limpio (AC5) | plan §5.7; M-T-10 | ✅ |

### 1.2 Puntos fuertes

- **Hallazgos sobre el proveedor (§4).** Son concretos y comprobables:
  - un versículo único llega como objeto y un rango como array;
  - los rangos son estrictos (`7-7` → `400`);
  - un `200` puede venir con el cuerpo vacío.

  Contrasté lo verificable con la documentación pública: la ruta `/api/read/<versión>/<libro>/<capítulo>/<versículo|inicio-fin>`, los rangos como array, las versiones y el host. La forma objeto del versículo único no figura en esa documentación. Aun así el riesgo está cubierto, porque el cliente acepta ambas formas.
- **Resolución de fallos.** La política todo-o-nada usa un plazo total y las precedencias son explícitas: primero E6, luego E5, luego las llamadas al proveedor. Si el plazo ya venció gana E11; si no, gana el primer error.
- **Tests.** No usan la red y cada ID se puede rastrear hasta un AC.
- **Proveedor falso con texto de marcador.** Permite demostrar AC1 y AC3 sin depender del DNS y sin usar texto bíblico con copyright.

### 1.3 Huecos, contradicciones y puntos no verificables

1. **Contradicción interna (→ T-01).** El plan dice dos cosas incompatibles:
   - §3 justifica el todo-o-nada porque una lista parcial silenciosa «rompería la garantía de AC1». El contrato §2.3 exige «exactamente las mismas referencias» y prohíbe las listas parciales.
   - §5.3 pide aceptar con sólo un `WARN` los rangos que traen menos versículos de los pedidos. U-API-3 acepta además un objeto (un solo versículo) como respuesta a un rango.

   Elegir un catálogo sin versículos que NVI omita (§4.2) baja la probabilidad del problema, pero no resuelve la contradicción.
2. **Barra final (→ T-02).** §5.5 deja `RedirectTrailingSlash` con su valor por defecto. En cambio, el contrato §1 dice que toda ruta desconocida da `404 ROUTE_NOT_FOUND` y que las respuestas son JSON. La redirección no está documentada.
3. **HEALTHCHECK (→ T-03).** §5.7 fija `http://localhost:8080/health`, pero el contrato §6 permite cambiar `PORT`.
4. **M-T-7 depende de un estado externo.** El resultado esperado (`502 network`) sólo se obtiene mientras `bible-api.deno.dev` no resuelva. Si vuelve a resolver, la prueba llamaría al proveedor real. Un host reservado que nunca resuelve, como `http://bible-api.invalid` (RFC 6761), haría la prueba determinista (ver T-05).
5. **Hueco menor, sin ID.** El contrato no dice qué hacer si el parámetro `version` se repite. La implementación usa el primer valor: `?version=nvi&version=kjv` → `200` en `nvi`. Es razonable, pero conviene documentarlo.

Revisé las desviaciones T-D1…T-D7 de [`worker-notes.md`](worker-notes.md). Todas son compatibles con el contrato y ninguna cambia el comportamiento HTTP. T-D2 (un error inesperado del proveedor se trata como `502 network`) y T-D4 (`PORT` debe estar entre 1 y 65535) son interpretaciones más seguras que el texto original.

## 2. Verificaciones ejecutadas

**Entorno:** Windows 11, Docker Desktop 29.9.2 (Compose v5.6.1), Go 1.27.4 local e imagen `golang:1.27`.

**Herramientas del revisor**, todas fuera del repo (`%TEMP%\reviewer`):

- Un verificador de caja negra escrito en Go, sólo con la librería estándar. Comprueba:
  - el estado HTTP y el `code`;
  - que el sobre de error sea estricto, sin claves extra;
  - que los campos sean exactamente los esperados;
  - el `Content-Type`, que los `id` sean UUID v4 y el formato de `createdAt`.
- Un proveedor *stub* con modos de fallo configurables.
- Scripts de mutación que se ejecutan sobre un clon temporal.

El árbol de trabajo del repo no se modificó.

### 2.1 Estático, tests y mutación

| Verificación | Comando | Resultado |
|---|---|---|
| Formato, vet y build | `gofmt -l .` · `go vet ./...` · `go build ./...` | sin salida · OK · OK |
| Módulos | `go mod verify` · `go mod tidy -diff` | OK · sin diferencias |
| Tests locales (Windows) | `go test ./...` | OK |
| Detector de carreras | `go vet ./... && go test -race -count=1 -v ./...` en `golang:1.27`, con el repo montado en sólo lectura | 136 PASS, 0 FAIL, 0 `DATA RACE` |
| Cobertura | `go test -cover ./...` en Docker | `apierr`, `app`, `bible`, `fakeprovider` 100 % · `config` 95.5 % · `bibleapi` 91.7 % · `topics` 90.6 % |
| Trazabilidad | buscar los IDs del plan en `*_test.go` | están los 44 IDs del slice: U-CFG, U-ERR, U-BIB, U-CAT, U-API, U-FAKE, U-SVC e I-T-1…I-T-17 |
| Mutación (clon temporal) | 3 mutaciones del slice: aceptar `[]` como payload válido, mapear el timeout a `502` y comparar la versión sin distinguir mayúsculas | los tests detectan 3/3 (10/10 contando las de favoritos) |
| Texto bíblico real | revisar el proveedor falso, fixtures, tests y docs | sólo hay texto de marcador (`… — texto de prueba`) |

### 2.2 AC5 · Clon limpio con Docker, siguiendo el README

```bash
git clone <repo> rv-clone && cd rv-clone
COMPOSE_PROJECT_NAME=rvac5 BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build -d
```

`COMPOSE_PROJECT_NAME` y `-d` sólo sirven para aislar la prueba de los contenedores del Worker. También probé `docker compose build --no-cache`: OK en 75 s.

| Verificación | Resultado |
|---|---|
| Contenedor `api` | `healthy`; corre como el usuario `10001` |
| Suite `topics` del verificador | 67/67. Los 5 temas, cada uno con: `200`; sin `version` igual a `?version=rv1960`; las mismas tuplas en `nvi` que en `rv1960`, con textos distintos; tantos versículos como el catálogo (5/6/5/11/6). Además, E5 con `kjv`, vacío, `NVI`, `RV1960`, `nvi%20` y `rv1995`, y E6 con su precedencia sobre E5 |
| Suite `routes` del verificador | 14/14: E14 `404 ROUTE_NOT_FOUND` y E15 `405 METHOD_NOT_ALLOWED`, con cabecera `Allow` |
| M-T-1…M-T-6 | resultado esperado según el plan |
| M-T-7 (bash, sin perfil `fake`) | `502 PROVIDER_ERROR` `reason:"network"` en 226 ms |
| M-T-8 (`FAKE_PROVIDER_FAIL_STATUS=500`) | `502` `reason:"upstream_status"`, `upstreamStatus:500` |
| M-T-9 (`FAKE_PROVIDER_DELAY=10s`) | `504 PROVIDER_TIMEOUT` a los 5.08 s, `details.timeout:"5s"` |
| Proveedor falso detenido (`docker compose stop fakeprovider`) | `502 network` a los 4.0 s. El Worker observó `504`; la diferencia depende de cuánto tarda el DNS de Docker en fallar frente al plazo de 5 s. Ambos resultados cumplen la precedencia del contrato §5 |
| Limpieza | `docker compose --profile fake down -v --rmi local` |

### 2.3 AC5 · Clon limpio con Go, siguiendo el README

Ejecuté los comandos dentro de `golang:1.27` para no abrir puertos en el firewall de Windows: `go run ./cmd/fakeprovider` y `BIBLE_API_BASE_URL=http://localhost:8081 go run ./cmd/api`. Resultado: suite `topics` 67/67 y `routes` 14/14. En Windows nativo verifiqué `go build` y `go test`, pero no arranqué los servidores.

### 2.4 Fallos del proveedor (stub propio, `BIBLE_API_TIMEOUT=2s`, tema `holy-supper`)

| Comportamiento del stub | Resultado | ¿Cumple el contrato? |
|---|---|---|
| Responde correctamente | `200`; suite `topics` 67/67 | ✅ |
| Tarda 6 s, o deja el cuerpo colgado | `504` con `details.timeout:"2s"` en ~1.97 s | E11 ✅ |
| Devuelve `500`, `404` o `503` | `502` `upstream_status` con ese `upstreamStatus` | E8 ✅ |
| Payload inválido: JSON roto, vacío, `null`, `[]`, `{}`, tipos incorrectos, `number` fuera de rango, texto en blanco, números repetidos o cuerpo > 1 MiB | `502` `invalid_payload`, sin `upstreamStatus` | E9 ✅ |
| Sólo `lucas` falla con `500` | `502` sin `verses` (todo-o-nada). `soul`, que no incluye Lucas → `200` | ✅ |
| `lucas` falla al instante y el resto se cuelga | `502` `upstream_status` en 8 ms: gana el primer error | precedencia ✅ |
| Corta la conexión, puerto cerrado o NXDOMAIN | `502 network` | E10 ✅ |
| Responde con una redirección HTTP a la ruta correcta | `200` con 11 versículos | ✅ |
| Devuelve un objeto (un solo versículo) para cada rango | **`200` con 4 de los 11 versículos** | ❌ contrato §2.3 → T-01 |
| En `nvi` omite el último versículo de cada rango | **`200`: 11 versículos en `rv1960` y 7 en `nvi`, con tuplas distintas** | ❌ contrato §2.3 → T-01 |

No apareció ningún pánico ni `INTERNAL_ERROR` en los logs.

### 2.5 Configuración, rutas, imagen y documentación del proveedor

- **Configuración inválida.** Todos estos valores terminan el proceso con código 1 y un mensaje claro, como pide el contrato §6:
  - `PORT=abc|0|70000`;
  - `BIBLE_API_TIMEOUT=0|-1s|abc|5`;
  - `BIBLE_API_BASE_URL=ftp://x|bible-api.deno.dev|http://`.

  En el proveedor falso, valores inválidos en `FAKE_PROVIDER_DELAY` o `FAKE_PROVIDER_FAIL_STATUS` también terminan con código 1.
- **Errores y rutas.** Todos los errores usan el sobre estricto con `Content-Type: application/json; charset=utf-8`. `HEAD /health` → `405`. Una barra final en la ruta devuelve `301` o `307` (T-02).
- **Imagen con otro puerto.** Con `PORT=9090`, `/health` responde en 9090, pero Docker marca el contenedor como `unhealthy` (T-03). El fallo de E16 (pánico → `500 INTERNAL_ERROR`) lo cubre el test `TestPanicIsRecoveredAsJSON`.
- **Documentación pública del proveedor.** Es coherente con el cliente. `bible-api.deno.dev` sigue sin resolver.

### 2.6 README en shells de Windows

- **PowerShell 5.1.** `docker run --rm -v "${PWD}:/src" -w /src golang:1.27 go test -race ./...` termina con exit 0 en 167 s.
- **Git Bash.** La variante bash del mismo comando falla (T-04).
- **PowerShell y M-T-7.** `$env:BIBLE_API_BASE_URL` persiste en la sesión y cambia el resultado de M-T-7 (T-05).

Los cuerpos JSON creados desde PowerShell son el hallazgo F-01 de [`../favorites/review.md`](../favorites/review.md).

## 3. Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado (§5) |
|---|---|---|---|---|
| T-01 | No bloqueante | AC1; contrato §2.3 | El cliente acepta rangos incompletos, así que `rv1960` y `nvi` pueden devolver tuplas distintas, o listas parciales, sin error. | Corregido |
| T-02 | Sugerencia | AC5; contrato §1 | Con barra final la API responde `301`/`307` con cuerpo HTML, en lugar de `404 ROUTE_NOT_FOUND` en JSON. | Corregido |
| T-03 | Sugerencia | AC5; contrato §6 | El `HEALTHCHECK` está fijo en el puerto 8080: con otro `PORT` el contenedor queda `unhealthy`. | Corregido |
| T-04 | No bloqueante | AC5 (README) | El comando del README para correr los tests con Docker falla en Git Bash para Windows. | Corregido |
| T-05 | No bloqueante | AC5 (README); AC3 (M-T-7) | En PowerShell, `$env:BIBLE_API_BASE_URL` persiste y M-T-7 deja de probar el proveedor real. | Corregido |
| T-06 | Sugerencia | AC5 (README) | Nuevo en la primera re-verificación: la limpieza de M-T-12 (`docker rm -f rv-port`) deja un volumen anónimo huérfano. | Corregido |
| T-07 | Sugerencia | Especificación, «Flujo de agentes» (evidencia del ciclo) | Nuevo en la segunda re-verificación: en `AGENTS.md`, el párrafo final de «Evidencia del ciclo» dice que las sugerencias pasaron por un ajuste del plan, y T-06 no pasó; la fila 5 omite 2 de sus 9 commits. | Corregido |

### T-01 · Se aceptan rangos incompletos: `rv1960` y `nvi` pueden devolver referencias distintas

**Severidad:** No bloqueante. Hoy AC1 se cumple en todas las ejecuciones: el proveedor falso es el único que funciona y el catálogo actual no contiene versículos que NVI omita (plan §4.2). El defecto es latente: la garantía del contrato depende de que el proveedor no omita versículos, no del servicio.

**Criterio afectado:** AC1 («con `version=nvi` devuelve las mismas referencias») y contrato §2.3 («exactamente las mismas referencias», «no se devuelve una lista parcial»). La causa es que el plan §5.3 y U-API-3 contradicen al §3. En el código, está en `internal/bibleapi/client.go`, función `Passage`: si llegan menos versículos, sólo se registra `slog.Warn("provider returned fewer verses than requested", …)`.

**Cómo reproducir:** guarde temporalmente este test como `internal/bibleapi/t01_repro_test.go` y ejecute `go test -run TestT01 -v ./internal/bibleapi`.

```go
package bibleapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/bibleapi"
)

func TestT01PartialRange(t *testing.T) {
	// Se pide 1 Corintios 11:23-26 (4 versículos); el proveedor sólo devuelve 23-25.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`[{"verse":"a","number":23},{"verse":"b","number":24},{"verse":"c","number":25}]`))
	}))
	defer srv.Close()
	vs, err := bibleapi.NewClient(srv.URL, srv.Client()).
		Passage(context.Background(), bible.NVI, "1-corintios", 11, 23, 26)
	if err == nil {
		t.Fatalf("se pidieron 4 versículos y llegaron %d sin error", len(vs))
	}
}
```

También se puede ver de caja negra. Apunte `BIBLE_API_BASE_URL` a un proveedor que en `nvi` omita el último versículo de cada rango y compare:

- `curl -s localhost:8080/api/v1/topics/holy-supper/verses`
- `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"`

**Resultado esperado:** un rango incompleto debería dar `502 PROVIDER_ERROR` con `reason:"invalid_payload"`, igual que E9 y en línea con el todo-o-nada. La alternativa es que el contrato documente la excepción. En ningún caso deberían salir dos versiones con tuplas distintas.

**Resultado obtenido:**

- **Test:** falla con `se pidieron 4 versículos y llegaron 3 sin error`, y sólo queda un `WARN` en el log. Si el proveedor responde al rango 23-26 con un objeto, el cliente devuelve 1 versículo sin error.
- **Caja negra:** las dos peticiones dan `200`, pero `rv1960` trae 11 versículos y `nvi` sólo 7, con tuplas distintas. Si el proveedor devuelve un objeto por rango, la respuesta es `200` con 4 de los 11 versículos.

**Corrección sugerida:** hay dos opciones.

- En `Passage`, tratar `len(verses) != to-from+1` como `invalid_payload`, y ajustar en un commit `plan:` el plan §5.3 y U-API-3. Es la opción coherente con el propio argumento del plan §3.
- Si se prefiere tolerar omisiones del proveedor, documentar la excepción en el contrato §2.3.

### T-02 · Con barra final, la API responde `301`/`307` con HTML en lugar de `404 ROUTE_NOT_FOUND`

**Severidad:** Sugerencia. El plan §5.5 lo permite expresamente, los clientes que siguen redirecciones reciben la respuesta correcta y ningún AC se ve afectado. Aun así, el contrato y la implementación no dicen lo mismo.

**Criterio afectado:** contrato §1 (formato JSON; una ruta desconocida da `404 ROUTE_NOT_FOUND`). AC5.

**Cómo reproducir** (con la demo en marcha):

```bash
curl -si localhost:8080/api/v1/topics/
curl -si localhost:8080/api/v1/topics/soul/verses/
curl -si -X POST localhost:8080/api/v1/favorites/ -d '{"type":"topic","topicId":"soul"}'
```

**Resultado esperado:** `404` `ROUTE_NOT_FOUND` con el sobre JSON, o bien una redirección documentada en el contrato.

**Resultado obtenido:**

- `GET` → `301 Moved Permanently` con:
  - `Content-Type: text/html; charset=utf-8`;
  - `Location: /api/v1/topics`;
  - cuerpo `<a href="/api/v1/topics">Moved Permanently</a>.`
- `POST` → `307` con `Location: /api/v1/favorites`.
- `DELETE /api/v1/favorites/`, en cambio, → `404 ROUTE_NOT_FOUND`.

**Corrección sugerida:** decidir una de dos opciones y alinear contrato e implementación: poner `RedirectTrailingSlash = false` en el router (respondería `404` en JSON), o documentar la redirección en el contrato §1.

### T-03 · El `HEALTHCHECK` está fijo en 8080: con otro `PORT` el contenedor queda `unhealthy`

**Severidad:** Sugerencia. Compose y la imagen usan 8080 por defecto, y la API sigue respondiendo en el puerto configurado. Sólo cambia el estado de salud, que importa si un orquestador actúa sobre él.

**Criterio afectado:** contrato §6 (`PORT` es configurable) frente al plan §5.7 y el `Dockerfile` (`CMD wget -qO- http://localhost:8080/health || exit 1`). AC5.

**Cómo reproducir:**

```bash
docker build --target api -t rv-api .
docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api
sleep 40; curl -s localhost:9090/health
docker inspect --format '{{.State.Health.Status}}' rv-port
docker rm -f -v rv-port && docker rmi rv-api
```

**Resultado esperado:** `healthy`.

**Resultado obtenido:** `/health` → `200 {"status":"ok"}` en el puerto 9090, pero el estado es `unhealthy`. El log del healthcheck muestra `wget: can't connect … Connection refused`.

**Corrección sugerida:** `CMD wget -qO- "http://localhost:${PORT:-8080}/health" || exit 1`. El `CMD` ya usa la forma *shell*, que expande las variables al ejecutarse.

### T-04 · README, «Pruebas automáticas»: el `docker run` de bash falla en Git Bash para Windows

**Severidad:** No bloqueante. La variante de PowerShell funciona (exit 0) y `go test ./...` en local también. Pero el comando documentado falla en un shell que el propio README tiene en cuenta: incluye la nota de `MSYS_NO_PATHCONV=1`, aunque sólo para `docker compose exec`.

**Criterio afectado:** AC5 («el README permite ejecutar el proyecto desde un clon limpio»).

**Cómo reproducir** (Git Bash, desde la raíz del clon):

```bash
docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -race ./...
```

**Resultado esperado:** los tests se ejecutan, como en Linux/macOS o con la variante de PowerShell.

**Resultado obtenido:** `docker: Error response from daemon: the working directory 'C:/Program Files/Git/src' is invalid, it needs to be an absolute path` (exit 125). Git Bash (MSYS) traduce las rutas del comando y, como efecto secundario, Docker crea un directorio vacío `<carpeta-del-clon>;C` junto al clon.

**Corrección sugerida:** añadir una variante para Git Bash:

```bash
MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)":/src -w /src golang:1.27 go test -race ./...
```

Verifiqué que esta forma monta bien el clon: `… golang:1.27 ls go.mod` → `go.mod`.

### T-05 · PowerShell: `$env:BIBLE_API_BASE_URL` persiste y M-T-7 deja de probar el proveedor real

**Severidad:** No bloqueante. El código es correcto: con bash, M-T-7 da `502 network` en 226 ms. El problema es la secuencia que el README documenta para PowerShell.

**Criterio afectado:** AC5 (README) y AC3 (M-T-7 documenta `502 PROVIDER_ERROR` con `reason:"network"`).

**Cómo reproducir** (PowerShell, desde la raíz del clon; añado `-d` para poder seguir en la misma consola):

```powershell
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"   # bloque PowerShell del README
docker compose --profile fake up --build -d
docker compose up --build -d                            # M-T-7: "sin perfil fake"
docker compose config | Select-String BIBLE_API_BASE_URL
curl.exe -i localhost:8080/api/v1/topics/soul/verses
```

**Resultado esperado:** la API usa el proveedor por defecto (`https://bible-api.deno.dev`) y responde `502 PROVIDER_ERROR` con `reason:"network"`.

**Resultado obtenido:**

- `docker compose config`, aun sin el perfil, resuelve `BIBLE_API_BASE_URL: http://fakeprovider:8081`, y el contenedor `fakeprovider` sigue en marcha.
- En mi ejecución, hecha en la misma sesión después de M-T-8, la respuesta fue `502` con `reason:"upstream_status"` y `upstreamStatus:500`. En general, el resultado depende de en qué estado quedó el proveedor falso; la petición nunca llega al proveedor real.
- Tras `Remove-Item Env:BIBLE_API_BASE_URL`, `docker compose config` vuelve a resolver `https://bible-api.deno.dev`.

**Corrección sugerida:** cualquiera de estas dos opciones:

- En el README, indicar que hay que ejecutar `Remove-Item Env:BIBLE_API_BASE_URL` (y `Remove-Item Env:FAKE_PROVIDER_*` si se usaron) antes de M-T-7 y de las «Otras variantes».
- Hacer M-T-7 determinista con un host reservado que nunca resuelve: `BIBLE_API_BASE_URL=http://bible-api.invalid` (RFC 6761).

### T-06 · README M-T-12: la limpieza `docker rm -f rv-port` deja un volumen anónimo huérfano

Hallazgo nuevo de la re-verificación. Lo introduce `7c3a226`, la fila M-T-12 del README.

**Severidad:** Sugerencia. No afecta a la API ni a ningún AC: M-T-12 da el resultado esperado (`healthy` y `{"status":"ok"}`). Sólo deja un recurso de Docker sin usar en el equipo de quien sigue la guía.

**Criterio afectado:** AC5 (README).

**Cómo reproducir** (Git Bash, desde la raíz del clon, con los comandos de la fila M-T-12):

```bash
docker volume ls -q -f dangling=true > antes.txt
docker build --target api -t rv-api .
docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api
docker inspect --format '{{range .Mounts}}{{.Type}} {{.Name}} -> {{.Destination}}{{end}}' rv-port
docker rm -f rv-port
docker rmi rv-api
docker volume ls -q -f dangling=true > despues.txt
diff antes.txt despues.txt
```

**Resultado esperado:** la limpieza que indica la fila no deja ningún recurso de la prueba.

**Resultado obtenido:**

- El `VOLUME /data` de la imagen crea un volumen anónimo, montado en `/data` del contenedor.
- `docker rm -f` sin `-v` no lo borra. El `diff` muestra un volumen nuevo, `1dde61ce…`, con la etiqueta `com.docker.volume.anonymous`.
- Lo borré con `docker volume rm`.

**Corrección sugerida:** en la fila M-T-12, `docker rm -f -v rv-port` (la forma que usa la reproducción de T-03).

### T-07 · `AGENTS.md`, «Evidencia del ciclo»: el párrafo final describe un ciclo que T-06 no siguió

Hallazgo nuevo de la segunda re-verificación (§5.5). Lo introduce `69b830d`.

**Severidad:** Sugerencia. Es una inexactitud de hecho, pero sólo en el texto que resume el historial. Las filas de la tabla coinciden con Git (hashes, autores y los recuentos 18 y 9), y el historial, que es la evidencia que pide la especificación, está completo. No afecta a ningún AC.

**Criterio afectado:** `docs/challenge.md`, «Flujo de agentes»: «El historial de Git conserva evidencia del ciclo». `AGENTS.md` es la guía para leer esa evidencia.

**Cómo reproducir** (desde la raíz del repo):

```bash
git log --format='%h %an: %s' 18fa08b..69b830d   # después de 18fa08b no hay ningún commit plan:
grep -n 'M-T-12 |' docs/topics/plan.md            # §7.3: limpiar con `docker rm -f rv-port`
grep -n 'T-04 y T-05' docs/topics/plan.md         # §9: «sin cambios de plan»
git log --format='%h %s' 76b393e^..5d6fff6        # fila 5: 9 commits, 7 fix: y 2 docs:
```

**Resultado esperado:** el texto de la sección dice lo mismo que el historial.

**Resultado obtenido:**

1. **Párrafo final.** Dice que los hallazgos no bloqueantes y las sugerencias «pasaron por el mismo ciclo (revisión → ajuste del plan → `fix:` → re-verificación)». T-06 no pasó por el plan:
   - después de `18fa08b` sólo están `822e627` (Worker) y `69b830d` (orquestador);
   - la M-T-12 del plan sigue diciendo `docker rm -f rv-port`, como anotó el propio Worker;
   - las filas 7 y 8 de la tabla tampoco tienen un paso de plan, así que la tabla y el párrafo no dicen lo mismo.

   T-04 y T-05 pasaron por el paso del plan sólo como la decisión de no cambiarlo (§9: «los corrige el Worker sin cambios de plan»).
2. **Fila 5.** «Un commit `fix:` por hallazgo, citando su ID» describe 7 de los 9 commits del rango. Los otros dos son `docs:` sin ID: `09e6964` (nota de `curl` en Git Bash) y `5d6fff6` (notas del Worker). Relacionado: la tabla de identidades no incluye `docs:` entre los prefijos del Worker, que lo usó en `4e6ae3f`, `09e6964` y `5d6fff6`.

**Corrección sugerida** (orquestador, en `AGENTS.md`):

- Párrafo final: decir que T-01…T-03, F-01 y F-02 pasaron por el ajuste del plan (`7118bd2`), y que T-04, T-05 y T-06, que sólo tocaban el README, se corrigieron sin cambiar el plan (para T-04 y T-05 lo decidió el §9 de `7118bd2`). Otra salida para T-06 es que el Planner alinee la M-T-12 del plan en un commit `plan:` y que la tabla lo añada como fila.
- Fila 5: «7 `fix:`, uno por hallazgo y con su ID, y 2 `docs:` (`09e6964`, `5d6fff6`)».
- Tabla de identidades: añadir `docs:` a los prefijos del Worker.

## 4. Matriz de aceptación

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ | Suite `topics` 67/67 en `5d6fff6`, en el clon limpio con el proveedor falso y con el stub en tres formas de rango exacto (§5): 5 temas con al menos un versículo (5/6/5/11/6); sin `version` se usa `rv1960`; `nvi` devuelve tuplas idénticas con texto `[nvi]`. Con T-01 corregido, «las mismas referencias» es una garantía: un rango inexacto en cualquiera de las dos versiones da `502` y nunca hay dos `200` con tuplas distintas. |
| AC2 | ✅ | Ver [`../favorites/review.md`](../favorites/review.md) §4. |
| AC3 | ✅ | De caja negra: E5, y E6 con su precedencia sobre E5; E8 (`500`/`404`/`503`); E9 (10 payloads inválidos y, desde T-01, 6 formas de rango inexacto); E10 (conexión cortada, puerto cerrado, NXDOMAIN y el DNS real); E11 (con 2 s y con 5 s, con `details.timeout`); E14 (desde T-02 incluye 17 variantes con barra final o mayúsculas, sin redirección) y E15. E16 lo cubren `TestPanicIsRecoveredAsJSON` y la inspección del *recovery*. También verifiqué el todo-o-nada y la regla del primer error. La parte de favoritos está en la otra revisión. |
| AC4 | ✅ | Ver [`../favorites/review.md`](../favorites/review.md) §4. |
| AC5 | ✅ | La implementación coincide con el contrato §1 (sin redirecciones), §2.1–2.3 (rango exacto), §5 y §6 (`HEALTHCHECK` en el `PORT` configurado). Desde un clon limpio, siguiendo el README, funcionan el camino Docker y los comandos de Git Bash y PowerShell que antes fallaban (T-04, T-05), y la limpieza de M-T-12 ya no deja volúmenes (T-06, §5.4). T-07, sobre el texto de `AGENTS.md`, no afectaba a AC5 y está corregido (§5.6). |

## 5. Re-verificación

Esta sección cubre lo que cambió desde la primera revisión:

- la enmienda del plan `7118bd2`;
- las correcciones `76b393e`…`5d6fff6`: un commit `fix:` por hallazgo, la nota del README sobre `curl` en Git Bash y las notas del Worker;
- en la segunda re-verificación, sobre `69b830d`: la corrección de T-06 (`822e627`, §5.4) y la sección «Evidencia del ciclo» de `AGENTS.md` (`69b830d`, §5.5);
- en la tercera, sobre `414a723`: la corrección de T-07 (§5.6). Es sólo de documentación y no necesitó Docker.

`822e627`, `69b830d` y `414a723` sólo cambian el README, las notas del Worker y `AGENTS.md`. El código, los tests, el `Dockerfile`, el contrato y los planes son los de `5d6fff6`, así que §4 y las regresiones de §5.3 siguen valiendo.

Usé el mismo entorno que en §2. Las herramientas son las mismas, actualizadas al contrato nuevo y siempre fuera del repo:

- **Verificador:** suites nuevas para T-02, el BOM (F-01), E17 (F-02), la propiedad I-F-22 y los favoritos antiguos fuera del catálogo.
- **Stub, rangos inexactos:** modos nuevos `missfirst`, `gap`, `extra` y `dupin`.
- **Stub, rangos exactos válidos:** modos nuevos `arr1` y `unordered`.

Aparte de los dos `review.md`, no modifiqué el árbol de trabajo del repo.

### 5.1 Enmienda del plan (`7118bd2`)

Es coherente con `docs/challenge.md` y cierra los puntos 1–3 de §1.3.

- **T-01.** Contrato §2.3 y E9; plan §5.3; U-API-3 reescrito, U-API-9, I-T-18 e I-T-19.
  - El rango exacto, junto con el todo-o-nada, hace que «las mismas referencias» de AC1 sea una garantía del servicio, no una suposición sobre el proveedor.
  - Desaparece la contradicción entre el plan §3 y el §5.3.
- **T-02.** Contrato §1 (fila «Redirecciones») y E14; plan §5.5; I-T-20 y M-T-11.
- **T-03.** Contrato §6; plan §5.7; M-T-12.
- **Riesgo residual, no verificable.**
  - Si con el proveedor real una versión omite un versículo del catálogo, ese tema responde `502` en esa versión, no una lista parcial. Es lo que se busca: nunca dos versiones con tuplas distintas.
  - El plan §4.2 lo mitiga eligiendo pasajes sin variantes textuales.
  - No pude contrastarlo: `bible-api.deno.dev` sigue sin resolver.
- **Desviaciones T-C1…T-C4** de [`worker-notes.md`](worker-notes.md). Sólo cambian el reparto de commits y las pruebas; el comportamiento es el mismo.

### 5.2 Estado por hallazgo

| ID | Estado | Commits |
|---|---|---|
| T-01 | **Corregido** | `7118bd2` (plan y contrato), `76b393e` |
| T-02 | **Corregido** | `7118bd2`, `9a2a89f` |
| T-03 | **Corregido** | `7118bd2`, `7c3a226` |
| T-04 | **Corregido** | `5a3767f` |
| T-05 | **Corregido** | `199f8e2` |
| T-06 | **Corregido** (segunda re-verificación, §5.4) | introducido en `7c3a226`; corregido en `822e627` |
| T-07 | **Corregido** (tercera re-verificación, §5.6) | introducido en `69b830d`; corregido en `414a723` |

#### T-01 · Corregido

**Cómo lo verifiqué:**

- **Reproducción de §3.** Ejecuté `go test -count=1 -run TestT01 -v ./internal/bibleapi`. El test ya está en el repo, como `t01_repro_test.go`, y además exige `invalid_payload`.
- **Caja negra.** Usé el stub con la imagen `api` del clon limpio (`BIBLE_API_BASE_URL=http://rv-stub:9000/m/<modo>`): 5 temas × 2 versiones por modo.

**Resultado:**

- **Test:** PASS.
- **Rangos inexactos** → `502 PROVIDER_ERROR` `invalid_payload` en las 50 peticiones, en 8–46 ms. Los modos probados:
  - `single`: un objeto para cada rango;
  - `missfirst`: falta el primer versículo;
  - `gap`: falta uno intermedio;
  - `extra`: sobra `to+1`, también en las referencias de un solo versículo;
  - `dupin`: el último versículo repetido.
- **`omitnvi`:**
  - `nvi` → `502` en los 5 temas;
  - `rv1960` → `200` con el total del catálogo (11 en `holy-supper`). Antes daba `200` con 7.
- **Formas exactas válidas** → suite `topics` 67/67 en cada una, con los versículos en el orden del catálogo:
  - `ok`: un objeto para las referencias de un versículo;
  - `arr1`: un array de un elemento;
  - `unordered`: el rango completo en orden inverso.
- **Regresión del resto de modos del stub:**
  - E8 con `500`, `404` y `503`;
  - E9 con 10 payloads;
  - E10 con la conexión cortada;
  - E11: `504` a 5.11 s con `slow`, `hangbody` y `mixed`;
  - todo-o-nada (`partial`);
  - la redirección del proveedor sigue dando `200`.

  En total: 136 invocaciones del verificador, 396 comprobaciones, 0 fallos.

#### T-02 · Corregido

**Cómo lo verifiqué:** las tres peticiones de §3, más las variantes del contrato §1, con la suite `routes` contra el clon limpio.

**Resultado:** 52/52.

- Estas rutas → `404 ROUTE_NOT_FOUND`, con el sobre JSON, `Content-Type: application/json; charset=utf-8` y sin `Location`:
  - `GET /api/v1/topics/`;
  - `GET /api/v1/topics/soul/verses/`, también con `?version=nvi`;
  - `GET /health/`, `/API/v1/topics`, `/api/v1/Topics`, `/Health`, `/api//v1/topics`, `/api/v1/topics/../topics` y `/api/v1/./topics`;
  - `GET`, `POST`, `DELETE`, `PUT` y `PATCH /api/v1/favorites/`;
  - `DELETE /api/v1/favorites/abc/` y `POST /API/V1/FAVORITES`.
- Los `POST` no crean nada.
- `HEAD /api/v1/topics/` → `404` sin `Location`.
- `/api/v1/topics/SOUL/verses` → `404 TOPIC_NOT_FOUND` con `details.topicId:"SOUL"`.
- Los 14 casos E14/E15 de la primera revisión no cambian. `HEAD /health` sigue en `405`.

#### T-03 · Corregido

**Cómo lo verifiqué:** la fila M-T-12 del README tal cual, desde el clon limpio en Git Bash:

- `docker build --target api -t rv-api .`
- `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api`
- `docker inspect --format '{{.State.Health.Status}}' rv-port`
- `curl -s localhost:9090/health`

**Resultado:**

- `healthy` a los 3.8 s. La última sonda termina con código 0 y `{"status":"ok"}`.
- `curl` → `{"status":"ok"}`.
- Con el `PORT` por defecto (Compose), `api` también queda `healthy`.
- La limpieza de esa fila dejaba un volumen anónimo: es T-06, corregido en §5.4.

#### T-04 · Corregido

**Cómo lo verifiqué:** desde el clon limpio, con los comandos del README.

| Shell | Comando | Resultado |
|---|---|---|
| Git Bash | `MSYS_NO_PATHCONV=1 docker run --rm -v "$(pwd -W)":/src -w /src golang:1.27 go test -race ./...` | exit 0 en 191 s; 8 paquetes `ok`. No aparece el directorio `<clon>;C` y `git status` sigue vacío. |
| PowerShell 5.1 (`powershell.exe -NoProfile`) | `docker run --rm -v "${PWD}:/src" -w /src golang:1.27 go test -race ./...` | exit 0 en 103 s; 8 paquetes `ok`; `git status` vacío. |

#### T-05 · Corregido

**Cómo lo verifiqué:** toda la secuencia en una sola sesión `powershell.exe -NoProfile` (PowerShell 5.1), desde el clon limpio. Añadí `-d` a los `up`, como en §3.

| Paso | Comandos | Resultado |
|---|---|---|
| Demo | bloque PowerShell del README | `200` |
| M-T-8 | `docker compose --profile fake down`; `Remove-Item Env:…`; `$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FAKE_PROVIDER_FAIL_STATUS = "500"`; `up` | `502` `upstream_status`, `upstreamStatus:500` |
| Quitar las variables | `Remove-Item Env:BIBLE_API_BASE_URL, Env:FAKE_PROVIDER_FAIL_STATUS` | `docker compose config` resuelve `https://bible-api.deno.dev` |
| M-T-9 | lo mismo con `FAKE_PROVIDER_DELAY = "10s"` | `504` a los 5.17 s |
| M-T-7, según su fila | `docker compose --profile fake down`; `Remove-Item … -ErrorAction SilentlyContinue`; `docker compose up --build -d` | sólo `api` en marcha; `502 PROVIDER_ERROR` `reason:"network"` en 0.17 s; `GET /api/v1/favorites` → `200` |

**Resultado:** al terminar no queda ninguna variable `BIBLE_API_*` ni `FAKE_PROVIDER_*`. En la primera revisión, este mismo orden (M-T-7 después de M-T-8) acababa en el proveedor falso.

### 5.3 Regresiones

| Verificación | Resultado |
|---|---|
| `gofmt -l .` · `go vet ./...` · `go build ./...` · `go mod verify` · `go mod tidy -diff` | sin salida · OK · OK · OK · sin diferencias |
| `go vet ./... && go test -race -count=1 -v ./...` en `golang:1.27` (descargada de nuevo), con el repo en sólo lectura | 170 PASS, 0 FAIL, 0 SKIP, 0 `DATA RACE` (136 en la primera revisión) |
| `go test -cover ./...` | `apierr`, `app`, `bible` y `fakeprovider` 100 % · `favorites` 97.4 % · `config` 95.5 % · `bibleapi` 91.7 % · `topics` 91.0 % |
| Trazabilidad | Los 99 IDs de los dos planes aparecen en `*_test.go`. Del slice: U-API-3 (reescrito), U-API-9, U-CAT-4 e I-T-18…I-T-20. |
| Mutación (clon temporal, `go test ./...` en `golang:1.27`) | Los tests detectan 14 de 14 mutaciones de las correcciones. Las 3 del slice: quitar la comprobación de cantidad de T-01 (fallan, entre otras, `TestIntegrationObjectForEveryRange` y `TestIntegrationVersionsNeverDiverge`), `RedirectTrailingSlash = true` y `RedirectFixedPath = true` (fallan `TestIntegrationNoRedirects` y `TestFavIntegrationNoTrailingSlashRedirect`). Las 11 de F-01/F-02 están en [`../favorites/review.md`](../favorites/review.md) §5. |
| Clon limpio, camino Docker del README | Ver el detalle debajo de la tabla. |
| Nota nueva del README sobre `curl` en Git Bash (`09e6964`) | Es exacta; ver [`../favorites/review.md`](../favorites/review.md) §5. |

**Detalle del camino Docker desde el clon limpio:**

- **Comando:** `BIBLE_API_BASE_URL=http://fakeprovider:8081 docker compose --profile fake up --build -d`. Añadí `-p rvre` sólo para aislar la prueba.
- **Contenedor:** `api` queda `healthy`.
- **Suites del verificador:**
  - `topics` 67/67;
  - `routes` 52/52;
  - `favorites` 158/158;
  - `bom` 40/40;
  - `e17` 63/63;
  - `property` 5/5;
  - `concurrency` 7/7, dos veces.
- **Persistencia:** el listado es idéntico tras `restart api` y tras `down`/`up`.
- **M-F-9:** `500`, y `201` al restaurar los permisos.
- **M-T-7, M-T-8 y M-T-9:** en T-05.
- **Limpieza:** `down -v --rmi local`.

### 5.4 T-06 · Corregido (`822e627`)

**Cambio:** la fila M-T-12 del README limpia con `docker rm -fv rv-port` y después `docker rmi rv-api`. Su resultado esperado añade «tras la limpieza no queda ningún volumen nuevo». Es el único `docker run` del README que arranca la imagen de la API: los de los tests usan `golang:1.27` con `--rm`.

**Cómo lo verifiqué:** la fila M-T-12 tal cual, desde un clon limpio de `69b830d` en Git Bash. Antes y después tomé una instantánea de `docker volume ls -q -f dangling=true`, `docker volume ls -q`, `docker images -q`, `docker ps -aq` y `docker network ls -q`.

**Resultado:**

- `healthy` a los 5 s; `curl -s localhost:9090/health` → `{"status":"ok"}`.
- `/data` estaba montado en el volumen anónimo `50416c4ab2eb…`, con la etiqueta `com.docker.volume.anonymous`. Tras `docker rm -fv rv-port` ya no existe.
- `docker rmi rv-api` borra la imagen.
- Volúmenes huérfanos: 301 antes y 301 después; en total, 322 y 322. Las cinco listas son idénticas antes y después: no queda ningún volumen, imagen, contenedor ni red de la prueba.
- Coincide con lo que anotó el Worker en [`worker-notes.md`](worker-notes.md): `healthy` a los 5 s y 301/301.

**Diferencia entre el plan y el README.** La M-T-12 del plan (§7.3) sigue diciendo «limpiar con `docker rm -f rv-port`». El Worker no puede editar planes y lo anotó como desviación en [`worker-notes.md`](worker-notes.md). La considero aceptable:

- sólo cambia la limpieza de una prueba manual; los pasos y el resultado esperado (`healthy` y `{"status":"ok"}`) son los mismos;
- el README, que es lo que sigue quien ejecuta la prueba, es el correcto;
- el contrato no cambia, así que AC5 («contrato, implementación y revisión coinciden») no se ve afectado;
- es el mismo trato que di a las desviaciones T-D1…T-D7 y T-C1…T-C4.

Si se quiere que el plan diga lo mismo, basta un commit `plan:` que alinee su M-T-12. No lo exijo. T-07 se resolvió por la otra vía: la fila 7 de `AGENTS.md` dice ahora que T-06 no cambió el plan (§5.6).

### 5.5 Evidencia del ciclo en `AGENTS.md` (`69b830d`)

**Cómo lo verifiqué:** cada fila contra `git log`, `git rev-list --count`, `git show --stat` y el contenido de cada commit.

| # | Commits en la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 0 | `3ea5606` | Project Setup. Añade `.gitignore`, `AGENTS.md` y `docs/challenge.md`. | ✅ |
| 1 | `f6ffa32` | Planner. Añade el contrato y los dos planes. Ese árbol no tiene ningún `.go`, y el commit es anterior a `db1dcf2`. | ✅ |
| 2 | `db1dcf2`…`4e6ae3f` (18) | 18 commits, todos del Worker: código por slice, tests, Docker, README y notas. | ✅ |
| 3 | `ae3e553` | Reviewer. Los dos `review.md`: *Aprobado con observaciones*, sin bloqueantes; T-01…T-05, F-01 y F-02. | ✅ |
| 4 | `7118bd2` | Planner. Cambia el contrato y los dos planes; ambos tienen §9. | ✅ |
| 5 | `76b393e`…`5d6fff6` (9) | 9 commits, todos del Worker: 7 `fix:`, uno por hallazgo y con su ID, y 2 `docs:` sin ID (`09e6964`, `5d6fff6`). | ⚠️ la descripción cubre 7 de 9 (T-07) |
| 6 | `18fa08b` | Reviewer. §5 de los dos `review.md`: los 7 hallazgos corregidos y la sugerencia nueva T-06. | ✅ |
| 7 | `822e627` | Worker. `fix(readme): … (T-06)`: la fila M-T-12 del README y las notas del Worker. | ✅ |
| 8 | «último commit `review:`» | Era `8169e48` (`review: re-verify T-06 and agent-cycle evidence`). En `414a723` pasa a ser la fila 9. | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de `8169e48` había 34 commits, sin merges: Worker 28, Planner 2, Reviewer 2 y Project Setup 2. En todos coinciden autor y committer, y los correos son los de la tabla de identidades. Las filas 0–7 cubren 33. El que falta es `69b830d`, el que añade la sección, y la tabla de identidades lo atribuye al orquestador.
- **Orquestador.** Sus dos commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`. Cuadra con «no editó código, planes, README ni revisiones».
- **Herramienta.** 33 de los 34 commits llevan `Co-Authored-By: Claude Opus 5.5`. Falta en `3ea5606`, el arranque.
- **Párrafo final.** Las dos primeras frases son exactas: `docs/challenge.md` («Flujo de agentes») sólo exige el ciclo ante un incumplimiento bloqueante, y ninguna revisión tuvo bloqueantes. La tercera no lo era para T-06: es T-07.
- **Comandos de inspección.** Funcionan en una terminal. Sin terminal (por ejemplo, desde un script), `git shortlog -sn` sin revisión lee de la entrada estándar y no imprime nada; `git shortlog -sn HEAD` funciona en los dos casos.

**Resultado:** los hashes, los autores, los recuentos (18 y 9) y el orden de las filas coinciden con Git. El texto tenía dos inexactitudes, el párrafo final y la descripción de la fila 5, recogidas en T-07 (sugerencia, corregida en §5.6).

### 5.6 T-07 · Corregido (`414a723`)

**Cambio:** `414a723` (orquestador, sólo `AGENTS.md`) reescribe la fila 5, amplía la fila 7, añade las filas 8–11 y rehace el párrafo final. Las filas 0–4 y 6, la introducción y los comandos de inspección no cambian.

**Cómo lo verifiqué:** cada fila y el párrafo final contra `git log`, `git show --name-only` y `git rev-list --count`, como en §5.5.

| Parte | Lo que dice ahora | Lo que muestra Git | Resultado |
|---|---|---|---|
| Fila 5 | 7 `fix:` con su ID y 2 `docs:` | `76b393e`, `9a2a89f`, `7c3a226`, `3a1aa62`, `c77f5de`, `5a3767f` y `199f8e2` citan T-01, T-02, T-03, F-01, F-02, T-04 y T-05. `09e6964` es el aviso sobre `curl` (README) y `5d6fff6` toca las dos `worker-notes.md`. | ✅ |
| Fila 7 | Sin cambio de plan; la diferencia queda en `docs/topics/worker-notes.md` | No hay commits del Planner después de `7118bd2`. `822e627` toca el README y `docs/topics/worker-notes.md`, que anota la diferencia. | ✅ |
| Fila 8 | `69b830d`, orquestador: esta sección | Project Setup; sólo `AGENTS.md`. Además de la sección, añade la fila del orquestador a la tabla de identidades. | ✅ |
| Fila 9 | `8169e48`, Reviewer: T-06 corregido y T-07 nueva | Reviewer Agent; sólo este archivo, con ese contenido. | ✅ |
| Fila 10 | commit `docs: … (T-07)`, orquestador | `414a723`, Project Setup: `docs: fix agent-cycle evidence wording (T-07)`; sólo `AGENTS.md`. | ✅ |
| Fila 11 | «último commit `review:`»: §5 de este archivo | Es este commit, `review: re-verify T-07`. | ✅ |
| Párrafo final | Sin bloqueantes; todo se corrigió y se re-verificó. T-01, T-02, T-03, F-01 y F-02 pasaron antes por el Planner (`7118bd2`); T-04…T-07, sólo de documentación, fueron directo al commit de corrección. | Ninguna revisión tuvo bloqueantes. `7118bd2` precede a las cinco correcciones de diseño o de contrato. `5a3767f` y `199f8e2` sólo tocan el README; `822e627`, el README y las notas del Worker; `414a723`, `AGENTS.md`. Con este commit, los 9 hallazgos (T-01…T-07, F-01, F-02) quedan re-verificados. | ✅ |

**Fuera de las filas:**

- **Totales.** Las filas 0–10 cubren los 36 commits del historial, sin huecos ni merges; la 11 es este commit. Autores: Worker 28, Project Setup 3, Reviewer 3 y Planner 2.
- **Orquestador.** Sus tres commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`, así que la introducción («no editó código, planes, README ni revisiones») sigue siendo cierta.
- **Tabla de identidades.** No se aplicó la tercera corrección sugerida en T-07: el Worker sigue sin `docs:` entre sus prefijos. Esa tabla está fuera de la sección de evidencia y la fila 5 ya explica esos commits, así que no la mantengo abierta.

**Resultado:** **Corregido.** El texto de la sección coincide con el historial.

### 5.7 Veredicto

**Aprobado.**

- T-01…T-07 están corregidos, con evidencia propia.
- La diferencia entre la M-T-12 del plan y la del README está documentada y es aceptable (§5.4). La fila 7 de `AGENTS.md` también la recoge.
- No queda ningún hallazgo abierto y no hay hallazgos bloqueantes.
