# Revisión · Slice 1 (topics + base del proyecto)

| Campo | Valor |
|---|---|
| Revisor | Reviewer Agent |
| Commit revisado | `4e6ae3febd339e0d2fe839dc18be7a279915f132` (`docs: README and worker notes`, rama `main`) |
| Fecha | 2026-12-07 |
| Veredicto | **Aprobado con observaciones** |

Sin hallazgos bloqueantes. AC1, AC3 (temas, proveedor y rutas) y AC5 (contrato, README y Docker) se cumplen con evidencia propia. Hay 3 hallazgos no bloqueantes (T-01, T-04, T-05) y 2 sugerencias (T-02, T-03). Favoritos (AC2, AC4) se revisa en [`../favorites/review.md`](../favorites/review.md).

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

| ID | Severidad | Criterio afectado | Resumen |
|---|---|---|---|
| T-01 | No bloqueante | AC1; contrato §2.3 | El cliente acepta rangos incompletos, así que `rv1960` y `nvi` pueden devolver tuplas distintas, o listas parciales, sin error. |
| T-02 | Sugerencia | AC5; contrato §1 | Con barra final la API responde `301`/`307` con cuerpo HTML, en lugar de `404 ROUTE_NOT_FOUND` en JSON. |
| T-03 | Sugerencia | AC5; contrato §6 | El `HEALTHCHECK` está fijo en el puerto 8080: con otro `PORT` el contenedor queda `unhealthy`. |
| T-04 | No bloqueante | AC5 (README) | El comando del README para correr los tests con Docker falla en Git Bash para Windows. |
| T-05 | No bloqueante | AC5 (README); AC3 (M-T-7) | En PowerShell, `$env:BIBLE_API_BASE_URL` persiste y M-T-7 deja de probar el proveedor real. |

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

## 4. Matriz de aceptación

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ | Suite `topics` 67/67, tanto con Docker como con Go: 5 temas con al menos un versículo (5/6/5/11/6); sin `version` se usa `rv1960`; `nvi` devuelve tuplas idénticas con texto `[nvi]`. I-T-2…I-T-6 en verde. T-01 queda como observación de un defecto latente. |
| AC2 | ✅ | Ver [`../favorites/review.md`](../favorites/review.md) §4. |
| AC3 | ✅ | De caja negra: E5, y E6 con su precedencia sobre E5; E8 (`500`/`404`/`503`); E9 (10 payloads inválidos); E10 (conexión cortada, puerto cerrado, NXDOMAIN y el DNS real); E11 (con 2 s y con 5 s, con `details.timeout`); E14 y E15. E16 lo cubren `TestPanicIsRecoveredAsJSON` y la inspección del *recovery*. También verifiqué el todo-o-nada y la regla del primer error. La parte de favoritos está en la otra revisión. |
| AC4 | ✅ | Ver [`../favorites/review.md`](../favorites/review.md) §4. |
| AC5 | ✅ | La implementación coincide con el contrato §2.1–2.3, §5 y §6, salvo la barra final (T-02, sugerencia). Desde un clon limpio, siguiendo el README, funcionan Docker (perfil `fake`, también con `--no-cache`) y Go. En shells de Windows hay limitaciones del README: T-04, T-05 y F-01. |

## 5. Re-verificación

No aplica: no hay hallazgos bloqueantes. Si T-01…T-05 se corrigen con commits `fix:` que citen el ID, el Reviewer los re-verificará con los pasos de §3 y anotará aquí el resultado.
