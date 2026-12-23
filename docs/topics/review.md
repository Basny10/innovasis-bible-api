# Revisión · Slice 1 (topics + base del proyecto)

| Campo | Valor |
|---|---|
| Revisor | Reviewer Agent |
| Commit revisado | `efb252103718faf41a74e857363ee052f496b981` (`docs: fix agent-cycle evidence wording (T-19)`, rama `main`): la corrección de T-19 (§13). El código es el de `9dba9cee4bfa9ce58180d4b00344d5cfdf990076` (`docs(topics): worker notes for §16`), revisado en §12 |
| Revisiones anteriores | `ae3e553`, sobre `4e6ae3febd339e0d2fe839dc18be7a279915f132` (`docs: README and worker notes`); re-verificaciones `18fa08b`, sobre `5d6fff6`; `8169e48`, sobre `69b830d`; y `63d6f1b`, sobre `414a723`; revisión del proveedor de respaldo `c14d91f`, sobre `4269384`; re-verificaciones `a02f6f2`, sobre `20216f0`, y `e3b0376`, sobre `edb97c1`; revisión de NVI con YouVersion `62670d8`, `4759cc0` y `50c4624`, sobre `a2508e4`; primera fase de API Biblia en español `1c5d4d0`, sobre `3ca2112`; revisión final de API Biblia en español `73dd9cd`, sobre `4ad6281`; revisión de la retirada de YouVersion `9e7f375`, sobre `9dba9ce` |
| Fecha | 2026-12-22 (`ae3e553` y `18fa08b`: 2026-12-07; `8169e48` y `63d6f1b`: 2026-12-09; `c14d91f`: 2026-12-10; `a02f6f2`: 2026-12-13; `e3b0376`: 2026-12-14; `50c4624`: del 2026-12-17 al 2026-12-18; `1c5d4d0`: 2026-12-20; `73dd9cd`: del 2026-12-20 al 2026-12-22; `9e7f375`: 2026-12-22) |
| Veredicto | **Aprobado** |

Sin hallazgos bloqueantes.

- **Primera revisión:** 3 hallazgos no bloqueantes (T-01, T-04, T-05) y 2 sugerencias (T-02, T-03).
- **Primera re-verificación (§5.1–§5.3):** los cinco están corregidos, con evidencia propia. La enmienda del plan `7118bd2` es coherente con `docs/challenge.md`. Apareció una sugerencia nueva, T-06: la limpieza de M-T-12 en el README dejaba un volumen anónimo.
- **Segunda re-verificación (§5.4–§5.5):** T-06 está corregido (`822e627`). La tabla «Evidencia del ciclo» de `AGENTS.md` coincidía con Git en hashes, autores y recuentos, pero su texto tenía dos inexactitudes: sugerencia T-07.
- **Tercera re-verificación (§5.6):** T-07 está corregido (`414a723`). El texto de la sección coincide con el historial.
- **Revisión del proveedor de respaldo (§6):** cambio de proveedor de `ae88cf7`, `8113b54` y `6191635..4269384` (Bible API en su host nuevo y bolls.life como respaldo sólo para `rv1960`). La desviación del enunciado es explícita y visible en `provider`, y el código cumple el plan y el contrato en todo lo que probé. Hallazgos: 2 no bloqueantes (T-09, T-10) y 1 sugerencia (T-08).
- **Re-verificación del respaldo (§7):** T-08, T-09 y T-10 están corregidos (`20f0fc9` y `116e1dd..0120d5b`). Lo comprobé con 179 comprobaciones propias contra un stub, 14 ejecuciones completas con `-race` (12 con otra suite a la vez), las pruebas en vivo y compose con los proveedores reales: 16 peticiones a bolls.life, ningún `429`. `docs/challenge.md` (`84b4f33`) coincide con el plan y el contrato, y la sección de evidencia de `AGENTS.md` (`20216f0`), con Git. Hay una sugerencia nueva, T-11: una doble codificación sin `;` deja una referencia de carácter en el texto.
- **Re-verificación de T-11 (§8):** T-11 está corregido (`3c0049f` y `d3e8844`). Reproduje el caso de §7.8 a través de la API: 20 de 20 peticiones dan `502`. 31 textos inválidos y 15 válidos dan lo esperado, y una prueba diferencial con 300 000 textos muestra que la limpieza sólo cambia en lo que pide L7. Plan, contrato y código coinciden en L7, la suite completa pasa con `-race`, y la sección de evidencia de `AGENTS.md` (`edb97c1`) coincide con Git. No hay hallazgos nuevos.
- **Revisión de NVI con YouVersion (§9):** cambio de `461c114`, `2ff62e4` y `bb8ca40`…`a2508e4`. El plan cumple la decisión del usuario, y el código cumple el plan y el contrato en todo lo que probé. La clave no se filtra, ninguna otra traducción sale como `nvi` y sin YouVersion las respuestas son idénticas a las de antes. Hallazgos: 1 no bloqueante (T-12, la desviación Y-D19 de los tests) y 2 sugerencias (T-13, T-14).
- **Revisión de la NVI con API Biblia en español, primera fase (§10):** `e9b2abb`…`3ca2112`. T-12, T-13 y T-14 están corregidos. El plan cumple la decisión del usuario, y las tareas 48–53 hacen lo que pide: ningún fallo de YouVersion impide servir la NVI, YouVersion se comporta igual que antes y el crédito va en toda respuesta `nvi`. Hallazgos: 1 no bloqueante (T-15, el aviso de una traducción retirada puede salir como texto) y 2 sugerencias (T-16, T-17).
- **Revisión final de la NVI con API Biblia en español (§11):** `0ba9b77`…`4ad6281` y la evidencia de `2c9115f`. T-15, T-16 y T-17 están corregidos (`9d81d1f` y `c307a7f`…`7bba6c4`). También lo están T-18, una sugerencia de la segunda fase (el comando del README para las pruebas en vivo de la NVI llamaba también a bolls.life), y tres detalles. El plazo de API Biblia en español pasa a 10 s (D45). En un clon limpio, sin `.env` ni clave, `docker compose up --build` sirve la NVI real con su crédito, y `rv1960` desde bolls.life. No hay hallazgos nuevos.
- **Revisión de la retirada de YouVersion (§12):** `5d35a07`, `36cc305` y `3cc37af`…`9dba9ce`, y la evidencia de `6a27179`. YouVersion sale entero del proyecto, y nada de lo que funcionaba cambia: `rv1960` sigue llegando de bolls.life, y `nvi`, de API Biblia en español con su crédito, sin clave ni `.env`. Una `YOUVERSION_*` que quede en el entorno no cambia nada. Hallazgo: 1 sugerencia (T-19, una frase de `AGENTS.md`).
- **Re-verificación de T-19 (§13):** T-19 está corregido (`efb2521`): la frase de `AGENTS.md` coincide con las filas. La sección de evidencia coincide con Git, con cada commit en una sola fila, y desde `9e7f375` no cambia nada más. No hay hallazgos nuevos.
- **Abierto:** nada. T-01…T-19 están corregidos. La NVI de YouVersion con datos reales ya no es una salvedad: YouVersion salió del proyecto (§12).

AC1, AC3 (temas, proveedores y rutas) y AC5 (contrato, README y Docker) se cumplen en `9dba9ce` (§12.10) y en `efb2521` (§13), también con los proveedores reales: la NVI llega de API Biblia en español, sin clave, y YouVersion ya no está en el proyecto. Favoritos (AC2, AC4) se revisa en [`../favorites/review.md`](../favorites/review.md); no lo afectan el cambio de proveedor (§6.2), las correcciones de §7 y §8, YouVersion (§9.9), API Biblia en español (§11.12) ni la retirada de YouVersion (§12.10).

§1–§3 conservan la primera revisión tal como se hizo; §3 añade la columna de estado y los hallazgos posteriores (T-06…T-19). §4 y §5 reflejan las re-verificaciones: §5.1–§5.3 sobre `5d6fff6`, §5.4–§5.5 sobre `69b830d` y §5.6 sobre `414a723`. §6 revisa el cambio de proveedor sobre `4269384`; para ese commit, su matriz (§6.9) sustituye a la de §4. §7 re-verifica T-08…T-10 sobre `0120d5b` y la evidencia de `20216f0`; su matriz (§7.9) sustituye a la de §6.9. §8 re-verifica T-11 sobre `d3e8844` y la evidencia de `edb97c1`; para ese commit, la matriz de §7.9 sigue valiendo. §9 revisa la NVI con YouVersion sobre `a2508e4`, y su matriz (§9.11) sustituye a la de §7.9. §10 revisa la primera fase de API Biblia en español sobre `3ca2112`, sin una matriz nueva. §11 revisa el resto del cambio sobre `4ad6281` y la evidencia de `2c9115f`, y su matriz (§11.12) sustituye a la de §9.11. §12 revisa la retirada de YouVersion sobre `9dba9ce` y la evidencia de `6a27179`, y su matriz (§12.10) sustituye a la de §11.12. §13 re-verifica T-19 sobre `efb2521`; para ese commit, la matriz de §12.10 sigue valiendo, ya sin la nota de T-19 en AC5.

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

| ID | Severidad | Criterio afectado | Resumen | Estado (§5–§13) |
|---|---|---|---|---|
| T-01 | No bloqueante | AC1; contrato §2.3 | El cliente acepta rangos incompletos, así que `rv1960` y `nvi` pueden devolver tuplas distintas, o listas parciales, sin error. | Corregido |
| T-02 | Sugerencia | AC5; contrato §1 | Con barra final la API responde `301`/`307` con cuerpo HTML, en lugar de `404 ROUTE_NOT_FOUND` en JSON. | Corregido |
| T-03 | Sugerencia | AC5; contrato §6 | El `HEALTHCHECK` está fijo en el puerto 8080: con otro `PORT` el contenedor queda `unhealthy`. | Corregido |
| T-04 | No bloqueante | AC5 (README) | El comando del README para correr los tests con Docker falla en Git Bash para Windows. | Corregido |
| T-05 | No bloqueante | AC5 (README); AC3 (M-T-7) | En PowerShell, `$env:BIBLE_API_BASE_URL` persiste y M-T-7 deja de probar el proveedor real. | Corregido |
| T-06 | Sugerencia | AC5 (README) | Nuevo en la primera re-verificación: la limpieza de M-T-12 (`docker rm -f rv-port`) deja un volumen anónimo huérfano. | Corregido |
| T-07 | Sugerencia | Especificación, «Flujo de agentes» (evidencia del ciclo) | Nuevo en la segunda re-verificación: en `AGENTS.md`, el párrafo final de «Evidencia del ciclo» dice que las sugerencias pasaron por un ajuste del plan, y T-06 no pasó; la fila 5 omite 2 de sus 9 commits. | Corregido |
| T-08 | Sugerencia | AC1; contrato §2.3; plan §10.5 | Nuevo en la revisión del proveedor de respaldo (§6.8): una etiqueta sin cerrar (`<br`) o un `&lt;…&gt;` de bolls.life llegan al `text` de un `200`. | Corregido (§7.2) |
| T-09 | No bloqueante | AC5; plan §10.7.2 (I-T-24) | Nuevo (§6.8): I-T-24 falla de forma intermitente con la suite completa y `-race`, 2 de 6 ejecuciones. | Corregido (§7.3) |
| T-10 | No bloqueante | AC1 con proveedores reales; plan §10.2; README | Nuevo (§6.8): bolls.life sí limita la tasa (`429`); justo después de las pruebas en vivo, los 5 temas responden `502`. | Corregido (§7.4) |
| T-11 | Sugerencia | Contrato §2.3 (garantía de T-08); plan §10.5, L7 | Nuevo en la re-verificación (§7.8): una doble codificación sin `;` (`&amp;lt`, `&amp;#60`) deja una referencia de carácter (`&lt`, `&#60`) en el `text` de un `200`. | Corregido (§8) |
| T-12 | No bloqueante | AC5; plan §7, §10.7 y §12.6 (U-API-7, I-T-13, U-BOL-9, U-YV-7, I-T-36) | Nuevo en la revisión de YouVersion (§9.8): el plan prueba los errores de red con un servidor cerrado, y los tests usan uno que cuelga la conexión (Y-D19). El cambio es correcto; falta que el plan lo recoja. | Corregido (§10.2) |
| T-13 | Sugerencia | Contrato §2.3, fila «Clave»; plan D28 | Nuevo (§9.8): `.dockerignore` sólo excluye el `.env` de la raíz; uno en una subcarpeta entra en la etapa de compilación. | Corregido (§10.2) |
| T-14 | Sugerencia | Contrato §6 (`YOUVERSION_BASE_URL`); plan D27 | Nuevo (§9.8): la validación deja pasar por `http` dos formas raras de un host no local, una IPv6 con zona y un nombre con `。` (U+3002). | Corregido (§10.2) |
| T-15 | No bloqueante | Plan D34, D37 y §14.7; contrato §2.3 | Nuevo en la revisión de API Biblia en español (§10.6): si la API retira la NVI y pone un aviso, el aviso puede salir como texto en un `200`, durante 4 h como mucho. | Corregido (§11.2) |
| T-16 | Sugerencia | Plan D35; contrato §2.3, fila «Texto» | Nuevo (§10.6): los restos de un segundo número se aceptan (`16 17Texto` sale como `17Texto`). | Corregido (§11.3) |
| T-17 | Sugerencia | AC5; plan §14.4.5, U-SB-9, U-SB-11 y U-SB-12 | Nuevo (§10.6): tres ramas del cliente nuevo no tienen test. | Corregido (§11.4) |
| T-18 | Sugerencia | AC5 (README); plan D40 | Nuevo en la segunda fase (§11.6): el comando del README para ejecutar «sólo las de la NVI» lanzaba también la mitad `rv1960` de LT-4, con peticiones a bolls.life. | Corregido (§11.6) |
| T-19 | Sugerencia | `docs/challenge.md`, «Flujo de agentes» (evidencia del ciclo) | Nuevo en la revisión de la retirada de YouVersion (§12.9): el párrafo de las filas 40–44 de `AGENTS.md` dice que las filas 26–39 citan seis pruebas retiradas, y sólo la 38 cita dos. | Corregido (§13.1) |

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

## 6. Revisión del proveedor de respaldo (2026-12-10)

Cambio revisado:

- la «Actualización del entorno (2026-12-09)» de `docs/challenge.md` (`ae88cf7`);
- el plan y el contrato (`8113b54`: contrato §1, §2, §2.3, §5, §6, §8 y §9; plan §10);
- los 9 commits del Worker, `6191635..4269384`, con las desviaciones R-D1…R-D6 de `docs/topics/worker-notes.md`.

Lo verifiqué sobre un clon limpio de `4269384` de cuatro formas: con un stub propio que hace de Bible API y de bolls.life (sólo texto de marcador), con los proveedores reales, con el perfil `fake` y con el README. Los scripts y stubs estuvieron fuera del repositorio. Con los proveedores reales sólo imprimí estados, cantidades, longitudes y booleanos: el texto bíblico no salió de la memoria de los scripts.

### 6.1 Plan y contrato frente al enunciado

| Punto | Dónde | Valoración |
|---|---|---|
| La desviación de «recupera el texto … desde Bible API» es explícita y justificada | Contrato §2.3 («Desviación consciente del enunciado»), plan §10.1 y aviso del README. El motivo es la caída de datos de Bible API y la decisión 2 del usuario en `docs/challenge.md` | ✅ |
| Es visible para los clientes | Campo `provider` (`bible-api` / `bolls.life`) en toda respuesta `200`, después de `version` (contrato §1 y §2.3; D7). Si fallan los dos, `details.fallback` | ✅ Lo comprobé en todas las respuestas `200` de §6.2 (con el orden de claves) y de §6.4 |
| Bible API sigue siendo el principal | D2: se consulta siempre primero y el respaldo sólo actúa si ese intento falla. `FALLBACK_ENABLED=false` restaura el comportamiento estricto | ✅ Con el principal sano, 0 llamadas a bolls.life en los 10 casos (5 temas × 2 versiones) |
| Decisión 1: el host nuevo, por defecto | `internal/config`, `docker-compose.yml`, README y contrato §6 | ✅ |
| Decisión 3: sin texto real | D12: fixtures, proveedor falso y documentación usan marcadores | ✅ (§6.7) |
| Premisa «bolls.life, con RV1960 y NVI» | No se cumple: bolls.life tiene la NVI retirada. El plan lo documenta (§10.1 y §10.2, hallazgo 6) y limita el respaldo a `rv1960`; `nvi` responde el `502` documentado. LT-2 lo confirma hoy: las 20 referencias NVI devuelven el aviso del sitio | ✅ La decisión es correcta: servir otra traducción con la etiqueta `nvi` rompería AC1. Consecuencia: mientras Bible API no recargue sus datos, la parte `nvi` de AC1 sólo se puede demostrar con el falso (§6.9) |
| Premisa «sin límites» de bolls.life (§10.2, hallazgo 1) | — | ❌ bolls.life responde `429` tras ráfagas: T-10 |

### 6.2 Código frente al plan y el contrato (stub propio)

Tres procesos de la API contra mi stub:

- respaldo activo, con plazos de 2 s + 2 s;
- respaldo desactivado;
- valores por defecto (5 s + 5 s).

Resultado: 149 comprobaciones, 149 correctas.

| Grupo | Qué comprobé | Resultado |
|---|---|---|
| Configuración (18 arranques, contenedor sin red) | <ul><li>Valores por defecto y log de arranque (`fallbackEnabled`, `fallbackBaseUrl`, `fallbackTimeout`).</li><li>`FALLBACK_ENABLED`: `yes`, `si` y `on` → salida 1 con mensaje claro; `0`, `TRUE` y vacío arrancan.</li><li>`FALLBACK_TIMEOUT`: `0`, `-1s` y `abc` → salida 1; vacío → `5s`.</li><li>`FALLBACK_BASE_URL`: `bolls.life`, `ftp://x` y `http://` → salida 1; la `/` final se recorta.</li><li>Con `FALLBACK_ENABLED=false` se siguen validando la URL y el plazo.</li></ul> | ✅ |
| Petición a bolls.life (las 20 referencias) | <ul><li>`POST /get-paralel-verses/` exacto, también con `FALLBACK_BASE_URL` terminada en `/`.</li><li>`Content-Type` y `Accept` JSON, y `User-Agent: innovasis-bible-api`.</li><li>Cuerpo con `RV1960`, todos los números del rango y el número canónico del libro. Los números los contrasté con una tabla propia de los 15 libros del catálogo.</li></ul> | ✅ |
| Limpieza válida (11 variantes, resultado exacto) | <ul><li>Dos espacios; `<br>` con y sin espacio detrás; `<BR/>`, `</br>` y `<br />`; `<i>`/`<I>`.</li><li>Las entidades `&amp;`, `&nbsp;`, `&#233;` y `&quot;`; tabulador, U+00A0 y CRLF.</li><li>`&lt;i&gt;` queda literal (L4); `¿?¡!` se conservan.</li><li>`comment` y los campos extra se ignoran, y un orden invertido se reordena.</li></ul> | ✅ |
| Marcado no permitido y texto inválido (13) | `<sup>`, `<S>`, `<span>`, `<p>`, `<b>`, `<a href>`, `<i class>`, un comentario HTML, `<br >` y `<br/ >`, el aviso sintético de NVI retirada, un texto vacío tras limpiar y un cuerpo de 1,1 MB. Todos → `502` con `fallback.reason: "invalid_payload"` | ✅ |
| Forma y rango exacto, T-01 (22) | <ul><li>Rango: falta el primero, el último o uno intermedio; un versículo de más; uno repetido.</li><li>Elementos: el marcador de ausencia `{"translation":"RV1960"}`; sin `text`; `verse` como cadena o decimal; `text: null`; libro, capítulo o traducción distintos.</li><li>Forma: `[]`, `[[]]`, dos arrays, interior objeto, `null`, `{}`, JSON roto, cuerpo vacío y HTML con `200`.</li></ul>Todos → `invalid_payload` | ✅ |
| Estados, red y plazo | <ul><li>`503`, `429`, `400` y `301` → `upstream_status` con su estado. El `301` no se sigue: 0 peticiones al `Location`.</li><li>Conexión cortada → `network`.</li><li>bolls.life colgado → `timeout` a los 2,0 s.</li></ul> | ✅ |
| Disparador (8 fallos del principal) | `[]`, cuerpo vacío, `null`, `500`, `404`, conexión cortada, rango incompleto y plazo vencido → `200`, `provider: bolls.life` y el texto del respaldo | ✅ |
| Tema completo, sin mezcla | <ul><li>Si sólo fallan las referencias de 1 Corintios, el tema que las contiene (`holy-supper`) se pide entero a bolls.life, con sus 4 referencias, y los demás salen de Bible API.</li><li>Con un principal que falla al azar 1 de cada 4 llamadas: 40 peticiones (15 `bible-api`, 25 `bolls.life`), ninguna con textos mezclados.</li><li>25 peticiones concurrentes con respaldo: 25 correctas.</li></ul> | ✅ |
| Plazos separados y secuenciales | <ul><li>Con 2 s + 2 s: principal colgado y bolls.life sano → `200` en 2,01 s; los dos colgados → `504` en 4,01 s.</li><li>Con los valores por defecto: principal colgado → `200` en 5,01 s; los dos colgados → `504` en 10,02 s (el peor caso).</li></ul> | ✅ |
| Fallan los dos (5 combinaciones) | Plazo + plazo, plazo + `503`, `500` + `503`, red + payload inválido y `404` + red. Estado, `code` y `details` son los del principal, y se añade `details.fallback` exacto, con `upstreamStatus` o `timeout` cuando toca | ✅ |
| `nvi` | <ul><li>Principal vacío (5 temas), con `500` y con plazo vencido: error del principal + `fallback: {provider: "bolls.life", reason: "unsupported_version"}`, y 0 llamadas a bolls.life.</li><li>Principal sano: `200` `bible-api` con las mismas tuplas que `rv1960`.</li></ul> | ✅ |
| `FALLBACK_ENABLED=false` | <ul><li>Principal vacío (también con `nvi`), con `500`, sin red o con plazo vencido: el mismo error que antes del cambio, sin `details.fallback` y sin llamar a bolls.life.</li><li>Principal sano: `200` `bible-api`.</li></ul> | ✅ |
| E5, E6 y cancelación | `kjv` → `400` y `love` → `404`, sin llamar a ningún proveedor. Si el cliente se va durante el intento principal, no se intenta el respaldo | ✅ |
| Logs | 84 `provider fallback used` y 46 `provider fallback failed`, con tema, versión, clase y referencia. Ningún texto de marcador | ✅ |
| Favoritos (F-02) | <ul><li>Un versículo servido por bolls.life se guarda tal cual (`201`); el duplicado da `200` y la lista devuelve el mismo texto.</li><li>`Salmos 150:6` → `400 VALIDATION_ERROR`; `DELETE` → `204`.</li><li>Todo con los dos proveedores fallando: 0 llamadas a proveedores.</li></ul> | ✅ |

Probé además seis casos límite con `<` y `>` sueltos o decodificados. El resultado está en T-08.

El slice de favoritos no cambia:

- desde `8113b54` no se tocan `internal/favorites` ni `docs/favorites`;
- el paquete sigue sin importar ningún cliente de proveedor;
- la única línea cambiada, en `internal/app/favorites_integration_test.go`, usa el cableado de producción con el respaldo desactivado.

Por eso no modifico [`../favorites/review.md`](../favorites/review.md).

### 6.3 Tests automáticos, y la diferencia entre 151 y 154

- **Estático.** `gofmt -l .` vacío; `go vet ./...`, `go vet -tags live ./...` y `go build ./...` sin errores; `go mod verify` y `go mod tidy -diff` sin cambios.
- **Cuántos hay.** 154 tests de primer nivel: 158 funciones `Test…` menos 4 `TestMain`. Por paquete: `app` 53, `favorites` 33, `topics` 24, `bibleapi` 11, `bolls` 11, `fakeprovider` 7, `apierr` 5, `config` 5, `bible` 4 y `provider` 1.
- **Como root.** En `golang:1.27`, uid 0: **154 pasan, 0 se saltan, 0 fallan**, sin carreras. Igual con `-json` y con `-v` (154 líneas `--- PASS` de primer nivel).
- **Como uid 1000.** 153 pasan y 1 falla por tiempo (T-09). Tampoco se salta ninguno.
- **Saltos.** Ningún test depende de correr como root. El único `t.Skip` es el de LT-3, que sólo se compila con `-tags live`.
- **151 no se reproduce, y no sale de tests saltados.** Contando nombres únicos salen 152, porque `TestExactRange` y `TestUpstreamStatus` existen en `bibleapi` y en `bolls`. La diferencia viene del método de recuento. Lo que cubren los 154 tests está verificado.

### 6.4 Proveedores reales

**Pruebas en vivo.** Una ejecución con el comando del README para Git Bash. Su salida sólo contiene referencias, cantidades y longitudes, y el clon queda limpio.

| Prueba | Resultado |
|---|---|
| LT-1 | PASS: 20/20 referencias `rv1960`, 33 versículos, todos limpios |
| LT-2 | PASS: las 20 referencias NVI se rechazan por el `<a>` del aviso |
| LT-3 | SKIP: 40/40 llamadas a Bible API sin datos |
| LT-4 | PASS: los 5 temas dan `200` `bolls.life`, con 5, 6, 5, 11 y 6 versículos; con `nvi`, 5 × `502` con `unsupported_version` |

**Docker Compose.** `docker compose up --build` con los valores por defecto (proyecto `rvlive`). La API quedó `healthy` en ≈ 10 s, y el log de arranque muestra los valores por defecto.

| Paso | Resultado |
|---|---|
| Los 5 temas sin `version`, 1 min después de las pruebas en vivo (dos pasadas) | 10/10 respuestas `502` con `fallback.upstreamStatus: 429`: T-10 |
| Los 5 temas tras 4 min sin peticiones, con 5 s entre temas | <ul><li>5/5 `200`, `provider: bolls.life`, con 5, 6, 5, 11 y 6 versículos (33) y las tuplas del catálogo.</li><li>Texto limpio: sin `<`, `>`, entidades, dobles espacios, espacios en los extremos, caracteres de control ni U+00A0.</li><li>Longitudes de 70 a 227 caracteres.</li></ul> |
| `?version=rv1960` | Igual que sin `version` (comparado en memoria) |
| `?version=nvi`, 5 temas | 5 × `502 PROVIDER_ERROR` en ≈ 70 ms, con `details = {"reason":"invalid_payload","fallback":{"provider":"bolls.life","reason":"unsupported_version"}}` |
| `kjv` / `love` | `400` / `404` |
| Favoritos | <ul><li>El versículo servido por bolls.life da `201`; su duplicado, `200`; el tema, `201`.</li><li>La lista tiene 2 favoritos, con el texto sin cambios.</li><li>`DELETE` responde `204` y, repetido, `404`.</li></ul> |
| Proveedores inalcanzables (contenedor recreado con URLs `.invalid`, mismo volumen) | <ul><li>La lista sigue respondiendo `200`, con el versículo guardado.</li><li>`soul` → `502` `network` con `fallback.reason: "network"`.</li><li>`nvi` → `502` `network` con `unsupported_version`.</li></ul> |
| Logs de la API | 147 líneas; no aparece ninguno de los 33 versículos |

### 6.5 Demo sin red (perfil `fake`, como en el README)

| Variante | Resultado |
|---|---|
| Las dos URLs al falso (M-T-1…6, M-T-11) | <ul><li>`/health` → `200`.</li><li>Los 5 temas → `200` `provider: bible-api` (5/6/5/11/6). `nvi` → `200` `bible-api` con las mismas tuplas.</li><li>`kjv` → `400`, `love` → `404` y `/api/v1/topics/` → `404 ROUTE_NOT_FOUND`.</li></ul> |
| M-F-7 | Con `fakeprovider` detenido, la lista responde `200` y crear un favorito, `201` |
| M-T-14 (`FAKE_PROVIDER_EMPTY=true`) | Los 5 temas → `200` `provider: bolls.life`, con el marcador limpio `[RV1960] … — texto de prueba, respaldo bolls` (`holy-supper`: 11 versículos). `nvi` → `502` con `unsupported_version` |
| M-T-15 | `502` `upstream_status` `500`, con `fallback` `upstream_status` `503`. Con `nvi`, `fallback` `unsupported_version` |
| M-T-16 | <ul><li>`504`, `timeout: "5s"` y `fallback: {reason: "timeout", timeout: "5s"}`.</li><li>Tiempo: 9,8 s medidos desde el host y 10,0 s dentro de la VM, en mi stub. La diferencia es el reloj de la VM, como anotó el Worker.</li><li>Con `nvi`: `504` a los ≈ 5 s, con `unsupported_version`.</li></ul> |
| M-T-8 / M-T-9 (`FALLBACK_ENABLED=false`) | `502` `upstream_status` `500` / `504` `timeout: "5s"` a los ≈ 5 s. Ninguno lleva `fallback` |
| M-T-13 (Bible API real, sin respaldo) | `502` `invalid_payload` sin `fallback`, también con `nvi`. Los 3 favoritos creados durante la demo siguen ahí |

### 6.6 README desde un clon limpio (AC5)

| Parte | Comprobación | Resultado |
|---|---|---|
| Aviso del proveedor | Describe lo que hace el servicio: host nuevo sin datos, respaldo sólo para `rv1960`, `nvi` → `502`, campo `provider`, la desviación con `FALLBACK_ENABLED=false` para desactivarla y el falso con marcadores | ✅, salvo la frase «`rv1960` responde `200`», que T-10 matiza |
| Tabla de variables | Coincide con el contrato §6 y con el código: valores por defecto del log de arranque y validación de §6.2 | ✅ |
| Demo y variantes | Los comandos de bash con las dos URLs al falso funcionan como dicen (§6.5). La lista de `Remove-Item Env:` de PowerShell incluye las variables nuevas (plan §10.4.8) | ✅ |
| Pruebas en vivo | <ul><li>La variante de Git Bash, copiada del README, pasa (§6.4).</li><li>La de PowerShell (`-v "${PWD}:/src"`) encuentra los 4 `TestLive…` con `-tags live` y ninguno sin la etiqueta.</li></ul> | ✅ |
| Clon desde GitHub | `origin/main` sigue en `6737dcd`: los 10 commits revisados aún no están publicados, así que un clon desde la URL del README todavía no los trae. Lo verifiqué sobre un clon local de `4269384`. No es un hallazgo del código | ℹ️ |

### 6.7 Ni texto bíblico real ni secretos

- **Texto real.** Tomé en memoria los 33 versículos del paso de §6.4 (646 secuencias de 5 palabras) y los busqué en dos sitios:
  - los 64 archivos del árbol;
  - los 40 blobs añadidos en `8113b54^..HEAD`.

  **0 coincidencias.** Tampoco aparecen en los logs de la API: 0 de 33.
- **Secretos.**
  - Las líneas añadidas por los 10 commits desde `8113b54` no tienen claves, tokens, contraseñas, cabeceras `Authorization` ni claves privadas.
  - Ningún commit del historial contiene archivos `.env`, `.pem`, `.key` ni de credenciales.
  - `.gitignore` excluye `.env*` desde `cad9b54`.
  - Ninguno de los dos proveedores pide clave.

### 6.8 Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado |
|---|---|---|---|---|
| T-08 | Sugerencia | AC1; contrato §2.3 («limpio de marcado»); plan §10.5 | Una etiqueta sin cerrar (`<br`) o un `&lt;…&gt;` llegan al `text` de un `200`. | Abierto |
| T-09 | No bloqueante | AC5 (tests reproducibles); plan §10.7.2, I-T-24 | I-T-24 falla de forma intermitente con la suite completa y `-race`: 2 de 6 ejecuciones. | Abierto |
| T-10 | No bloqueante | AC1 con proveedores reales; plan §10.2 (hallazgo 1); README | bolls.life sí limita la tasa (`429`). Justo después de las pruebas en vivo, los 5 temas responden `502`. | Abierto |

#### T-08 · La limpieza deja pasar restos de marcado: una etiqueta sin cerrar o un `&lt;…&gt;`

**Severidad:** Sugerencia. Con los datos reales de hoy no ocurre: en `RV1960`, bolls.life sólo envía `<br>` (plan §10.2, P3), y tanto LT-1 como §6.4 dan 33 versículos sin `<`, `>` ni entidades.

**Criterio afectado:** contrato §2.3 («`text` … limpio de marcado»); plan §10.5, L3 («es preferible un `502` visible a servir texto contaminado»); AC1.

**Cómo reproducir:**

1. Con el stub de §6.2, Bible API vacío.
2. bolls.life devuelve, en cada versículo, un `text` que termina en `A<br`, `<br`, `A<` o `A &lt;script&gt; B`.
3. `GET /api/v1/topics/soul/verses`.

**Resultado esperado:** `502` con `fallback.reason: "invalid_payload"`, como cualquier marcado no permitido. Como mínimo, un texto sin restos de etiquetas, que es lo que LT-1 y M-T-7 llaman «limpio» (sin `<` ni `>`).

**Resultado obtenido:** `200`, `provider: "bolls.life"`.

- `… A<br`, `… <br` y `… A<` llegan tal cual.
- `&lt;script&gt;` llega como `<script>` literal.
- `A < B` y `A > B` también pasan. En un texto, eso sí es razonable.

Causa:

- L2 busca etiquetas con `<[^>]*>` (`internal/bolls/clean.go:11`). Un `<` sin `>` no es una etiqueta para esa expresión, así que L3 no lo ve.
- L4 decodifica después de L2–L3, como pide el plan para `&lt;i&gt;`, así que tampoco se revisa lo que produce.

**Corrección sugerida** (el Planner en §10.5; el Worker en `cleanText`, con casos en U-BOL-3 y U-BOL-4):

- Tras L2–L3, tratar como marcado no permitido un `<` seguido de una letra, `/` o `!`: es una etiqueta sin cerrar o un comentario.
- Decidir si los `<` y `>` que salen de L4 se rechazan o se aceptan, y alinear con esa decisión la definición de «limpio» de LT-1 y M-T-7.

#### T-09 · I-T-24 falla de forma intermitente con la suite completa y `-race`

**Severidad:** No bloqueante. Falla el test, no el servicio: la conducta que mide es correcta (§6.2, plazos). Pero el comando del README (`go test -race ./...`) puede salir en rojo sin que haya ningún defecto.

**Criterio afectado:** AC5 (verificación reproducible desde el README); plan §10.7.2, I-T-24 (`TestIntegrationFallbackAfterTimeout`, «200 … en < 250 ms»).

**Cómo reproducir:** `docker run --rm -v "$PWD":/src -w /src golang:1.27 go test -race -count=3 ./...`. Al ser intermitente, puede hacer falta repetirlo.

**Resultado esperado:** 0 fallos.

**Resultado obtenido:**

- En 6 ejecuciones completas de la suite (154 tests cada una), I-T-24 falló 2 veces: `took 413.6ms` (como uid 1000, con otra suite corriendo a la vez) y `took 304.6ms` (con `-count=3`, sin otra carga). El resto de tests pasó siempre.
- Aislado no falla: el paquete `app`, 5 veces seguidas, y los 8 tests de respaldo, 20 veces, sin ningún fallo.
- Causa: el margen.
  - El principal tiene un plazo de 50 ms y un retardo de 300 ms; el límite es 250 ms.
  - Con `-race` y los paquetes corriendo en paralelo, la latencia del servidor `httptest` y del planificador supera esos 200 ms de margen.
  - I-T-25 (< 300 ms) y U-SVC-12 (< 200/250 ms) tienen la misma forma, aunque no fallaron.

**Corrección sugerida** (el Planner en §10.7; el Worker en los tests): conservar lo que el test discrimina, pero con más margen. Por ejemplo, un retardo del principal de 2 s, un plazo de 50 ms y un límite de 1 s: si el respaldo esperase al principal, tardaría ≥ 2 s. Otra opción es comprobar en el falso el orden de llegada de las peticiones en lugar de medir con el reloj.

#### T-10 · bolls.life sí limita la tasa: tras una ráfaga, los 5 temas responden `502`

**Severidad:** No bloqueante. Ante un `429`, el servicio hace lo que dice el contrato: es un `upstream_status` del respaldo, y la respuesta es el error de Bible API con `details.fallback.upstreamStatus: 429` (§5). No hay discrepancia de contrato. Lo que falla es una premisa del plan y, con ella, la promesa del README de que hoy `rv1960` responde `200`.

**Criterio afectado:**

- AC1 con los proveedores reales (README, «Ejecutar con Docker»; M-T-7);
- plan §10.2, hallazgo 1 («sin cabeceras de límite de tasa; … "without limits"»), y su política de cortesía: 2–4 peticiones por tema, en paralelo.

**Cómo reproducir:**

1. Ejecutar las pruebas en vivo del README.
2. Justo después, `docker compose up --build` con los valores por defecto.
3. Pedir los 5 temas seguidos, con el bucle de M-T-3 o con M-T-7.

**Resultado esperado:** según el README y M-T-7, `200` con `provider: bolls.life` en los 5 temas.

**Resultado obtenido** (2026-12-10, horas UTC):

| Hora | Qué | Resultado |
|---|---|---|
| 02:28 | Pruebas en vivo: ≈ 60 peticiones a bolls.life en ≈ 17 s | Todas pasan. Por defecto, `go test ./...` ejecuta los paquetes en paralelo, así que LT-4 puede coincidir con LT-1 y LT-2, aunque el README diga que «van de una en una» |
| 02:29 y 02:30 | Dos pasadas por los 5 temas | 10/10 `502`, con `details = {"reason":"invalid_payload","fallback":{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}}`. En el log, 13 de 14 intentos de respaldo fallan por `429` |
| 02:30 | Una petición suelta a bolls.life | `200`, `Server: nginx`, sin `Retry-After` ni cabeceras `RateLimit` |
| 02:35 | Los 5 temas, tras 4 min sin peticiones y con 5 s entre temas | 5/5 `200` (§6.4) |
| 02:40 | Cinco ráfagas de 4 peticiones paralelas (como un tema de 4 referencias) en ≈ 30 s | Las 16 primeras peticiones dan `200`; la última ráfaga, `200 200 429 429` |

Sin cabeceras, el límite no se puede caracterizar desde fuera. Pero existe, y se alcanza con el tráfico que el propio README propone. Con el todo-o-nada, basta un `429` para que el tema entero responda `502`.

**Corrección sugerida** (el Planner; después, README y quizá el cliente):

- Corregir el hallazgo 1 de §10.2: bolls.life limita la tasa, con `429` y sin cabeceras.
- Documentar en el README y en M-T-7 que, tras una ráfaga, `rv1960` puede responder `502` con `fallback.upstreamStatus: 429` durante unos minutos, y que no conviene lanzar M-T-7 justo después de las pruebas en vivo.
- Valorar que el cliente pida a bolls.life las referencias de un tema en serie: 2–4 × ≈ 0,55 s caben en los 5 s de `FALLBACK_TIMEOUT` y reducen las ráfagas.
- En las pruebas en vivo, añadir `-p 1` al comando o corregir el texto «de una en una».

### 6.9 Matriz de aceptación tras el cambio

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ con salvedades | <ul><li>**Con el falso:** los 5 temas devuelven al menos un versículo; sin `version` se usa `rv1960`, y `nvi` devuelve las mismas tuplas (§6.5). Con Bible API vacío, el respaldo sirve `rv1960` (M-T-14).</li><li>**Con los proveedores reales, `rv1960`:** 5/5 `200` desde bolls.life con las tuplas exactas (§6.4), salvo cuando bolls.life limita la tasa (T-10).</li><li>**Con los proveedores reales, `nvi`:** el `502` documentado, mientras Bible API no tenga datos. Lo decidió el usuario y lo obliga la NVI retirada de bolls.life (§6.1).</li><li>El rango exacto (T-01) se aplica igual al respaldo.</li></ul> |
| AC2 | ✅ | <ul><li>Favoritos no cambia (§6.2).</li><li>Con los proveedores reales, y también con los dos inalcanzables, se crea, se lista y se borra.</li><li>Un versículo de bolls.life se guarda tal cual (F-02).</li></ul>Detalle en [`../favorites/review.md`](../favorites/review.md). |
| AC3 | ✅ | <ul><li>E5 y E6 no llaman a ningún proveedor.</li><li>E8–E11, con y sin respaldo; `details.fallback` en sus cinco formas: `upstream_status`, `invalid_payload`, `network`, `timeout` y `unsupported_version`.</li><li>Se respeta la precedencia del plazo y la del primer error (§6.2, §6.5).</li></ul> |
| AC4 | ✅ | Sin cambios en favoritos; ver [`../favorites/review.md`](../favorites/review.md). |
| AC5 | ✅ con observaciones | <ul><li>La implementación coincide con el contrato §1, §2.3, §5 y §6 (§6.2).</li><li>El README funciona desde un clon limpio (§6.6).</li><li>Quedan abiertos T-09 (un test intermitente) y T-10 (premisa del plan y texto del README), sin romper el criterio.</li></ul> |

### 6.10 Veredicto

**Aprobado con observaciones.**

- **Sin bloqueantes.** La desviación del enunciado es explícita, está justificada y es visible en `provider`, y Bible API sigue siendo el principal. El código cumple el plan y el contrato en todo lo que probé: 149 comprobaciones propias, la suite completa, las pruebas en vivo, compose con los proveedores reales y el perfil `fake`.
- **Abiertos:** T-09 y T-10 (no bloqueantes) y T-08 (sugerencia). T-10 pide sobre todo corregir una premisa del plan y el texto del README; T-09, ampliar el margen de un test.
- **Favoritos:** el cambio no los afecta, así que [`../favorites/review.md`](../favorites/review.md) no cambia.

## 7. Re-verificación de T-08, T-09 y T-10 (2026-12-13)

Revisé:

- las decisiones del Planner, `20f0fc9`: contrato §2.3, §6, §8 y §9; plan §10.2 (premisa corregida), §10.5 (L7) y §11;
- las correcciones del Worker, `116e1dd..0120d5b` (9 commits), con las desviaciones C-D1…C-D9 de `docs/topics/worker-notes.md`;
- los dos commits del orquestador: `84b4f33` (`docs/challenge.md`) y `20216f0` (`AGENTS.md`).

Lo verifiqué sobre un clon limpio de `20216f0`. Su código es el de `0120d5b`: los dos commits del orquestador sólo tocan `AGENTS.md` y `docs/challenge.md`. Usé un stub propio que hace de los dos proveedores (sólo texto de marcador), la suite repetida con `-race` y con carga, los proveedores reales y el perfil `fake`. Los scripts, el stub y un proxy contador estuvieron fuera del repositorio. Con los proveedores reales sólo imprimí estados, cantidades, longitudes, booleanos y hashes: el texto bíblico no salió de la memoria de los scripts.

### 7.1 Decisiones del plan (`20f0fc9`)

| Hallazgo | Decisión | Valoración |
|---|---|---|
| T-08 | Regla L7 (plan §10.5 y §11.1; garantía en el contrato §2.3): el `text` final no contiene `<`, `>` ni nada con forma de entidad; si queda algo → `invalid_payload`. Es también la definición de «limpio» de LT-1 y M-T-7 | ✅ Responde a las dos preguntas de T-08. Va más allá de lo que sugerí (también rechaza `A < B`) y lo justifica: en `RV1960` sólo hay `<br>`, y LT-1 avisaría si eso cambiara |
| T-09 | Reglas R1–R4 (§11.2): orden, paralelismo y cancelación, con sincronización; el reloj, sólo para probar que un plazo corta a un lado que bloquea hasta la cancelación, con límites de ≥ 1 s. Rehace los nueve tests con márgenes estrechos, no sólo I-T-24 | ✅ Ataca la causa, y R4 fija un criterio de aceptación medible |
| T-10 | <ul><li>Premisa corregida en §10.2 (hallazgo 1), con las fuentes y lo observado en la revisión.</li><li>D13: un `POST /get-verses/` por tema.</li><li>D14: caché en memoria de los éxitos del respaldo, consultada sólo tras fallar Bible API (`FALLBACK_CACHE_TTL`, `24h` por defecto).</li><li>D15: ningún reintento, tampoco ante `429`.</li><li>D16: ≤ 7 peticiones en vivo, con 5 s antes de cada una y `-p 1`.</li><li>D17: nota en el README.</li></ul> | ✅ Descarta con motivos lo que sugerí (pedir las referencias en serie): `get-verses` cuesta 1 petición por tema en lugar de 2–4 y conserva la validación. La caché no cambia el orden, porque Bible API sigue respondiendo primero en cada petición, y no guarda texto en disco (D12) |
| Contrato | §2.3 (alcance, validación, caché y límite de tasa), §6 (`FALLBACK_CACHE_TTL` y `FAKE_BOLLS_*`), §8 (AC1 y AC5) y §9 | ✅ Coherente con el plan y con `docs/challenge.md` |

### 7.2 T-08 · Corregido (`116e1dd`)

**Cambio:** L7 al final de `cleanText` (`internal/bolls/clean.go:73`). Tras L5 y L6, un `<`, un `>` o una secuencia `&nombre;`, `&#número;` o `&#xhex;` → error, con un mensaje fijo y sin texto del versículo.

**Cómo lo verifiqué:** con el stub, Bible API vacío y el `text` del primer versículo de cada referencia sustituido; petición a `soul` a través de la API.

| Grupo | Casos | Resultado |
|---|---|---|
| Los tres de T-08 | Etiqueta sin cerrar (`Texto A<br` y `<br`), `<` suelto (`Texto A<`) y `Texto A &lt;script&gt; B` | ✅ `502` con `fallback.reason: "invalid_payload"` |
| Otros restos (23) | <ul><li>Sueltos: `Texto A >`, `A < B`, `A > B`, `A<i`, `A</i`, y un `<br>` válido seguido de un `<` final.</li><li>Entidades que L4 decodifica: `&lt;i&gt;A&lt;/i&gt;`, `&#60;br&#62;`, `&#x3C;b&#x3E;`, `&#X3c;`, y sin `;`: `&lt B`, `&#60 B`, `&#x3c B`.</li><li>Dobles: `&amp;lt;br&amp;gt;` y `&amp;amp;`; desconocida: `&foo;`; partida por una etiqueta: `&l<i></i>t;b&gt;`.</li><li>Etiquetas no permitidas: `<b>`, un comentario, `<a href>` y `<br  >`.</li><li>Vacío tras limpiar: `<br>` y `&nbsp;` solos.</li></ul> | ✅ Los 27 casos → `502` `invalid_payload`, tras 1 petición a bolls.life cada uno, y ningún `<` en el cuerpo de la respuesta |
| Texto limpio (14) | `&`, `&amp;`, `&nbsp;`, `<i>` y `<I>`, `<br>`, `<BR/>`, `<br />`, `</br>`, espacios repetidos y en los extremos, `&quot;` y `&#39;`, `&frac12;` y `&#191;`, `A&B`, `;` y `:` | ✅ `200`, con el resultado exacto esperado |
| Datos reales | LT-1 y compose (§7.4) | ✅ 33/33 versículos limpios |
| Logs | Las 41 variantes | ✅ Ninguna aparece en los logs: el error es el mensaje fijo |

Tests nuevos o actualizados: U-BOL-11 (con los casos del plan), U-BOL-3 e I-T-29.

Queda un caso fuera de L7: una doble codificación **sin** `;` (`&amp;lt` → `&lt`). Lo recojo aparte como sugerencia, T-11 (§7.8).

**Resultado:** **Corregido.**

### 7.3 T-09 · Corregido (`25120c3`)

**Cambio:** R1–R3 en los nueve tests de §11.2 y, además, en U-SVC-1 (C-D2). El vigilante es de 10 s, no de 5 s (C-D1), para no competir con los plazos de 5 s de los propios tests; me parece correcto.

**Cómo lo verifiqué:**

- **Código.**
  - I-T-24 (`internal/app/topics_fallback_test.go:127`): Bible API espera 10 s o la cancelación; plazos de 50 ms y 5 s; límite de 2 s por tema, en los 5 temas.
  - I-T-25: los dos lados esperan 10 s o la cancelación. El límite inferior, 100 ms, sale de los dos plazos seguidos y es determinista, porque un temporizador de Go nunca vence antes de tiempo; el superior es de 2 s.
  - U-SVC-12: la parte 1 ya no mide tiempos, sino que compara los *deadlines* que ven los stubs (el del respaldo, ≥ el del principal + 5 s y ≤ 5 s después de su llamada); la parte 2 exige ≥ 100 ms y < 2 s.
  - U-SVC-3 y U-SVC-4 usan una cita y la causa de la cancelación.
  - El falso y el servidor de U-BOL-9 leen el cuerpo antes de esperar (C-D4). Es necesario: el servidor HTTP de Go no nota que el cliente se fue hasta haber leído el cuerpo.
  - Fuera de las pruebas en vivo, el único `time.Sleep` de los tests es el de I-F-4: 20 ms para que una reescritura del archivo cambiara su fecha. No acota ningún tiempo.
- **Estático.** `gofmt -l .` vacío; `go vet ./...`, `go vet -tags live ./...` y `go build ./...` sin errores; `go mod verify` y `go mod tidy -diff` sin cambios; `get-paralel-verses` no aparece en ningún `.go`.
- **Ejecuciones.** En `golang:1.27`, con `go test -race -count=N ./...`:

| Ejecución | Carga | Resultado (tests de primer nivel) |
|---|---|---|
| 2 × `-count=1` | Ninguna | 165/165 cada una |
| `-count=1` (uid 0) y `-count=1` (uid 1000, compilando con la caché vacía) | A la vez | 165/165 cada una |
| 2 × `-count=3` (uid 0) y `-count=1` (uid 1000, caché vacía) | Las tres a la vez | 495 + 495 + 165 |
| `-count=2` (uid 0), `-count=1` (uid 1000, caché vacía) y 50 × los 10 tests con tiempo (I-T-14, I-T-24, I-T-25, U-API-8, U-BOL-9, U-SVC-1, U-SVC-3…U-SVC-5 y U-SVC-12) | Las tres a la vez | 330 + 165, y 500/500 |

En total, 14 ejecuciones completas (12 con otra suite a la vez) y 500 de los tests con tiempo: **0 fallos, 0 saltados, sin carreras**. Son 165 tests de primer nivel (290 con subtests), como dicen las notas del Worker. Los peores tiempos, con tres suites a la vez: I-T-24, 1,89 s para sus 5 peticiones, cada una con su límite de 2 s; I-T-25, 0,48 s; U-SVC-12, 0,56 s.

**Resultado:** **Corregido.**

### 7.4 T-10 · Corregido (`39cd068`, `b869217`, `eebc509`, `ab8120e`, `3703a0a` y `86d8af3`)

**Con el stub.** Varios procesos de la API: sin caché, con la caché por defecto, con un TTL de 1,5 s, con plazos cortos y con el respaldo desactivado. Resultado: 179 comprobaciones, 179 correctas.

| Grupo | Qué comprobé | Resultado |
|---|---|---|
| Una petición por tema (D13) | <ul><li>En los 5 temas, exactamente 1 `POST /get-verses/` por tema, con `Content-Type` y `Accept` JSON y `User-Agent: innovasis-bible-api`. A Bible API, entre 1 y tantas como referencias.</li><li>Cuerpo: un elemento por referencia, en orden de catálogo, con `"translation":"RV1960"` y `book`, `chapter` y `verses` como enteros. `verses` es el rango exacto.</li><li>`200` `bolls.life` con las tuplas del catálogo y el marcador limpio. Si los versículos de cada interior llegan en orden inverso, se reordenan.</li></ul> | ✅ |
| Rango exacto y forma del lote (22 variantes) | <ul><li>Rango: falta un versículo; sobra uno; uno repetido.</li><li>Versículos: libro, capítulo o traducción distintos; sin `translation`; sin `text` o con `text: null`; sin número, o con el número como cadena; dos interiores intercambiados.</li><li>Lote de otra longitud: **un interior de menos o de más**. Un interior que es un objeto o `[]`.</li><li>Respuesta: `{}`, `null`, `[]`, cuerpo vacío, HTML con `200` y JSON roto.</li></ul>Todas → `502` con `fallback.reason: "invalid_payload"`, tras 1 petición | ✅ |
| Estados, sin reintento (D15) | <ul><li>`429`, `503`, `500`, `400`, `404` y `301`, dos veces cada uno: `502` con `fallback = {"provider":"bolls.life","reason":"upstream_status","upstreamStatus":N}` y **exactamente 1 petición** a bolls.life por cada petición a la API. El `301` no se sigue.</li><li>Conexión cortada → `network`.</li><li>bolls.life colgado, con `FALLBACK_TIMEOUT=300ms` → `timeout: "300ms"`, en 307 ms.</li><li>Principal colgado, con `BIBLE_API_TIMEOUT=100ms` → `200` `bolls.life` en 105 ms.</li></ul> | ✅ |
| Caché con el valor por defecto (D14) | <ul><li>Sin la variable, el log de arranque dice `fallbackCacheTtl=24h0m0s`.</li><li>`soul`: la primera vez, 1 petición (`cache=miss`). 4 repeticiones → 0 peticiones, el mismo cuerpo byte a byte, y Bible API consultado en todas (10 llamadas más).</li><li>Con la entrada guardada y el principal ya sano → `bible-api`, con su texto: la caché no se lee. Si el principal vuelve a fallar → la respuesta guardada, idéntica.</li><li>`nvi` → `unsupported_version`, sin leer la caché ni llamar a bolls.life.</li><li>Dos `429` → 2 peticiones, porque el error no se guarda. Con bolls.life ya sano → 1 petición, y la repetición sale de la caché.</li><li>Principal que falla sólo en parte → el tema entero de bolls.life, también al servirlo desde la caché: los proveedores nunca se mezclan.</li><li>Tras reiniciar el proceso, `miss` otra vez.</li><li>Log: 12 `cache=miss` y 18 `cache=hit`, los mismos que cuentan mis contadores, y ningún texto.</li></ul> | ✅ |
| Vencimiento y TTL `0` | <ul><li>`FALLBACK_CACHE_TTL=1500ms`: dos peticiones dentro del plazo → 1 a bolls.life; a los 1,7 s → otra (`miss`, `hit`, `miss`).</li><li>`FALLBACK_CACHE_TTL=0`: 3 peticiones → 3 a bolls.life y 3 líneas `cache=off`.</li></ul> | ✅ |
| Configuración | `0`, `0s`, `90m`, `24h`, `2h` rodeado de espacios y el valor vacío arrancan, con el valor correcto en el log. `-1s`, `abc`, `1`, `1d` y `-0.5h` → salida 1, con un mensaje que nombra `FALLBACK_CACHE_TTL`; `-1s` también con `FALLBACK_ENABLED=false` | ✅ |
| Sin regresiones | Con el principal sano, `bible-api` (también con `nvi`) y 0 peticiones a bolls.life. Con `FALLBACK_ENABLED=false`, el error sin `details.fallback` y 0 peticiones | ✅ |

**Observación, no hallazgo:** con la caché vacía, 10 peticiones simultáneas al mismo tema hicieron 2 y 9 peticiones a bolls.life en dos ejecuciones (las 10 respuestas, `200` e idénticas; las 10 siguientes, 0 peticiones). Es la alternativa `singleflight` que §11.3.3 descarta con motivos, y sólo ocurre mientras la caché se llena.

**Perfil `fake`, sin red:**

- **M-T-17.** `soul` dos veces → dos `200` `bolls.life`; en el log, `cache=miss` y después `cache=hit`. Con `FALLBACK_CACHE_TTL=0`, `cache=off` las dos veces.
- **M-T-18.** `soul` dos veces y `holy-supper` → `502` con `details` = `{"fallback":{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429},"reason":"invalid_payload"}`, y 3 líneas `provider fallback failed`.
- **El falso.** A un lote de 2 referencias responde con 2 interiores (4 y 1 versículos); a `{}`, con `400 text/html`; a la ruta antigua `/get-paralel-verses/`, con `404`.

**Proveedores reales.** 16 peticiones a bolls.life en total, todas `200`; ningún `429`.

| Paso (horas UTC) | Resultado |
|---|---|
| 2026-12-13, 15:00–15:01: pruebas en vivo con el comando del README (`-p 1`) | <ul><li>LT-1 PASS: 20/20 referencias y 33 versículos, en 1 petición.</li><li>LT-2 PASS: el lote NVI (1 petición) se rechaza por el `<a>` del aviso.</li><li>LT-3 SKIP: 40/40 llamadas a Bible API sin datos.</li><li>LT-4 PASS: 5 × `200` `bolls.life` (5, 6, 5, 11 y 6 versículos); con `nvi`, 5 × `502` con `unsupported_version`.</li><li>61 s y 7 peticiones a bolls.life, como dice el README.</li></ul> |
| 2026-12-14, 04:40: `docker compose up --build` sin variables | El log de arranque muestra los valores por defecto, con `fallbackCacheTtl=24h0m0s` |
| Los 5 temas, con 5 s entre ellos | 5 × `200` `bolls.life`, con las tuplas del catálogo, texto limpio y 70–227 caracteres. El primero tarda 2,3 s; los demás, ≈ 0,25 s |
| `nvi` (`soul` y `holy-supper`) | `502` con `fallback.reason: "unsupported_version"`, en ≈ 68 ms |
| 20 peticiones más (los 5 temas, 4 veces, sin pausa) | 20 × `200`, idénticas a la primera respuesta de su tema, en 64–83 ms: sólo el intento con Bible API. Log: 5 `cache=miss`, 20 `cache=hit` y ningún fallo |
| La misma imagen, con `FALLBACK_BASE_URL` apuntando a un proxy propio que cuenta las peticiones a bolls.life | <ul><li>Caché por defecto: `soul` 4 veces → 4 × `200` idénticos y **1** petición a bolls.life (`miss` y 3 `hit`).</li><li>`FALLBACK_CACHE_TTL=0`: `soul` 3 veces, con 5 s entre ellas → 3 × `200` y **3** peticiones más, todas `POST /get-verses/` → `200` (3 `cache=off`).</li></ul> |

La máquina estuvo suspendida entre los dos pasos, así que compose corrió 13 h después de las pruebas en vivo, no justo después. Ese caso de T-10 no lo repetí; el README sigue aconsejando esperar.

**README (D17).** Lo comparé con lo observado:

- la nota del límite: el síntoma, la espera de unos 5 minutos, una petición por tema, sin reintentos, y la caché;
- «`rv1960` responde `200` … salvo cuando bolls.life limita la tasa»;
- la variable `FALLBACK_CACHE_TTL` y su validación;
- los apartados «Caché» y «Texto» (L7), y `details.fallback.reason` con `429`;
- las pruebas en vivo: ≤ 7 peticiones a bolls.life, 5 s antes de cada una, ≈ 1 min, `-p 1` en las cuatro variantes del comando. También «entre 50 y 80 a Bible API»: 40 de LT-3 más 10–40 de LT-4, según cuántas referencias alcance a pedir cada tema antes del primer fallo;
- M-T-7 (la repetición con `cache=hit`), M-T-17 y M-T-18.

Todo coincide, y no quedan restos de `get-paralel-verses`.

**Resultado:** **Corregido.**

### 7.5 `docs/challenge.md` (`84b4f33`)

- **Cambio.** La decisión 2 ya no dice «con RV1960 y NVI». Una lista nueva, «Hallazgos posteriores», recoge dos cosas:
  - bolls.life retiró la NVI (2026-12-09), y por eso el respaldo sólo cubre `rv1960`: decisión del usuario. Con `nvi` se mantiene el error documentado y nunca se sirve otra traducción como si fuera NVI;
  - bolls.life limita la tasa (2026-12-10, T-10).
- **Frente al plan y el contrato.** Coincide con el contrato §2.3 («Versiones», «Respaldo no aplicable» y «Límite de tasa») y §8 (AC1), y con el plan §10.2 (hallazgos 1 y 6) y D4. Las fechas son las del plan `8113b54` (2026-12-09) y de la revisión `c14d91f` (2026-12-10).
- Sólo toca ese archivo.

**Resultado:** coherente con el plan y el contrato.

### 7.6 Evidencia del ciclo en `AGENTS.md` (`20216f0`)

**Cómo lo verifiqué:** como en §5.5, cada fila contra `git log`, `git rev-list --count` y `git show --stat`.

| # | En la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 10 | `414a723`, orquestador | Project Setup, `docs: fix agent-cycle evidence wording (T-07)`; sólo `AGENTS.md` | ✅ |
| 11 | `63d6f1b`, Reviewer | `review: re-verify T-07`: §5.6 de este archivo | ✅ |
| 12 | `cad9b54`, orquestador: `.env` en `.gitignore` | `chore: ignore local .env files`: añade `.env`, `.env.*` y `!.env.example`. Es anterior a `6737dcd` | ✅ |
| 13 | `6737dcd`, Worker | `docs(readme): use the published repository URL`: una línea del README | ✅ |
| 14 | `ae88cf7`, orquestador | Sólo `docs/challenge.md`: la sección «Actualización del entorno (2026-12-09)» | ✅ |
| 15 | `8113b54`, Planner | Contrato y plan §10, con la NVI retirada y el respaldo sólo para `rv1960` | ✅ |
| 16 | `6191635`…`4269384` (9) | 9 commits, todos del Worker, con lo que dice la fila | ✅ |
| 17 | `c14d91f`, Reviewer | §6 de este archivo: *Aprobado con observaciones*, T-08…T-10 | ✅ |
| 18 | `20f0fc9`, Planner | Contrato y plan §11 | ✅ |
| 19 | `116e1dd`…`0120d5b` (9) | 9 commits del Worker: 7 `fix:` y un `docs(readme)`, cada uno con su hallazgo en el asunto, más `docs(topics)` con `worker-notes.md` | ✅ |
| 20 | `84b4f33` y el commit `docs: record provider-change evidence in AGENTS.md` | Son `84b4f33` y `20216f0`, del orquestador; sólo `docs/challenge.md` y `AGENTS.md`. Un commit no puede citar su propio hash, así que citarlo por el asunto es lo correcto | ✅ |
| 21 | El commit `review: re-verify T-08, T-09, T-10 and the evidence` | Es este commit, con ese asunto exacto | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de este commit hay 63 commits, sin merges. Las filas 0–20 los cubren todos, sin huecos: 37 hasta la fila 11 y 26 en las filas 12–20. La 21 es este commit. Autores: Worker 47, Project Setup 7, Reviewer 5 y Planner 4. En los 12 commits desde `c14d91f` coinciden autor y committer, y todos llevan `Co-Authored-By: Claude Opus 5.5`.
- **Orquestador.** Sus 7 commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`, así que la introducción («no editó código, planes, README ni revisiones») sigue siendo cierta.
- **Párrafos finales.**
  - Ninguna de las dos revisiones (`ae3e553` y `c14d91f`) tuvo bloqueantes.
  - `20f0fc9` precede a las correcciones de T-08…T-10. Para T-09 sólo cambia el plan (§11.2), como dice la fila `plan: decisions for T-08, T-09 and T-10` del historial del contrato (§9).
  - La sección «Actualización del entorno» existe en `docs/challenge.md`.
  - «Todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron» es cierto con este commit para T-01…T-10, F-01 y F-02. T-11 aparece después (§7.8), como pasó con T-06 y T-07 en el primer ciclo.

**Resultado:** los hashes, los rangos, los recuentos y las afirmaciones coinciden con Git.

### 7.7 Ni texto bíblico real ni secretos

- **Texto real.** Tomé en memoria los 33 versículos del paso de compose de §7.4 (646 secuencias de 5 palabras) y los busqué en:
  - los 194 blobs de toda la historia, entre ellos los 43 nuevos desde `c14d91f`;
  - los 66 archivos del árbol;
  - los logs de la API: el contenedor con los valores por defecto, contra los 33 versículos; los dos del proxy, contra los 5 de `soul`, el único tema que pidieron. También busqué fragmentos de 24 caracteres.

  **0 coincidencias.** La salida de las pruebas en vivo sólo tiene referencias, cantidades y longitudes.
- **Secretos.** Las líneas añadidas desde `c14d91f` no tienen claves, tokens, contraseñas, cabeceras `Authorization` ni claves privadas. No hay archivos `.env` en el repositorio.

### 7.8 Hallazgo nuevo

| ID | Severidad | Criterio afectado | Resumen | Estado |
|---|---|---|---|---|
| T-11 | Sugerencia | Contrato §2.3 (garantía de T-08); plan §10.5, L7 | Una doble codificación sin `;` (`&amp;lt`, `&amp;#60`) deja una referencia de carácter (`&lt`, `&#60`) en el `text` de un `200`. | Abierto |

#### T-11 · Una doble codificación sin `;` deja una referencia de carácter en el texto

**Severidad:** Sugerencia.

- Con los datos reales no ocurre: en `RV1960` no hay entidades (plan §10.2, P3), y LT-1 y §7.4 dan 33/33 versículos limpios.
- Una referencia de carácter no puede crear marcado. Un cliente que inserte el texto como HTML vería `<`, no una etiqueta.

**Criterio afectado:**

- Contrato §2.3, garantía de T-08: «el `text` final nunca contiene `<`, `>` ni entidades HTML».
- Plan §10.5, L7, que cuenta `&lt` sin `;` entre las entidades y la doble codificación entre lo que hay que rechazar.

El código sigue la expresión del plan (`&nombre;`, `&#número;` y `&#xhex;`, siempre con `;`). La diferencia está entre esa expresión y la garantía.

**Cómo reproducir:**

1. Con el stub de §7.4, Bible API vacío.
2. bolls.life devuelve `Texto A &amp;lt B` en el primer versículo de cada referencia.
3. `GET /api/v1/topics/soul/verses`.
4. Repetir con `Texto A &amp;#60 B`, `Texto A &amp;#x3c B` y `Texto A &amp;gt B`.

**Resultado esperado:** `502` con `fallback.reason: "invalid_payload"`, como con `Texto A &amp;lt; B` (con `;`), que sí se rechaza.

**Resultado obtenido:** `200`, `provider: "bolls.life"`. El primer versículo queda `Texto A &lt B`, y en las demás variantes, `&#60`, `&#x3c` y `&gt`.

- L4 decodifica una sola vez (`&amp;` → `&`).
- Lo que queda no casa con `entityPattern` (`internal/bolls/clean.go:28`), porque le falta el `;`.
- Un decodificador HTML sí expande esas referencias: las heredadas (`&lt`, `&gt`) y las numéricas también se aceptan sin `;`.
- `cleanProblem`, de LT-1, usa la misma expresión, así que tampoco lo detectaría.

**Corrección sugerida:** el Planner decide entre dos opciones.

- Ampliar L7: rechazar también el texto si `html.UnescapeString(s) != s`, es decir, si queda algo que un decodificador HTML expandiría, con o sin `;`. Se mantiene la expresión actual, que además rechaza `&foo;`. Habría que añadir estos cuatro casos a U-BOL-11 y usar la misma comprobación en `cleanProblem`.
- O acotar el texto del contrato a lo que L7 comprueba: las secuencias `&…;`.

### 7.9 Matriz de aceptación

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ con salvedades | <ul><li>**Con los proveedores reales, `rv1960`:** 5/5 `200` desde bolls.life con las tuplas exactas, también al repetir desde la caché. 16 peticiones a bolls.life, ningún `429` (§7.4). Si bolls.life limitara la tasa, el `502` con `upstreamStatus: 429` está documentado.</li><li>**`nvi`:** el `502` documentado mientras Bible API no tenga datos (§6.1). Con un Bible API sano, `200` `bible-api` (§7.4); el cliente de Bible API no cambia, así que las tuplas iguales a las de `rv1960` de §6.5 siguen valiendo.</li><li>El rango exacto (T-01) se aplica a todo el lote.</li></ul> |
| AC2 | ✅ | Favoritos no cambia: desde `c14d91f` no se tocan `internal/favorites`, `docs/favorites` ni sus tests de integración. Detalle en [`../favorites/review.md`](../favorites/review.md). |
| AC3 | ✅ | E5–E11 como en §6.9. Además, un `429` → `details.fallback.upstreamStatus: 429`, sin reintento (§7.4). |
| AC4 | ✅ | Sin cambios; ver [`../favorites/review.md`](../favorites/review.md). |
| AC5 | ✅ | <ul><li>La suite es estable con `-race` y con carga (§7.3).</li><li>El README describe lo observado (§7.4).</li><li>`gofmt`, `go vet` (también con `-tags live`), `go mod verify` y `go mod tidy -diff`, limpios.</li><li>T-11 es una sugerencia.</li></ul> |

### 7.10 Veredicto

**Aprobado con observaciones.**

- T-08, T-09 y T-10 están corregidos, con evidencia propia.
- T-01…T-07 siguen corregidos. Lo que arreglaron T-02, T-03, T-04 y T-06 no cambia; T-01 se cumple también con el lote; la línea `Remove-Item Env:` de T-05 incluye `FALLBACK_CACHE_TTL`; y el texto de `AGENTS.md` (T-07) coincide con Git (§7.6).
- `docs/challenge.md` coincide con el plan y el contrato, y la sección de evidencia de `AGENTS.md`, con Git.
- Sin bloqueantes. Queda abierta una sugerencia, T-11, sin efecto con los datos reales.
- Favoritos no cambia, así que [`../favorites/review.md`](../favorites/review.md) tampoco.

## 8. Re-verificación de T-11 (2026-12-14)

Revisé tres commits sobre un clon limpio de `edb97c1`:

- `3c0049f`, del Planner: plan §10.5, §11.1, §11.7 y tarea 32; contrato §2.3 y §9;
- `d3e8844`, del Worker: es el código revisado;
- `edb97c1`, del orquestador: sólo `AGENTS.md`.

No hice peticiones a los proveedores reales: el stub, los tests y el router corrieron en local, con texto de marcador. Los scripts estuvieron fuera del repositorio.

### 8.1 T-11 · Corregido (`3c0049f` y `d3e8844`)

**Cambio:** L7 rechaza el texto si contiene `<`, `>` o un `&` seguido de una letra ASCII o de `#` (`&[A-Za-z#]`), con o sin `;`. En `internal/bolls/clean.go` sólo cambian tres cosas: `entityPattern`, su comentario y el mensaje fijo del error. El cuerpo de `cleanText` es idéntico al de `a02f6f2`.

**Cómo lo verifiqué:**

| Prueba | Resultado |
|---|---|
| Mi reproducción de §7.8, a través de la API. Router de producción, montado como en `cmd/api`: `config.LoadFrom`, `topics.LoadCatalog`, `app.NewTopicsService` y `app.NewRouter`. Bible API responde `503`; un stub de bolls.life pone el texto en el primer versículo de cada interior; `FALLBACK_CACHE_TTL=0` | <ul><li>`Texto A &amp;lt B`, `&amp;#60`, `&amp;#x3c` y `&amp;gt`, en los 5 temas: 20 de 20 → `502` con `fallback.reason: "invalid_payload"`. Cada una hace 1 petición a bolls.life, y la respuesta decodificada no tiene ni `<` ni `>`.</li><li>Controles con `soul`: `Texto A & B`, `&, B`, `&1 B` y `&amp; B` → `200` `bolls.life` con el texto exacto (`Texto A & B` en el último). `&amp;lt; B` y `A&B` → `502`.</li></ul> |
| `cleanText` directamente: 31 textos que deben rechazarse | ✅ Los 31: <ul><li>los cuatro de T-11;</li><li>otras referencias que quedan sin `;` tras una decodificación: `&amp;LT`, `&amp;#X3C`, `&amp;amp`, `&amp;nbsp`, `&amp;quot`, `&amp;#39`, `&amp;foo`;</li><li>la triple codificación, con y sin `;`;</li><li>`&foo`, `&foo;`, `A&B`, `&x` al final, `&#` y `&#x`;</li><li>las codificaciones simples que L4 convierte en `<` o `>`;</li><li>los casos de T-08.</li></ul> |
| `cleanText`: 15 textos con un `&` que no empieza una referencia | ✅ Los 15 se aceptan, con el resultado exacto: <ul><li>un `&` ante un espacio, `,`, `.`, una cifra, `;`, otro `&`, `-`, `¿`, U+00A0 o el final;</li><li>`&amp;` y `&amp;,` decodificados;</li><li>combinados con `<i>`, `<br>` y `&nbsp;`.</li></ul> |
| Prueba diferencial: 300 000 textos aleatorios (semilla fija) con etiquetas, entidades, `&`, `#`, `;`, letras, cifras y espacios, limpiados con el código de `a02f6f2` y con el de `d3e8844` | <ul><li>Misma salida: 40 076.</li><li>Mismo tipo de error: 245 951.</li><li>**Rechazados ahora: 13 973**, todos con un `&` seguido de una letra ASCII o de `#` en la salida anterior.</li><li>**Otras diferencias: 0.**</li></ul>El resto de la limpieza no cambia |

Los tests del Worker también pasan. U-BOL-11 añade los 6 casos inválidos y el válido de §11.7. I-T-29 añade la subprueba `double encoding without semicolon`, en los 5 temas.

**Resultado:** **Corregido.**

### 8.2 L7 en el plan, el contrato y el código

| Dónde | Qué dice de L7 |
|---|---|
| Plan: §10.5 (fila L7 y tres ejemplos nuevos), §11.1 (nota) y §11.7 | `<`, `>` o un `&` seguido de una letra ASCII o de `#`, con la expresión `&[A-Za-z#]`. Se acepta un `&` ante un espacio, un signo, una cifra o el final. `A&B` es un falso positivo aceptado |
| Contrato §2.3 («Validación») y §9 | «ni referencias de carácter HTML, con o sin `;` (ningún `&` seguido de una letra o de `#`)». Remite al plan §10.5 para la regla exacta |
| `internal/bolls/clean.go` | `entityPattern` es `&[A-Za-z#]`, junto a `strings.ContainsAny(s, "<>")` |
| `cleanProblem` de `internal/bolls/live_test.go` y de `internal/bibleapi/live_test.go` | La misma expresión: el de bolls usa la del paquete; el de bibleapi, una copia literal |
| README, viñeta «Texto» | «cualquier `<`, `>` o referencia de carácter HTML (un `&` seguido de una letra o de `#`, con o sin `;`)»; `A & B` se conserva |

Coinciden. Hay dos detalles que no cuento como hallazgos:

- **«Letra» frente a «letra ASCII».** El contrato y el README dicen «una letra»; el plan y el código, «letra ASCII». Un `&` seguido de una letra no ASCII (`&é`, `&ñ`, `&Ω`) se acepta tal cual. No es una referencia de carácter, porque todas empiezan por una letra ASCII o por `#`, y ningún decodificador la expande. La garantía («ni referencias de carácter HTML») se cumple, y el contrato remite al plan para la regla exacta. Si el Planner vuelve a tocar §2.3, puede añadir «ASCII».
- **M-T-7.** Su fila del README sigue diciendo «sin `<`, `>`, entidades ni dobles espacios». Un `200` ya no puede llevar ninguna referencia, así que lo que comprueba M-T-7 no cambia.

§11.7 recoge una petición en vivo del Planner (33 versículos, ningún `&`). No la repetí, porque esta ronda no pedía peticiones en vivo. LT-1 usa la misma definición y avisaría de un falso positivo con los datos reales.

### 8.3 Regresión

En `golang:1.27` (go1.27.5), sobre la copia limpia y antes de añadir nada mío:

- **Estático:**
  - `gofmt -l .`: 0 archivos;
  - `go vet ./...` y `go vet -tags live ./...`: sin errores;
  - `go build ./...`: sin errores;
  - `go mod verify`: todos los módulos verificados.
- **Suite completa:** una ejecución de `go test -race -count=1 ./...`:
  - 10 paquetes ok;
  - 165 tests de primer nivel: 165 aprobados, 0 fallidos y 0 saltados;
  - 126 subtests, uno más que en §7.3 (el nuevo de I-T-29);
  - ninguna carrera.

### 8.4 Evidencia del ciclo en `AGENTS.md` (`edb97c1`)

| # | En la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 20 | `84b4f33` y `20216f0`, orquestador | Project Setup: `docs: record that bolls.life withdrew NVI and rate-limits requests` y `docs: record provider-change evidence in AGENTS.md`, con lo que dice la fila (§7.5 y §7.6) | ✅ |
| 21 | `a02f6f2`, Reviewer | `review: re-verify T-08, T-09, T-10 and the evidence`: §7 de este archivo, con T-08…T-10 corregidos y la sugerencia T-11 | ✅ |
| 22 | `3c0049f`, Planner | `plan: decision for T-11`: plan §10.5, §11.1, §11.7 y tarea 32; contrato §2.3 y §9 | ✅ |
| 23 | `d3e8844`, Worker | `fix(bolls): reject character references without ';' (T-11)`, que cita T-11. Añade los casos nuevos a U-BOL-11 e I-T-29 | ✅ |
| 24 | El commit `docs: record T-11 evidence in AGENTS.md` | Es `edb97c1`, del orquestador, y sólo toca `AGENTS.md`: los hashes de las filas 20 y 21, las filas 22–25 y los párrafos finales | ✅ |
| 25 | El commit `review: re-verify T-11 and the evidence` | Es este commit, con ese asunto exacto | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de este commit hay 67 commits, sin merges, y las filas 0–24 los cubren todos: 37 hasta la fila 11, 26 en las filas 12–20 y 4 en las filas 21–24. La 25 es este commit. Autores: Worker 48, Project Setup 8, Reviewer 6 y Planner 5. En los tres commits nuevos coinciden autor y committer, y todos llevan `Co-Authored-By: Claude Opus 5.5`.
- **Filas 24 y 25.** Citan su commit por el asunto, que es lo correcto: un commit no puede contener su propio hash.
- **Orquestador.** Sus 8 commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`.
- **Párrafo final.**
  - «No hubo ninguno en ninguna revisión ni re-verificación»: cierto para las revisiones `ae3e553` y `c14d91f`, para las re-verificaciones `18fa08b`, `8169e48`, `63d6f1b` y `a02f6f2`, y para esta.
  - T-11 figura entre las correcciones que pasaron antes por el Planner: `3c0049f` es anterior a `d3e8844`.
  - «Las filas 14–25 son un segundo ciclo completo»: cierto.
  - «Todos los hallazgos … se corrigieron y se re-verificaron»: con este commit, cierto para T-01…T-11, F-01 y F-02.

**Resultado:** los hashes, los recuentos y las afirmaciones coinciden con Git.

### 8.5 Ni texto bíblico real ni secretos

- **Texto real.** Las 104 líneas que añaden los tres commits son código, comentarios, prosa del plan y texto de marcador (`Texto …`, `[RV1960] Texto de prueba …`). La única mención a datos reales (§11.7) da cantidades, no texto.
- **Secretos.** Ninguna de esas líneas tiene claves, tokens, contraseñas, cabeceras `Authorization` ni claves privadas.
- **Mis pruebas.** Sólo usaron texto de marcador y no hicieron peticiones a los proveedores reales.

### 8.6 Veredicto

**Aprobado.**

- T-11 está corregido, con evidencia propia, y nada más cambió en la limpieza.
- El plan, el contrato y el código coinciden en L7.
- La suite completa pasa con `-race`.
- La sección de evidencia de `AGENTS.md` coincide con Git.
- No hay hallazgos nuevos. T-01…T-11, F-01 y F-02 están corregidos, sin bloqueantes. La matriz de §7.9 sigue valiendo, ya sin la sugerencia T-11 en AC5.
- Favoritos no cambia, así que [`../favorites/review.md`](../favorites/review.md) tampoco.

## 9. Revisión de NVI con YouVersion (2026-12-17)

Revisé 15 commits sobre un clon limpio de `a2508e4`:

- `461c114`, del orquestador: «Actualización del entorno (2026-12-15)» de `docs/challenge.md`, con la decisión del usuario;
- `2ff62e4`, del Planner: contrato y §12 del plan (D18–D31, tareas 33–43);
- `bb8ca40`…`a2508e4`, del Worker (13 commits): código, tests, README y `worker-notes.md` (Y-D1…Y-D19).

Empecé el 2026-12-17 y terminé el 2026-12-18. No hice ninguna petición a `api.youversion.com` ni a los otros proveedores reales, y no leí el `.env` del usuario ni usé su clave. Mis pruebas usaron claves inventadas y texto de marcador, y los scripts estuvieron fuera del repositorio.

### 9.1 El plan frente a la decisión del usuario

| Decisión del usuario (`461c114`) | Dónde la cubre | Valoración |
|---|---|---|
| YouVersion sirve `nvi` cuando Bible API falla. Bible API sigue siendo la principal, y bolls.life, el respaldo de `rv1960`. Nunca otra traducción como `nvi` | D18–D20; contrato §2.3 | ✅ |
| La clave es secreta: sólo del entorno, y nunca en el repositorio, los logs ni las respuestas. Sin clave, `nvi` mantiene el error documentado | D20, D27, D28; contrato §2.3 y §6 | ✅ |
| Condiciones de YouVersion: mostrar la atribución y seguir sus reglas de caché | D22, D25 (C1–C7); contrato §2.3 | ✅ |
| Ningún texto bíblico real en el repositorio | D29; fixtures de §12.6 | ✅ |

- **Documentación de YouVersion.** Comparé §12.2 con las páginas públicas de `developers.youversion.com` (referencia de Bibles, *Error Codes* y *API Usage*), sin clave. Coinciden en las rutas, `format=text` por defecto, el `id` canónico, `copyright` y `promotional_content`, el `429` en texto plano con `Retry-After` en segundos y la caché según `Cache-Control`. La guía no dice si el formato texto lleva números de versículo; LT-5 lo comprueba.
- **Redirecciones.** La guía pide seguir `301` y `308`. El plan no las sigue (D23, D27), porque Go reenviaría la clave al destino. Es la decisión correcta, y si aparece una, el `502` lleva su código.
- **Desviaciones del Worker.** Y-D1…Y-D18 no contradicen el plan ni el contrato. Y-D19 sí cambia lo que dice el plan (§9.5).

### 9.2 El código frente al plan

| Prueba | Resultado |
|---|---|
| La API con el montaje de producción (`config.LoadFrom`, `topics.LoadCatalog`, `app.NewTopicsService`, `app.NewRouter`). YouVersion es un stub mío; Bible API y bolls.life, el proveedor falso del repositorio | ✅ 123 de 123 casos: <ul><li>**Los 5 temas en `nvi`:** `200`, `"provider":"youversion"` con `attribution` justo detrás y las tuplas exactas del catálogo. 6, 7, 6, 12 y 7 peticiones (38): primero los metadatos, como mucho 4 a la vez y 1 por referencia. Cada petición lleva sólo las 3 cabeceras de §12.4.4, sin la clave en la URL.</li><li>**`rv1960`:** nunca va a YouVersion. Bible API y bolls.life no llevan `attribution`.</li><li>**Estados:** `401`, `403`, `404`, `412`, `422`, `304` y cuatro `5xx` → `upstream_status` con su código, tras 1 sola petición. Un `403` en los versículos → como mucho 1 petición por referencia.</li><li>**Redirecciones:** `301`, `302`, `303`, `307` y `308` → `upstream_status`. El servidor de destino recibe 0 peticiones.</li><li>**`429`:** `Retry-After: 30` → `retryAfter: 30`, y la siguiente `nvi` falla sin ninguna petición; `rv1960` sigue igual. `999999` → `86400`. Sin esa cabecera, o con seis valores no válidos (`0`, `1.5`, una fecha…) → ni pausa ni `retryAfter`. Nuestra respuesta nunca lleva la cabecera `Retry-After`.</li><li>**Respuestas no válidas:** 23 cuerpos de versículo y 15 de metadatos → `invalid_payload`. Si fallan los metadatos, no se pide ningún versículo. Con `copyright` vacío, `null` o ausente, se usa `promotional_content`.</li><li>**Plazo y red:** con 50 ms de plazo, responde en 53 ms. Conexión rechazada y conexión colgada → `network`.</li><li>**Inactivo:** sin clave, con la clave en blanco, con `YOUVERSION_ENABLED=false` y con `FALLBACK_ENABLED=false` → el `502` documentado y 0 peticiones.</li><li>**Caché:** 27 combinaciones de `Cache-Control`, `Age` y `Vary`, según C1–C7. Los errores no se guardan, y la caché se lee antes que la pausa.</li></ul> |
| Regresión: los binarios de `e3b0376` (antes de este ciclo) y de `a2508e4`, con 6 configuraciones en las que YouVersion no interviene y 19 peticiones en cada una | ✅ 114 pares de respuestas idénticas: estado, cabeceras (salvo `Date`) y cuerpo |
| L5–L7 en `provider.PlainText`: la limpieza de bolls.life antes y después, con 300 000 textos aleatorios (semilla fija) | ✅ Mismo texto y mismo error en todos |
| Caché con los binarios reales y el proveedor falso, dos pasadas de los 5 temas | ✅ Sin `Cache-Control`: 38 y 38 peticiones. Con `public, max-age=60`: 34 y 0. Con `private, max-age=60`: 38 y 38 |
| Compose con mi propio proyecto, otros puertos y una clave inventada en `.env` | ✅ <ul><li>Arranca con `youversion=on`.</li><li>`403` y `401` → 1 petición por intento.</li><li>`429` → 1 petición en total, con `retryAfter` `30` y después `26`.</li><li>`YOUVERSION_ENABLED=false` con clave → arranca con `youversion=off youversionOff=disabled`, y `nvi` da el `502` de antes sin ninguna petición a YouVersion.</li><li>**Una salvedad:** la primera petición tras construir las imágenes dio `502` con `fallback.reason: "timeout"`. Docker estaba atascado en ese momento: un healthcheck que va cada 10 s llegó 13 s tarde, en un PC con muy poca memoria libre (0,4 GB, medidos poco después). No se repitió en 14 arranques: 14 de 14 primeras peticiones dieron `200`, en 0,2–2,2 s. Es el error documentado, no un defecto.</li></ul> |
| Los 66 códigos USFM | ✅ Son los estándar y van en orden |
| Pruebas en vivo, con la etiqueta `live` pero contra el proveedor falso, sin red y con una clave inventada | ✅ LT-5: sin clave se salta, `200` pasa con 2 peticiones, `401` y `404` fallan, `403` y `429` se saltan. LT-4: 38 peticiones con `200`; un `403` sólo salta la mitad `nvi`. No imprimen la clave, la atribución ni el texto |

### 9.3 La clave no se filtra

| Dónde | Cómo lo comprobé | Resultado |
|---|---|---|
| Tipo `secret.Secret` | 474 salidas: 25 formatos de `fmt`, `log`, `slog` en texto y JSON, `encoding/json`, `encoding/xml` y plantillas. La clave iba suelta, en un puntero, una lista, un mapa, un error y un campo exportado o no exportado | 0 fugas. En producción, sólo la línea que pone la cabecera lee el valor (`internal/youversion/client.go:193`) |
| Configuración | 83 casos. Entre ellos, 10 claves no válidas y 8 variables erróneas junto a una clave válida | El error de la clave la nombra sin mostrar nada de ella, y los demás errores no la mencionan. Imprimir todo el `Config` tampoco la muestra |
| Log de arranque | Los cuatro estados de YouVersion, en texto y JSON. Activo, sin clave y desactivado, también en contenedores | `on`, u `off` con su motivo; nunca la clave |
| Respuestas, errores y logs | 153 respuestas y 57 KB de log con errores de YouVersion que llevan un texto testigo, más los logs de compose | Ni la clave, ni el cuerpo del error, ni texto de versículos |
| Cabecera | Contador en Bible API, en bolls.life y en el destino de las redirecciones | Sólo la recibe `YOUVERSION_BASE_URL`, y nunca va en la URL |
| Contexto de Docker | `docker build` con claves inventadas en `.env`, `.env.local` y `.env.production` | Ninguno entra en `/src`, y la imagen final no tiene archivos `.env*`. Uno en una subcarpeta sí entra en la etapa de compilación: T-13 |
| `.env.example` y Git | Archivo, `.gitignore` y los 15 commits | `YOUVERSION_APP_KEY=` está vacía. Ningún `.env` está versionado, ni lo estuvo. Los commits sólo contienen claves de prueba (`clave-de-prueba` y la del canario) |

### 9.4 Ninguna otra traducción como `nvi`

- **Configuración:** `128`, `2664` y `1637` arrancan. Otros 19 valores terminan el proceso, también con YouVersion inactivo.
- **Metadatos con otro `id`:** `invalid_payload`, sin pedir ningún versículo. Incluye `2664` o `1637` cuando la edición es `128`, y al revés.
- **Versículo con otro `id`** (otro número de versículo, un rango, otro libro, en minúsculas): `invalid_payload`.
- **Reparto:** YouVersion sólo acepta `nvi`, y bolls.life sólo `rv1960`.

La respuesta de un versículo no dice de qué edición viene. La garantía depende de la URL pedida y del `id` de los metadatos, y con la lista cerrada de D18 es suficiente.

### 9.5 Y-D19: errores de red con un servidor que cuelga

**¿Es correcto el argumento? Sí.** Al cerrar un servidor `httptest`, su puerto queda libre al momento, y otro test en paralelo puede recibirlo.

| Experimento | Resultado |
|---|---|
| Cerrar un servidor y abrir otro en el mismo puerto, 500 veces | 498 veces el puerto estaba libre al momento, y en las 498 respondió el servidor nuevo: `upstream_status` `404` en lugar de `network` |
| Los tests de red de `d3a1d99` (servidor cerrado), 2100 ejecuciones con un programa que abre y cierra servidores a la vez | 8 fallos: `app` 4, `youversion` 2, `bolls` 1 y `bibleapi` 1. Todos porque otro servidor respondió |
| Los mismos tests en `a2508e4` (`hangUpServer`) | 0 fallos de 2100 |

**¿Sigue cubriendo AC3 y el tipo `network`? Sí.** En los tres clientes, cualquier error de transporte que no sea el plazo va a la misma rama y da `network`. La conexión colgada pasa por ella, igual que la rechazada. Lo único que ya no se prueba es una conexión **rechazada**, el caso habitual cuando el proveedor está caído. La probé aparte contra `http://127.0.0.1:1`: 200 de 200 peticiones a la API con cada uno de los tres proveedores dan `502` con `network`. Ese puerto nunca se asigna a un servidor abierto con el puerto `0`, así que no sufre la carrera: 2000 de 2000 con el mismo programa en marcha.

La recomendación está en T-12.

### 9.6 Suite y análisis estático

En `golang:1.27` (go1.27.5), sobre el clon limpio y sin red:

- `gofmt -l .`: 0 archivos. `go vet ./...`, también con `-tags live`, `go mod verify` y `go mod tidy -diff`: limpios.
- `go test -race -count=1 ./...`: 13 paquetes ok y 203 tests de primer nivel: 203 aprobados, 0 fallidos y 0 saltados. Otros 137 subtests aprobados. Ninguna carrera.
- README: los dos modos de cargar el `.env` (bash y PowerShell) funcionan. Las pruebas manuales sin red dan en Docker lo que dice la tabla: M-T-19, M-T-20 (`403`, `401` y `429`), M-T-21, la primera parte de M-T-23 y M-T-24. En M-T-23 usé el proveedor falso en lugar de los reales.

### 9.7 Ni texto bíblico real ni secretos

Busqué vocabulario bíblico en todas las líneas añadidas. Las coincidencias son «cuerpo» (de una respuesta HTTP), «vida» (de una entrada de caché), el nombre `Amós` y la lista de palabras de la búsqueda del propio Worker. Las cadenas largas son mensajes de error y JSON con marcadores. El proveedor falso construye su texto con el nombre del libro y la referencia.

### 9.8 Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado |
|---|---|---|---|---|
| T-12 | No bloqueante | AC5; plan §7, §10.7 y §12.6 | El plan prueba los errores de red con un servidor cerrado, y los tests usan uno que cuelga la conexión (Y-D19). | Abierto: decide el Planner |
| T-13 | Sugerencia | Contrato §2.3, fila «Clave»; plan D28 | `.dockerignore` sólo excluye el `.env` de la raíz. | Abierto |
| T-14 | Sugerencia | Contrato §6, `YOUVERSION_BASE_URL`; plan D27 | La validación deja pasar por `http` dos formas raras de un host no local. | Abierto |

#### T-12 · El plan dice «servidor cerrado» y los tests usan uno que cuelga (Y-D19)

**Severidad:** No bloqueante. Los tests mejoran y AC3 sigue cubierto; es el plan el que ya no describe lo que hacen.

**Cómo reproducir:** `grep -n cerrado docs/topics/plan.md` encuentra U-API-7 (§7.1), I-T-13 (§7.2), U-BOL-9 (§10.7.1), U-YV-7 (§12.6.1) e I-T-36 (§12.6.2). I-F-8, en §5.2 del plan de favoritos, dice «cerrado (o base URL inválida)». `grep -rn hangUpServer internal` encuentra los 8 tests que usan el otro servidor; también U-API-10 e I-T-39.

**Resultado esperado:** el plan y los tests describen la misma prueba.

**Resultado obtenido:** el plan pide un servidor cerrado, y los tests usan uno abierto que cierra cada conexión sin responder.

**Corrección sugerida:**

- **Adoptar `hangUpServer` en el plan:** cambiar «servidor cerrado» por «servidor que cierra la conexión sin responder» en esas filas, con el motivo de Y-D19. No volver al servidor cerrado.
- **Opcional:** añadir a U-API-7, U-BOL-9 y U-YV-7 un caso de conexión rechazada contra un puerto fijo y reservado, como `http://127.0.0.1:1`. Recupera el caso que se perdió, sin la carrera.

#### T-13 · `.dockerignore` sólo excluye el `.env` de la raíz

**Severidad:** Sugerencia. En el flujo documentado no pasa nada: la clave va en el `.env` de la raíz, que Docker ignora, y Compose sólo lee ése.

**Cómo reproducir:**

1. En una copia del repositorio, crear `cmd/api/.env` con una clave inventada.
2. `docker build --target build -t rv-build .`
3. `docker run --rm --entrypoint find rv-build /src -name ".env*"`

**Resultado esperado:** nada, como con `.gitignore`, cuyos patrones `.env` y `.env.*` valen en cualquier carpeta.

**Resultado obtenido:** `/src/cmd/api/.env`. Queda en la etapa y en la caché de compilación locales; la imagen final no lo lleva.

**Corrección sugerida:** añadir `**/.env` y `**/.env.*` a `.dockerignore`.

#### T-14 · La validación deja pasar por `http` dos formas raras de un host no local

**Severidad:** Sugerencia. Hace falta que el operador escriba una URL muy poco común.

**Criterio afectado:** contrato §6: `http` sólo hacia `localhost`, una IP de loopback o un nombre sin puntos, «para que la clave nunca viaje sin cifrar fuera de la máquina».

**Cómo reproducir:** arrancar con una clave y con cada una de estas `YOUVERSION_BASE_URL`:

1. `http://[fe80::1%25eth0]:8081`, una IPv6 de enlace local con zona. También `http://[2001:db8::1%25x]`.
2. `http://example。com`, con el punto ideográfico U+3002.

**Resultado esperado:** el proceso termina con un error, como con `http://[2001:db8::1]` y `http://example.com`.

**Resultado obtenido:** el proceso arranca con `youversion=on` en los tres casos. `net.ParseIP` no entiende las zonas, y ninguna de las dos formas contiene un `.` ASCII, así que cuentan como «nombre sin puntos» (`localHost`, `internal/config/config.go:215`). Con la segunda, el cliente resuelve `example.com` y envía la clave por `http`; lo comprobé en un contenedor sin red, con ese nombre apuntando a la propia máquina.

**Corrección sugerida:** leer la IP con `netip.ParseAddr`, que admite zonas, y exigir que un nombre sin puntos sólo tenga letras ASCII, cifras, `-` o `_`. Añadir los dos casos a U-CFG-6.

### 9.9 Observaciones

No son hallazgos:

- **Favoritos.** Un favorito guarda para siempre el texto que envía el cliente, también el de YouVersion, y sin su atribución. El plan lo deja como punto abierto para el usuario (§12.3): la guía de YouVersion dice que el texto se licencia para mostrarlo, no para guardarlo de forma permanente. Conviene mirar qué dice la licencia de Biblica al aceptarla en el Portal. El contrato (§2.3) ya pide mostrar la atribución a quien muestre ese texto.
- **Nombres sin puntos.** `http://nas:8081` también pasa, y puede ser otro equipo de la red local. El contrato lo admite expresamente, pero su motivo promete un poco más que la regla.

El código y el plan de favoritos no cambian. Sólo cambia una línea de I-F-8, por Y-D19, así que [`../favorites/review.md`](../favorites/review.md) sigue igual.

### 9.10 Pendiente del orquestador

LT-4 en `nvi`, LT-5, M-T-22 y la segunda parte de M-T-23 necesitan la clave real. Están bloqueadas, no fallidas: falta aceptar la licencia de Biblica, y las tres ediciones de la NVI seguían respondiendo `403` el 2026-12-18 a las 06:55, según el orquestador. Mientras tanto, `nvi` responde el `502` documentado con `upstreamStatus: 403`.

Confirmarán tres cosas que ningún stub puede confirmar:

- que `content` llega sin marcado y sin el número del versículo;
- que `copyright` o `promotional_content` es texto sin marcado; si no, todo `nvi` daría `502` (D22);
- que los 33 versículos del catálogo existen por separado en la edición; si no, su tema daría `502` con un `404`.

### 9.11 Matriz de aceptación

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ con salvedades | <ul><li>**`rv1960`:** idéntico a antes de este ciclo (§9.2).</li><li>**`nvi`:** `200` desde YouVersion con las tuplas exactas de los 5 temas, con mi stub y con el proveedor falso. Con datos reales, pendiente (§9.10).</li></ul> |
| AC2 | ✅ | Favoritos no cambia (§9.9) |
| AC3 | ✅ | Los errores de YouVersion llegan a `details.fallback` como pide el contrato §5, y los errores de red siguen cubiertos (§9.5) |
| AC4 | ✅ | Sin cambios |
| AC5 | ✅ con observaciones | La suite pasa con `-race`, y el README y Docker hacen lo que dicen. El plan y los tests difieren en los errores de red (T-12) |

### 9.12 Veredicto

**Aprobado con observaciones.**

- El plan cumple la decisión del usuario, y el código cumple el plan y el contrato.
- La clave no se filtra por ninguna de las vías que probé, y ninguna otra traducción puede salir como `nvi`.
- Sin YouVersion, las respuestas son idénticas a las de antes.
- Sin bloqueantes. Quedan abiertos T-12 (no bloqueante), que decide el Planner, y T-13 y T-14 (sugerencias).
- Las pruebas en vivo con la clave real están pendientes del orquestador.

## 10. Revisión de la NVI con API Biblia en español, primera fase (2026-12-20)

Revisé 15 commits sobre un clon limpio de `3ca2112`:

- `e9b2abb`, del orquestador: «Actualización del entorno (2026-12-18)» de `docs/challenge.md`, con la decisión del usuario;
- `bc2a4db` y `d8a8d1e`, del Planner: §13 (T-12, T-13 y T-14) y §14 (D32–D42, tareas 48–56) del plan, con los cambios del contrato;
- `96f7a02`, `49723b0`, `ff19d9b`, `4ee7729` y `15e491b`, del Worker: las correcciones de T-12, T-13 y T-14;
- `800427d`…`3ca2112`, del Worker (7 commits): las tareas 48–53.

Es la primera de dos fases; §10.8 dice qué falta. En `3ca2112` la API todavía no usa el proveedor nuevo (tarea 54). Por eso mis pruebas montan a mano el router, el servicio y los clientes reales, en el orden que pide §14.4.6 del plan, contra stubs míos.

No hice ninguna petición a los proveedores reales. La única comprobación en vivo que cito es del orquestador (T-15). Usé claves inventadas y texto de marcador, y los scripts estuvieron fuera del repositorio.

### 10.1 El plan frente a la decisión del usuario

| Decisión del usuario (`e9b2abb`) | Dónde la cubre | Valoración |
|---|---|---|
| API Biblia en español sirve `nvi`, sin clave, cuando falla Bible API. Bible API sigue siendo la principal, y bolls.life, el respaldo de `rv1960` | D32, D33 y D42; contrato §2.3 y §6 | ✅ |
| YouVersion queda como opción para quien tenga clave y licencia | D33: va primero si está activo, y ningún fallo suyo impide el respaldo siguiente | ✅ |
| La respuesta en `nvi` muestra el crédito de la NVI | D36; contrato §2.3 | ✅ |
| Nunca otra traducción como `nvi`, y ningún texto bíblico real en el repositorio | D34, D35 y D39; contrato §2.3 | ✅ con una salvedad: la regla contra un aviso repetido no protege siempre a los cinco temas, como dice D34 (T-15) |

### 10.2 T-12, T-13 y T-14 · Corregidos

| Hallazgo | Commits | Cómo lo comprobé |
|---|---|---|
| T-12 | `bc2a4db` y `96f7a02` | <ul><li>**El plan y los tests dicen lo mismo.** La regla R5 (§13.1) pide una conexión cortada por un servidor que sigue abierto, o una rechazada en el puerto 1. Eso hacen los tests de los cuatro clientes, y ningún test usa ya la URL de un servidor cerrado. El plan de favoritos (I-F-8) también lo recoge.</li><li>**El caso nuevo sirve.** Cambié los clientes de Bible API, bolls.life y YouVersion para que tomaran una conexión rechazada por un `timeout`: en los tres falla su test de red.</li><li>**Sin fallos intermitentes.** Los tests de red de los cuatro clientes, 200 veces con `-race` mientras otro programa abría y cerraba 230 555 servidores: 0 fallos.</li></ul> |
| T-13 | `bc2a4db`, `49723b0` y `15e491b` | En una copia limpia con 9 archivos de claves inventadas, en la raíz y hasta 4 carpetas más abajo, ninguno entra en el contexto de Docker; los dos `main.go`, sí. El contrato (§6) y el README lo cuentan igual, también que Docker ignora `.env.example`. |
| T-14 | `bc2a4db` y `ff19d9b` | <ul><li>**Los pasos de §9.8, con el programa real y una clave inventada:** las tres URLs terminan el proceso con un error que nombra la variable y no muestra la clave. Lo mismo las otras formas de la tabla de §13.3, `example.com` y `[2001:db8::1]`.</li><li>**Siguen valiendo** `localhost`, `127.0.0.1`, `[::1]`, `fakeprovider`, `fake_provider-2` y `nas`.</li><li>**Con más hosts, sobre la configuración:** 10 válidos y 32 no válidos por `http`, con puerto y sin él, dan lo esperado. Por `https` valen los 5 que probé.</li></ul> |

### 10.3 El código frente al plan

| Prueba | Resultado |
|---|---|
| Validación de las respuestas: 62 cuerpos míos contra el cliente | ✅ con observaciones. Los 34 que tienen una respuesta correcta clara la dan: un `id` de otro idioma, en mayúsculas, con un rango o con una letra cirílica; números de otro tipo; JSON con otra forma; cuerpos de más de 1 MiB; y un número inicial de otro versículo. Los otros 28 son T-16 |
| Los fallos de YouVersion: 53 formas, con los 5 temas. Son 20 estados (en todas las peticiones o sólo en los versículos), `429` con `Retry-After`, conexión cortada, cuerpos no válidos, otra edición, o sólo el último versículo de cada tema | ✅ Las 265 respuestas son `200` de `spanish-bible-api`, con las tuplas exactas, el crédito fijo y nada de YouVersion. Son 4 peticiones por tema a la API nueva, y la clave nunca le llega |
| Plazos, pausa y cancelación | ✅ <ul><li>Con YouVersion bloqueado hasta su plazo de 150 ms y una API nueva que tarda 700 ms, `200` en 860 ms.</li><li>Durante una pausa de YouVersion, 0 peticiones a YouVersion, y la NVI sigue.</li><li>Si el cliente se va mientras responde un proveedor, no se pregunta a ningún respaldo más.</li></ul> |
| Fallan todos: 16 fallos de la API nueva, con YouVersion activo y sin él | ✅ En los 32 casos, el error es el de Bible API y `details.fallback` describe sólo el último intento, con su `upstreamStatus`, `retryAfter` o `timeout`. Si Bible API da `504`, sigue siendo `504`. `rv1960` sigue en bolls.life |
| Crédito: 120 respuestas, con Bible API sana o sin datos y con YouVersion activo o fallando | ✅ `attribution` va en las 40 de `nvi` y en ninguna de las 80 de `rv1960`, tampoco en las que salen de la caché de bolls.life. Con Bible API sana, 0 peticiones a los respaldos |
| Paso a `internal/upstream`: el cliente de YouVersion de `50c4624` frente al de `3ca2112`, con un reloj falso y respuestas aleatorias (semilla fija) | ✅ En 6000 pasos, los mismos resultados, errores y peticiones. 800 000 cabeceras `Cache-Control` y `Retry-After` se leen igual. Sus tests no cambian desde `15e491b` |
| Concurrencia del cliente nuevo, con `-race`: 60 goroutines durante 12 s, con fallos, plazos y cancelaciones al azar | ✅ 21 208 respuestas, ninguna equivocada, y 4466 fallos provocados. Nunca más de 4 peticiones a la vez, y ningún turno perdido. Tras un `429` con `Retry-After` en una ráfaga de 20 llamadas salen como mucho 4 peticiones, en 40 repeticiones |
| Los 66 códigos OSIS | ✅ Son los estándar y van en orden |

### 10.4 Suite y análisis estático

En `golang:1.27` (go1.27.5), sobre el clon limpio y sin red:

- `gofmt -l .`: 0 archivos. `go vet ./...`, también con `-tags live`, `go mod verify` y `go mod tidy -diff`: limpios.
- `go test -race -count=1 ./...`: 15 paquetes ok y 234 tests de primer nivel: 234 aprobados, 0 fallidos y 0 saltados. Otros 137 subtests aprobados. Ninguna carrera.
- Los 29 tests que el plan pide para las tareas 48–53 existen.
- **¿Detectan los tests un error?** Hice 113 cambios, uno cada vez, en el código de las tareas 46 y 48–53. Los tests detectan 104. De los otros 9:
  - 3 son T-17;
  - 2 no cambian el comportamiento;
  - 3 no se pueden dar con los respaldos que define el plan;
  - 1, que un `429` de YouVersion corte la cadena, lo prevé I-T-43, de la tarea 54.

### 10.5 Ni texto bíblico real ni secretos

Busqué vocabulario bíblico en todas las líneas añadidas: las dos únicas coincidencias son «elegida» y «elegido», en el plan. Las claves son de prueba (`clave-de-prueba` y `clave-inventada`). La única cadena con forma de correo es una URL de ejemplo con credenciales, en el plan, así que el correo que muestra la especificación de la API no está.

### 10.6 Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado |
|---|---|---|---|---|
| T-15 | No bloqueante | Plan D34, D37 y §14.7; contrato §2.3 | Si la API retira la NVI y pone un aviso, el aviso puede salir como texto en un `200`, durante 4 h como mucho. | Abierto |
| T-16 | Sugerencia | Plan D35; contrato §2.3, fila «Texto» | Los restos de un segundo número se aceptan: `16 17Texto` sale como `17Texto`. | Abierto |
| T-17 | Sugerencia | AC5; plan §14.4.5, U-SB-9, U-SB-11 y U-SB-12 | Tres ramas del cliente nuevo no tienen test. | Abierto |

#### T-15 · Un aviso de traducción retirada puede salir como texto de la NVI

**Severidad:** No bloqueante. Con las respuestas que la API da hoy no ocurre, y ningún criterio de aceptación falla. Pero es justo el caso que D34 quiere cubrir, y ya pasó con bolls.life.

**Criterio afectado:** plan D34 («Los cinco temas tienen al menos un rango, así que la regla protege a los cinco») y §14.7 (ningún `200` de `nvi` trae «un aviso repetido»); contrato §2.3, fila «Validación».

**Causa:** la regla compara los textos de una misma respuesta (`decode`, `internal/spanishbible/client.go:261`). Una referencia de un solo versículo no tiene con qué compararse. El rango del tema sólo la protege si los dos se piden a la vez, y cada URL caduca a su hora, en nuestra caché y en la CDN.

**Cómo reproducir:**

1. Bible API sin datos y YouVersion inactivo. La API nueva es un stub que responde bien, con `Cache-Control: public, max-age=14400`. A las referencias de un solo versículo les añade `Age: 14399`, es decir, les queda 1 s.
2. Pedir los cinco temas con `version=nvi`: `200`.
3. Pasado 1 s, el stub pone el mismo aviso en todos los versículos (`16Aviso…`), como si la API hubiera retirado la NVI.
4. Pedir otra vez los cinco temas.

Da lo mismo sin nuestra caché, si el stub responde el texto antiguo a los rangos y el aviso a los versículos sueltos. Así respondería la CDN.

**Resultado esperado:** `502` con `fallback.reason: "invalid_payload"`. Es lo que dan los cinco temas cuando no hay nada guardado.

**Resultado obtenido:** `200`, con el aviso como texto:

| Tema | Versículos que son el aviso |
|---|---|
| `soul` | 3 de 5 |
| `election` | 2 de 6 |
| `baptism` | 3 de 5 |
| `holy-supper` | ninguno: todas sus referencias son rangos |
| `clothing` | 2 de 6 |

Dura hasta que caduca el rango, 4 h como mucho. Además, si la API repone la NVI, el aviso sigue saliendo hasta que caduca su entrada (es el límite que acepta D37).

**Corrección sugerida:** pedir siempre al menos dos versículos, para que cada respuesta se compruebe a sí misma. Para Juan 15:16, pedir `15:15-16`; para un versículo 1, `1-2`. Se validan los dos y se devuelve sólo el pedido.

- Sigue siendo una petición por referencia.
- Lo probé en una copia: los cuatro temas afectados dan `502`, y la NVI vuelve en cuanto la API la repone, porque un aviso nunca se guarda. El límite de D37 desaparece.
- El riesgo era que la NVI omita o una algún versículo vecino. El orquestador lo comprobó en vivo el 2026-12-20, con 10 peticiones: las 10 referencias de un solo versículo, pedidas con el versículo anterior, llegan exactas y limpias.
- Comparar los textos de todo el tema no basta: no ve el aviso cuando sólo ha caducado un versículo suelto.

#### T-16 · Se aceptan los restos de un segundo número

**Severidad:** Sugerencia. Con el formato de hoy (`16Texto`) no ocurre.

**Criterio afectado:** plan D35 (dos versículos unidos → `invalid_payload`); contrato §2.3, fila «Texto» (un número inicial de otro versículo → `invalid_payload`).

**Cómo reproducir:** con el mismo montaje, el stub pega dos números en `cleanText`, el del versículo y el siguiente: `7 8Texto` en el versículo 7. Pedir `soul` con `version=nvi`.

**Resultado esperado:** `502` con `invalid_payload`, como con `7-8Texto`.

**Resultado obtenido:** `200`, y el texto empieza por `8`. En total encontré 28 cuerpos así. Para el versículo 16:

| Forma | Ejemplos |
|---|---|
| Otro número detrás | `16 17Texto`, `16 16Texto` |
| Dos versículos unidos con otro separador | `16,17`, `16—17`, `16/17`, `16 - 17`, `16 y 17` |
| El número escrito de otra forma | `[16]`, `(16)`, `¹⁶`, `１７` |
| Restos de un separador | `16. Texto` sale como `. Texto` |

**Corrección sugerida:** tras quitar el número, una cifra antes de la primera letra → `invalid_payload`. Rechaza 20 de los 28, y los tests de `spanishbible` siguen pasando. De los otros 8, 4 sólo dejan un signo o una letra, y 4 llevan letras antes de la cifra.

#### T-17 · Tres ramas del cliente nuevo no tienen test

**Severidad:** Sugerencia. Las tres funcionan bien hoy; lo comprobé. Pero un cambio podría romperlas sin que ningún test avisara.

**Criterio afectado:** AC5; plan §14.4.5, y los tests U-SB-9, U-SB-11 y U-SB-12.

**Cómo reproducir:** hacer cada cambio en `internal/spanishbible/client.go` y ejecutar `go test ./internal/spanishbible`.

| Línea | Cambio | Qué se rompería |
|---|---|---|
| 126 | Quitar la primera consulta de la caché | Una respuesta guardada tendría que esperar turno, y podría dar `timeout` si hay 4 peticiones lentas en curso |
| 160 | Abrir la pausa con cualquier estado, no sólo con `429` | Un `503` con `Retry-After` detendría la NVI (D38 sólo habla del `429`) |
| 169 | Subir el límite del cuerpo de 1 MiB a 1 GiB | Una respuesta enorme se leería entera en memoria |

**Resultado esperado:** en cada caso falla algún test.

**Resultado obtenido:** el paquete pasa entero las tres veces.

**Corrección sugerida:** un caso por rama: una respuesta guardada con los 4 turnos ocupados; un `503` con `Retry-After`, sin pausa y sin `retryAfter`; y un cuerpo de más de 1 MiB, que debe dar `invalid_payload`.

### 10.7 Observaciones

No son hallazgos:

- **El plazo de 5 s con los cinco temas a la vez.** Son 20 peticiones con 4 turnos, y esperar turno cuenta dentro del plazo, como acepta D38. Si no hay nada guardado, algunos temas pueden dar `502` con `timeout`. Lo medí con un stub y el tiempo dividido entre 10:

  | Duración de cada petición | Plazo | Respuestas `502` |
  |---|---|---|
  | 0,3–0,4 s, como desde la CDN (plan §14.2) | 5 s | 0 de 125 |
  | 0,4–1,0 s | 5 s | 0 de 125 |
  | 0,4–1,6 s; la más lenta medida fue de 1,6 s (`docs/challenge.md`) | 5 s | 34 y 29 de 125, en dos series |
  | 0,4–1,6 s | 8 s y 10 s | 0 de 125 con cada plazo |

  Todos los temas que fallaron funcionaron al pedirlos otra vez, uno a uno: lo que ya había llegado estaba guardado. Decide el Planner: subir el valor por defecto de `SPANISH_BIBLE_TIMEOUT` o contarlo en el README.
- **El apagado.** Al parar, el programa espera 10 s a las peticiones en curso (`cmd/api/main.go:75`). Con YouVersion activo, una petición `nvi` puede tardar 15 s, y más si sube ese plazo; en ese caso se corta. El contrato no promete lo contrario. Es una lectura del código, sin prueba.

### 10.8 Qué falta revisar

La segunda fase irá en §11, cuando el Worker termine:

- las correcciones de T-15, T-16 y T-17, y lo que se decida sobre el plazo de 5 s;
- las tareas 54–56: la conexión del proveedor nuevo con la API y el log de arranque, las pruebas en vivo y el README, con `.env.example`, compose y `fake.env`;
- la suite completa y las pruebas manuales, empezando por el objetivo: en un clon limpio, `docker compose up` sirve la NVI real sin clave (M-T-7);
- las pruebas en vivo LT-6 y LT-4;
- la matriz de aceptación. Hasta entonces, la última es la de §9.11.

### 10.9 Veredicto parcial

**Aprobado con observaciones, para lo revisado hasta `3ca2112`.**

- T-12, T-13 y T-14 están corregidos, con evidencia propia.
- El plan cumple la decisión del usuario. El código de las tareas 48–53 hace lo que piden el plan y el contrato en todo lo que probé. Los huecos de T-15 y T-16 están en las reglas D34 y D35.
- YouVersion se comporta igual que antes, y ningún fallo suyo impide servir la NVI.
- Sin bloqueantes. Quedan abiertos T-15 (no bloqueante), T-16 y T-17 (sugerencias).
- No es el veredicto del cambio completo: falta lo de §10.8.

## 11. Revisión final de la NVI con API Biblia en español (2026-12-22)

Revisé el resto del cambio, de `3ca2112` a `4ad6281`, y la evidencia de `2c9115f`, sobre clones limpios y en dos partes:

- **Segunda fase, primera parte, sobre `7b0a3a5`** (2026-12-20): las tareas 54–56 (`0ba9b77`, `ff39eef` y `d758dfa`), dos commits sólo de tests (`c2f32c0` y `6d679a2`) y `worker-notes.md` (`7b0a3a5`), todos del Worker. Mandé al orquestador un informe corto con T-18 y tres detalles, para que el Worker los corrigiera en la misma ronda que T-15…T-17.
- **Fase final, sobre `4ad6281`** (2026-12-21 y 2026-12-22): `9d81d1f`, del Planner (§15 del plan, con D43–D45 y las tareas 57–60, y el contrato), y `c307a7f`…`4ad6281`, del Worker (9 commits).

Las pruebas sin red corrieron en Docker, en `golang:1.27` con `--network none`, con mis tests y stubs fuera del repositorio. Hice cada prueba en vivo una sola vez, sin clave y después de la del orquestador (§11.8). No leí el `.env` ni usé la clave del usuario. Mis scripts sólo imprimen estados, recuentos y formas, nunca texto bíblico.

### 11.1 Tareas 54–56, sobre `7b0a3a5`

- **El cableado (tarea 54).** Mis pruebas montan la API como `main`: variables → `config.LoadFrom` → `app.NewTopicsService`, contra stubs míos.
  - **Cadena `nvi`.** 53 modos de fallo de YouVersion × 5 temas: 265 respuestas, ninguna incorrecta. Los 32 fallos de API Biblia en español, con YouVersion y sin él, dan el error del contrato §5. Comprobé el crédito en 120 respuestas: está en todas las `nvi` y en ninguna `rv1960`.
  - **Interruptores.** 256 configuraciones × 3 versiones: 768 respuestas, ninguna incorrecta.
  - **Plazos.** Cada `504` llega cuando se acaba la suma de los plazos de la cadena.
  - **El cliente se va.** Si se va durante cualquiera de los intentos, la petición termina enseguida.
  - **El log de arranque** tiene `youversion`, `youversionOff`, `spanishBible` y `spanishBibleTimeout`, y nunca la clave.
  - **Mutaciones.** Hice 23 en el cableado y en el arranque, y 22 hacen fallar algún test. La que sobrevivía, la longitud de la clave en la línea de arranque, es el detalle 3, ya corregido (§11.6).
  - I-T-42…I-T-49 e I-T-39 (act.) hacen lo que pide §14.6.2.
- **Las pruebas en vivo (tarea 55).** Las ensayé sin red contra el proveedor falso, en 15 configuraciones:
  - con los proveedores sanos pasan: LT-6 hace 3 peticiones, y LT-4, 20 en `nvi` y 5 en `rv1960`;
  - se saltan con `429`, `500` o `503`, con un plazo agotado, con una conexión rechazada o con el respaldo apagado;
  - fallan con `404`, `422`, `302` u otra traducción.

  Ninguna salida trae texto, crédito ni clave.
- **README, Docker y demos (tarea 56).** Hacen lo que dice el README:
  - las demos de M-T-14, M-T-19, M-T-20 (con `403`, `401` y `429`), M-T-21 y M-T-25…M-T-28;
  - las versiones sin red de la primera parte de M-T-23 y de M-T-29;
  - las listas de PowerShell 5.1, el bloque de M-T-20 en PowerShell con Compose y el de «Ejecutar con Go».

  Con cinco `.env` inventados en varias carpetas, la etapa de compilación de Docker recibe 79 archivos, sin `fake.env` ni ningún `.env*`.
- **`c2f32c0` y `6d679a2`.** `c2f32c0` sólo toca tests: `CloseIdleConnections` no se llama fuera de ellos. Con `6d679a2`, usar la caché por tema con YouVersion o con API Biblia en español hace fallar un test (Y-D21, Y-D28).
- **Desviaciones Y-D21…Y-D28.** Todas son compatibles con el plan y el contrato.
- **Suite.** La suite completa pasaba con `-race` (242 tests y 154 subtests). Los paquetes del cambio pasaban también 25 veces seguidas con `-race`.

### 11.2 T-15 · Corregido (`9d81d1f` y `c307a7f`)

D43: `Passage` pide un versículo suelto junto con el anterior, o con el 2 si es el 1. Valida los dos y devuelve sólo el pedido. Los rangos se piden tal cual, y sigue habiendo una petición por referencia.

- **El caso de §10.6, a través de la API**, con mi stub de entonces sin cambios:

  | Montaje | En `3ca2112` | En `4ad6281` |
  |---|---|---|
  | El aviso en todas las respuestas, nada guardado | 5 × `502` `invalid_payload` | 5 × `502` `invalid_payload` |
  | Los rangos en nuestra caché y los versículos sueltos caducados | 4 temas `200`, con el aviso como texto | `soul`, `election`, `baptism` y `clothing` → `502` `invalid_payload`; `holy-supper` → `200`, sin el aviso |
  | Nada guardado nuestro, y la CDN con los rangos antiguos | igual que la fila anterior | igual que la fila anterior |
  | La API repone la NVI | el aviso seguía hasta que caducaba | `502`, y `200` a la petición siguiente: el aviso no se guardó |

- **Tests.** U-SB-14 e I-T-50 cubren lo que pide §15.6. Hice 7 mutaciones y las 7 hacen fallar algún test:
  - pedir otra vez un versículo solo (la mutación de §15.5);
  - pedirlo con el versículo siguiente;
  - pedir el 1 con el 0;
  - devolver el vecino;
  - devolver los dos;
  - tratar los rangos como versículos sueltos;
  - quitar la comprobación de textos repetidos.
- **Con la API real** (§11.8), Juan 15:16 se pidió como `15:15-16`. Llegaron 2 versículos con su número pegado, y volvió sólo el 16. En la demo sin red, ninguna de las 20 peticiones fue de un solo versículo.
- **Documentación.** El README y el contrato §2.3 describen la regla y su límite: un aviso distinto en cada versículo no se puede detectar.

### 11.3 T-16 · Corregido (`9d81d1f` y `0e1969a`)

D44: el número inicial se quita sólo si es el del versículo. Después, cualquier cifra (`\p{N}`) antes de la primera letra → `invalid_payload`.

- **Los 28 cuerpos de §10.6.** 20 dan `invalid_payload`. Los otros 8 se aceptan, como preveía la corrección:
  - 4 sólo dejan delante un signo o una letra, y salen como `: Texto A`, `. Texto A`, `) Texto A` y `a Texto A`;
  - 4 llevan letras antes de la cifra, y salen como `y 17 Texto`, `v. 17 Texto B`, `Juan 15:17 Texto B` y `Texto A. 17Texto B`.

  Los otros 34 casos de mi tabla, con otro `id`, otros números, otra forma o el número de otro versículo, dan lo esperado.
- **A través de la API.** `soul` con `16 17`, `16,17` o `16-17` delante del texto → `502` `invalid_payload`. Antes, los dos primeros daban `200`.
- **Prueba diferencial.** Comparé la regla nueva con la de `7b0a3a5` en 12 000 000 casos aleatorios, para los versículos 1, 6, 16 y 17. Los textos mezclan cifras ASCII y de otros sistemas (`¹`, `١`, `½`, `Ⅻ`, `１`), espacios invisibles, marcado y signos.
  - La regla nueva no acepta nada que la anterior rechazara.
  - En los 4 153 584 casos que aceptan las dos, el texto es el mismo.
  - Rechaza 1 950 219 casos más.

  Coincide con lo que midió el Worker en 6 950 340 textos.
- **Mutaciones.** Hice 5 y las 5 hacen fallar algún test: quitar el paso 2 (la mutación de §15.5), `[0-9]` en lugar de `\p{N}`, mirar sólo el primer carácter, quitar cualquier número inicial y no recortar los espacios.
- **Con la API real,** los versículos de la NVI pasan la regla en LT-4 y en M-T-7 (§11.8).

### 11.4 T-17 · Corregido (`7bba6c4`)

`7bba6c4` añade U-SB-12 (`TestCacheBeforeTurns`) y amplía U-SB-7 y U-SB-9. Las tres mutaciones de §10.6 hacen fallar ahora un test:

| Mutación | Test que falla |
|---|---|
| Quitar la primera consulta de la caché | `TestCacheBeforeTurns` |
| Abrir la pausa con cualquier estado | `TestRetryAfter` |
| Subir el límite del cuerpo a 1 GiB | `TestInvalidShape` |

También falla un test si se quita el límite del todo, o si se quita la segunda consulta de la caché (`TestTurnsCheckCacheAgain`). Mi test de §10.6 da lo mismo que entonces: una respuesta guardada sale con los 4 turnos ocupados, y un `503` con `Retry-After` no abre ninguna pausa.

### 11.5 El plazo de 10 s (D45, `4f6b889`)

- **Dónde.** `config`, `docker-compose.yml`, el contrato (§2.3, §5, §6 y §9) y el README dicen `10s`. En M-T-7, sin variables, la línea de arranque dice `spanishBibleTimeout=10s`.
- **La simulación de §10.7,** repetida en `4ad6281` (25 rondas de los cinco temas a la vez, con el tiempo dividido entre 10):
  - con 5 s de plazo, 35 de 125 respuestas son `502`;
  - con 8 s y con 10 s, ninguna.
- **Mutación.** Volver a 5 s hace fallar `TestLoadDefaults` y `TestStartupAttrs`.
- **El apagado** (§10.7). El Planner mantuvo los 10 s de espera al apagar (§15.3). Una petición `nvi` puede tardar 15 s, o 20 s con YouVersion, y se corta si el servicio se para en ese momento. Es una decisión, no un hallazgo.

### 11.6 T-18 y los tres detalles · Corregidos

T-18 (sugerencia) y los tres detalles salieron en la primera parte de esta fase. Los mandé en el informe al orquestador:

| ID | Qué era | Corrección | Comprobación |
|---|---|---|---|
| T-18 | El comando del README para ejecutar «sólo las de la NVI» lanzaba también la mitad `rv1960` de LT-4, con peticiones a bolls.life, que limita la tasa | `285faf2`: `-run 'TestLiveSpanishBible\|TestLiveTopicsEndToEnd/nvi'` | Con ese comando, mi ejecución en vivo hizo 23 peticiones a API Biblia en español y ninguna a bolls.life (§11.8) |
| Detalle 1 | En PowerShell, tras la variante de M-T-9, `FAKE_PROVIDER_DELAY` seguía definida, porque la limpieza no la quitaba | `35e93c1`: la pista dice «en lugar de `FAKE_PROVIDER_FAIL_STATUS`», y la limpieza es `Remove-Item Env:FALLBACK_*, Env:FAKE_PROVIDER_*` | En PowerShell 5.1, esa línea quita `FALLBACK_ENABLED`, `FAKE_PROVIDER_FAIL_STATUS` y `FAKE_PROVIDER_DELAY`, y si no hay ninguna tampoco da error |
| Detalle 2 | El paso 6 decía que, con el motivo `"fallback disabled"`, la NVI llegaba de API Biblia en español | `35e93c1` | El texto nuevo coincide con lo que da la API: `spanishBible=off` y `502` sin `details.fallback` |
| Detalle 3 | `TestStartupAttrs` no notaba si la línea de arranque llevaba la longitud de la clave | `ff87bd5`: compara la línea con la de otra clave (Y-D31) | Hice tres mutaciones: la longitud de la clave, sus 4 primeros caracteres y su último carácter. Las tres hacen fallar el test |

### 11.7 Suite, mis pruebas y mutaciones, en `4ad6281`

- **Suite.** `go test -race -count=1 ./...` en Docker: 15 paquetes `ok`, con 245 tests y 154 subtests, sin fallos, saltos ni carreras.
- **Análisis estático.**
  - `gofmt -l` no lista ningún archivo.
  - `go vet ./...` y `go vet -tags live ./...` están limpios.
  - `go mod verify` y `go mod tidy` no cambian nada.
- **Mis pruebas de §10 y §11.1,** otra vez sobre `4ad6281` y con `-race`. Los cuerpos fijos de Juan 15:16 llevan ahora también el 15.
  - Cadena: 265 respuestas, ninguna incorrecta. Fallos: 32. Crédito: 120 respuestas.
  - El cliente que se va: la petición termina enseguida.
  - Interruptores: 768 respuestas, ninguna incorrecta.
  - Plazos: cada `504` llega al acabarse la suma de los plazos.
  - Validación: los 34 casos con un resultado esperado lo dan, y los 28 de T-16, lo de §11.3.
  - Carga: 76 537 respuestas buenas, 4 528 errores (1 705 por plazo) y ninguna incorrecta, sin pasar nunca de 4 peticiones a la vez. Un `429` en una ráfaga de 20 llamadas deja salir 4 peticiones como mucho.
- **Mutaciones.** Las 21 de §11.2–§11.6 hacen fallar algún test, también las que cuenta el Worker en `worker-notes.md`.
- **Demo sin red**, con `fake.env` y `FAKE_PROVIDER_EMPTY=true`, los cinco temas en las dos versiones: 10 respuestas `200`.
  - En `nvi`, de `spanish-bible-api` y con el crédito.
  - En `rv1960`, de `bolls.life` y sin `attribution`.
  - El proveedor falso recibió 20 peticiones a `/api/books/`, ninguna de un solo versículo, y 5 a `/get-verses/`.
- **Desviaciones Y-D29…Y-D32.** Las acepto:
  - **Y-D29.** Cada caso inválido comprueba también su causa. Es más estricto que §15.6 y detecta lo que §15.6 advierte.
  - **Y-D30.** `live_test.go` usa `leadingDigits`. Sin el cambio, el paquete no compila con `-tags live`.
  - **Y-D31.** Comparar con la línea de otra clave detecta mis tres mutaciones del detalle 3.
  - **Y-D32.** Ejecutar sólo LT-6 y la mitad `nvi` de LT-4, sin pruebas manuales, son las 23 peticiones de §15.5, y §15.6 dice que las manuales no hace falta repetirlas. Las comprobaciones con la API completa las hicimos el orquestador (M-T-22 y M-T-23) y yo (M-T-7), en §11.8.

### 11.8 Pruebas en vivo

Hice cada una una sola vez, el 2026-12-22, después de que terminara la del orquestador, sin `.env` y sin clave.

1. **LT-6 y la mitad `nvi` de LT-4,** con el comando de T-18, en `golang:1.27` con red y un clon limpio de `4ad6281`. Pasan, en 3,05 s y 11,16 s.
   - **LT-6.** Juan 15:16 se pide como `15:15-16`: `200` en 663 ms, con el número pegado en los 2 versículos, y sólo vuelve el 16, limpio. Salmos 42:1-2 y la comprobación de RVR1960 también dan `200`. Las tres respuestas llevan `Cache-Control: public, max-age=14400` y `Age: 580`, que indica una copia de la CDN, y no llevan `Vary`.
   - **LT-4, mitad `nvi`.** Los 5 temas → `200` de `spanish-bible-api`, con el crédito (91 caracteres) y 5, 6, 5, 11 y 6 versículos. El primero tardó 5,07 s: casi todo es el plazo de 5 s de Bible API. Los demás tardaron 0,26–0,30 s.
   - **Peticiones.** 23 a API Biblia en español y ninguna a bolls.life.
2. **M-T-7,** unos 7 minutos después, en otro clon limpio de `4ad6281`. Usé `docker compose up --build`, con `-p innovasis-reviewer` y un archivo fuera del repositorio que sólo cambia el puerto a 18580.
   - Los 5 temas → `200` en las dos versiones, con las tuplas exactas del catálogo: 5, 6, 5, 11 y 6 versículos.
   - El texto es limpio: sin `<`, `>`, entidades, dobles espacios ni número inicial. Dentro de cada tema, ningún texto se repite.
   - En `rv1960`, `"provider":"bolls.life"` y sin `attribution`.
   - En `nvi`, `"provider":"spanish-bible-api"` y exactamente el crédito de D36, en 0,24–0,51 s. Ningún texto `nvi` es igual al de RVR1960 del mismo versículo.
   - La línea de arranque dice `youversion=off youversionOff="no key" spanishBible=on spanishBibleTimeout=10s`.
   - La repetición de `soul` devuelve el mismo cuerpo, byte a byte, y su línea `provider fallback used` lleva `cache=hit`.
   - El log no tiene ninguna línea de error.
   - Después, `docker compose down -v --rmi local` y borré el clon.
3. **El orquestador** probó la API completa con la clave del usuario (M-T-22 y las dos partes de M-T-23, fila 38 de `AGENTS.md`). Según su informe:
   - en `nvi`, los 5 temas dan `200` de `spanish-bible-api`, con el crédito, después del `403` de YouVersion, que sólo sale en el log;
   - en `rv1960`, `200` de bolls.life;
   - con `YOUVERSION_ENABLED=false`, `soul` en `nvi` da `200`, y la línea de arranque, `youversionOff=disabled`;
   - un favorito de la NVI se guarda, sigue tras reiniciar y se borra;
   - la clave no aparece en el log ni en las respuestas.

   No lo repetí, porque necesita la clave. Lo que no depende de ella coincide con mis resultados.

### 11.9 Evidencia del ciclo en `AGENTS.md` (`2c9115f`)

| # | En la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 24 | `edb97c1`, orquestador | Project Setup: `docs: record T-11 evidence in AGENTS.md`, el asunto que citaba la fila (§8.4) | ✅ |
| 25 | `e3b0376`, Reviewer | `review: re-verify T-11 and the evidence`: §8 de este archivo | ✅ |
| 26 | `461c114`, orquestador | `docs: record the decision to serve NVI through YouVersion`: «Actualización del entorno (2026-12-15)» de `docs/challenge.md`, con la decisión de usar una clave propia que nunca entra en el repositorio | ✅ |
| 27 | `2ff62e4`, Planner | `plan: serve nvi through YouVersion Platform`: contrato y §12 del plan, que tiene D18–D31 | ✅ |
| 28 | `bb8ca40`…`a2508e4` (13), Worker | 13 commits, todos del Worker, con lo que resume la fila | ✅ |
| 29 | `62670d8`, `4759cc0` y `50c4624`, Reviewer | Mis tres commits del §9. Veredicto de §9.12: *Aprobado con observaciones*, sin bloqueantes, con T-12…T-14 | ✅ |
| 30 | `e9b2abb`, orquestador | `docs: record the decision to serve NVI through API Biblia en español`: «Actualización del entorno (2026-12-18)», con la licencia que el usuario prefirió no aceptar y la comprobación en vivo de los 33 versículos | ✅ |
| 31 | `bc2a4db`, Planner | `plan: decisions for T-12, T-13 and T-14`: contrato y §13 del plan; también cambia la fila I-F-8 del plan de favoritos | ✅ |
| 32 | `96f7a02`…`4ee7729` (4), Worker | Tres `fix:` que citan T-12, T-13 y T-14, y `worker-notes.md` | ✅ |
| 33 | `d8a8d1e`, Planner | `plan: serve nvi through API Biblia en español`: contrato y §14 del plan, que tiene D32–D42 | ✅ |
| 34 | `15e491b`…`7b0a3a5` (14, más `1c5d4d0`), Worker | 15 commits: 14 del Worker y mi `1c5d4d0`, en medio | ✅ |
| 35 | `1c5d4d0`, Reviewer | `review: first phase of the NVI through API Biblia en español`: §10, sobre `3ca2112`. Veredicto de §10.9: *Aprobado con observaciones*, para lo revisado hasta `3ca2112`, sin bloqueantes, con T-15…T-17 | ✅ |
| 36 | `9d81d1f`, Planner | `plan: decisions for T-15, T-16 and T-17`: contrato y §15 del plan, con D43–D45. Para T-17 no hay una decisión de diseño, sólo la tarea 59 | ✅ |
| 37 | `c307a7f`…`4ad6281` (9), Worker | Son 9 commits: <ul><li>5 `fix:`: los de T-15, T-16, T-17 y T-18, y `4f6b889`, el del plazo, sin ID porque venía de una observación;</li><li>`ff87bd5`, el `test:` del detalle 3;</li><li>`35e93c1`, el `docs(readme)` de los detalles 1 y 2;</li><li>`2f5fa7b`, los resultados en vivo del README;</li><li>`4ad6281`, `worker-notes.md`.</li></ul> | ✅ |
| 38 | El commit `docs: record the NVI evidence in AGENTS.md` | Es `2c9115f`, del orquestador, y sólo toca `AGENTS.md`: los hashes de las filas 24 y 25, las filas 26–39 y los dos párrafos de debajo. La prueba en vivo que describe coincide con su informe (§11.8) | ✅ |
| 39 | El commit `review: final review of the NVI through API Biblia en español` | Es este commit, con ese asunto exacto | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de este commit hay 119 commits, sin merges, y las filas 0–38 los cubren todos: 68 hasta la fila 25 y 51 en las filas 26–38. La 39 es este commit. Autores: Worker 88, Project Setup 11, Reviewer 11 y Planner 9.
- **Los commits nuevos.** En los 51 commits desde `e3b0376` coinciden autor y committer, y todos llevan `Co-Authored-By: Claude Opus 5.5`.
- **`15e491b`.** Corrige una frase del README tras T-13: Docker también ignora `.env.example`. En §10 lo conté con las correcciones de T-13, y la tabla lo pone en la fila 34 porque es posterior a `d8a8d1e`. Las dos cuentas son correctas.
- **Orquestador.** Sus 11 commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`.
- **Párrafos de debajo de la tabla.**
  - «No hubo ninguno en ninguna revisión ni re-verificación»: también es cierto para §9, §10 y esta revisión.
  - Las decisiones del Planner (`bc2a4db` y `9d81d1f`) son anteriores a sus correcciones. T-18 no está en el plan: fue directo al commit de corrección, como dice el párrafo.
  - T-12 y T-17 sólo cambiaron tests, pero el párrafo las cuenta entre las correcciones que cambiaban una decisión. Aun así, el Planner las decidió antes (§13.1 y la fila «—» de §15), como a T-09 en `20f0fc9`, y §7 y §8 ya verificaron ese criterio. No es un hallazgo.
  - «Actualización del entorno (2026-12-15)» y «(2026-12-18)» existen en `docs/challenge.md`.
  - «Todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron» es cierto con este commit, para T-01…T-18, F-01 y F-02.

**Resultado:** los hashes, los rangos, los recuentos, los autores y el texto coinciden con Git y con los documentos.

### 11.10 Ni texto bíblico real ni secretos

- **Las líneas nuevas.** Revisé las 706 líneas que se añaden de `7b0a3a5` a `2c9115f`:
  - no hay ningún correo;
  - no hay ninguna clave real: la única es `otra-clave-de-prueba-mucho-mas-larga`, inventada;
  - no hay texto bíblico: las 9 coincidencias de mi búsqueda son frases como «cuerpos fijos» o referencias como «Juan 15:16».

  Los 11 commits llevan la identidad de su agente y el trailer.
- **Mis pruebas.** Con la API real, mis scripts sólo imprimieron estados, recuentos y formas, y los textos se quedaron en memoria. No leí el `.env` ni usé la clave.
- **Docker.** Borré todo lo que creé: contenedores, imágenes, redes y volúmenes vuelven a la línea base. No toqué el contenedor del usuario ni otros proyectos.

### 11.11 Observaciones

No son hallazgos:

- **Lo que D44 todavía acepta.** Pasan un signo o una letra sueltos al principio (`: Texto A`), y una cifra después de una letra (`Texto A. 17Texto B`). La API real no los envía: sus versículos llegan como `16Texto…`. D44 no pretende cubrirlos.
- **Un aviso distinto en cada versículo** no se puede detectar. El README lo dice.
- **Bible API sigue sin datos.** Cada petición espera antes su respuesta, o su plazo. Por eso, en LT-4, el primer tema tardó 5,07 s.

### 11.12 Matriz de aceptación

Sustituye a la de §9.11.

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ | <ul><li>**`rv1960`:** `200` de bolls.life, con las tuplas exactas de los 5 temas y texto real limpio (M-T-7). La desviación del enunciado se ve en `provider` (§6).</li><li>**`nvi`:** `200` de API Biblia en español, con la NVI real, las mismas tuplas, texto limpio y el crédito. Así es sin clave (M-T-7 y LT-4), y también con la clave del usuario (orquestador). Ni otra traducción ni el mismo aviso en todos los versículos pueden salir como NVI (§11.2 y §11.3).</li><li>La NVI de YouVersion con datos reales sigue sin verse: necesita una licencia que el usuario no aceptó (`e9b2abb`). No afecta a AC1.</li></ul> |
| AC2 | ✅ | Favoritos no cambia en este ciclo. El orquestador guardó, listó y borró un favorito de la NVI real |
| AC3 | ✅ | Los errores de API Biblia en español llegan a `details.fallback` como pide el contrato §5. La cadena y los interruptores no dan ninguna respuesta incorrecta (§11.1 y §11.7) |
| AC4 | ✅ | Sin cambios. El favorito siguió ahí después de reiniciar `api` |
| AC5 | ✅ | La suite pasa con `-race`, y `go vet -tags live` está limpio. En un clon limpio, sin `.env` ni variables, `docker compose up --build` sirve las dos versiones. El README, las demos y los comandos de PowerShell hacen lo que dicen |

### 11.13 Veredicto

**Aprobado.**

- T-15, T-16, T-17, T-18 y los tres detalles están corregidos, con evidencia propia. El plazo de 10 s cumple D45.
- El plan cumple la decisión del usuario, y el código cumple el plan y el contrato en todo lo que probé, también con la API real: en un clon limpio y sin clave, `version=nvi` devuelve la NVI real con su crédito.
- La suite completa pasa con `-race`, y las 21 mutaciones de §15 hacen fallar algún test.
- La sección de evidencia de `AGENTS.md` coincide con Git.
- No hay hallazgos nuevos. T-01…T-18, F-01 y F-02 están corregidos, y en ninguna revisión hubo bloqueantes.
- Favoritos no cambia, así que [`../favorites/review.md`](../favorites/review.md) tampoco.

## 12. Revisión de la retirada de YouVersion (2026-12-22)

Revisé el cuarto ciclo sobre un clon limpio de `6a27179`, sin `.env`:

- `5d35a07`, del orquestador: «Actualización del entorno (2026-12-22)» de `docs/challenge.md`.
- `36cc305`, del Planner: §16 del plan, con D46–D57 y las tareas 61–69, y el contrato.
- `3cc37af`…`9dba9ce`, del Worker (9 commits): las tareas 61–69.
- `6a27179`, del orquestador: las filas 40–44 de `AGENTS.md`.

Las pruebas sin red corrieron en Docker, en `golang:1.27` con `--network none`. La demo usó compose, con `-p innovasis-reviewer` y los puertos 18580 y 18581. Mis scripts estaban fuera del repositorio y sólo imprimen estados, recuentos y formas. No hice pruebas en vivo (§12.5).

### 12.1 El plan frente a `docs/challenge.md`

- **La decisión.** `5d35a07` pide quitar YouVersion y dice qué queda: la NVI de API Biblia en español, sin clave, cuando falla Bible API; la RVR1960 de bolls.life en el mismo caso; y Bible API como fuente principal. §16 hace eso:
  - D46–D49 y D53–D56 quitan todo lo de YouVersion;
  - D50–D52 y D57 conservan lo que usa API Biblia en español;
  - ninguna decisión toca favoritos.
- **AC1–AC5.** §16 declara AC1, AC3 y AC5, y no cambia nada de lo que cubren AC2 y AC4. La desviación del enunciado sigue igual: Bible API es el primer intento en las dos versiones, y `provider` dice quién sirvió el texto.
- **Lo que funcionaba.** El plan conserva los tres caminos: `rv1960` por bolls.life, `nvi` por API Biblia en español con la línea de D36, y los favoritos.
- **El historial.** En §12, §13 y §14 el plan sólo añade una frase que remite a §16; `git show --word-diff` no muestra otro cambio. `worker-notes.md`, `docs/challenge.md` y `AGENTS.md` sólo crecen, como pide §16.
- **El contrato.** Cambian §1, §2, §2.3, §5, §6, §8 y §9. YouVersion sólo queda en el historial (§9) y en la nota sobre el valor retirado de `provider` (§2.3), como dice §16.5.

**Resultado:** el plan cumple la decisión del usuario y la especificación.

### 12.2 El código frente a D46–D57

| Decisión | Qué comprobé | Resultado |
|---|---|---|
| D46 | `internal/youversion` ya no existe, y `go list ./...` da 14 paquetes. `app/providers.go` sólo construye los clientes de Bible API, bolls.life y API Biblia en español | ✅ |
| D47 | `internal/secret` ya no existe, y nada lo nombra | ✅ |
| D48 | `config` ya no tiene ninguna `YOUVERSION_*`, ni `YouVersionActive`, `YouVersionOffReason`, `appKey`, `bibleID`, `youVersionBaseURL`, `localHost` o `plainName`. Las tres URL base se siguen validando con `baseURL`, que admite `http` y `https` | ✅ |
| D49 | U-CFG-10 y las mutaciones M1–M3 (§12.4). La API arranca igual con cinco `YOUVERSION_*`, inventadas o no válidas, entre ellas `YOUVERSION_TIMEOUT=abc`, que antes impedía arrancar (contrato §6 de `73dd9cd`); con `SPANISH_BIBLE_TIMEOUT=abc` no arranca. Compose no tiene `env_file` ni ninguna `YOUVERSION_*` en `environment`, así que no se las pasa al contenedor | ✅ |
| D50 | `topics.Attributor` ya no existe, y `newResult` pone siempre `v.Credit()`: la línea de D36 en `nvi` y nada en `rv1960` | ✅ |
| D51 | Se quedan `provider.Error.RetryAfter`, `upstream.RetryAfter`, la pausa y `details.fallback.retryAfter`. U-SVC-21 e I-T-47 pasan | ✅ |
| D52 | En `internal/upstream` sólo cambian tres comentarios: el de `Cache` y los de U-UP-1 y U-UP-2 | ✅ |
| D53 | Del proveedor falso salen `youversion.go`, las rutas `/v1/…`, las opciones `YV*` y las `FAKE_YV_*`: `/v1/bibles/128` da `404`, también con la cabecera de la clave. `LogRequests` y `statusWriter` pasan a `log.go` sin más cambio que el comentario, y `TestLogRequests`, a `log_test.go`. `fake.env` lleva las tres URL base | ✅ |
| D54 | `.env.example` ya no existe, y `.gitignore` ya no tiene su excepción. `.dockerignore` mantiene `**/.env` y `**/.env.*` (T-13), y ningún comentario nombra una clave. M-T-24 pasa (§12.4) | ✅ |
| D55 | La línea de arranque lleva exactamente las claves de `TestStartupAttrs`. Compose no tiene `YOUVERSION_*` ni `FAKE_YV_*`. Del README salen la sección de YouVersion, LT-5, M-T-19…M-T-23 y M-T-26 | ✅ |
| D56 | Salen `provider.NameYouVersion`, `Book.USFM` y `BookByUSFM`, con U-BIB-5. Las 66 filas de libros son las de antes sin el código USFM. `OSIS` y U-BIB-6 se quedan | ✅ |
| D57 | `fallbacksFor` sigue probando en orden todos los respaldos de la versión. U-SVC-23…U-SVC-25 usan `nvi-test-b` y `nvi-test-c` | ✅ |

Los clientes que hablan con los proveedores reales son los de `73dd9cd`: `internal/bibleapi` e `internal/spanishbible` no cambian, y en `internal/bolls` sólo cambia un comentario de `clean.go`. Con el código salen también los casos de T-12 del cliente de YouVersion y lo que corrigió T-14. T-13 sigue vigente.

### 12.3 Plan de pruebas (§16.3), definición de terminado (§16.5) y contrato

- **Los tests que salen.** Comparé las funciones `Test…` de `4ad6281` y de `6a27179`. Salen 34, las de §16.3: 33 sin red y LT-5. Entra una, U-CFG-10, y `TestLogRequests` sólo cambia de archivo. Así se pasa de 245 tests a 213, como cuenta el Worker.
- **Los que cambian,** como pide §16.3:
  - `TestStartupAttrs` exige las 11 claves en orden, con `spanishBible=on` por defecto y `off` con cada interruptor.
  - U-CFG-1 deja en blanco las 11 variables que lee `config` (Y-D34).
  - U-SVC-19 y U-SVC-21…U-SVC-25 usan respaldos de nombre neutro. U-SVC-22 cuenta `cache=off` con `nvi-test-b`, y U-SVC-26 tiene los cinco casos del crédito.
  - U-FAKE-11 ya no mira rutas de YouVersion. `TestLogRequests` usa una petición con consulta y otra que da `404` (Y-D37).
  - I-T-42 exige el orden de las claves, la línea de D36 escrita en los tests, 4 peticiones a `/api/books/` por tema y ninguna a bolls.life. I-T-44 e I-T-49 piden lo de §16.3.
  - LT-4 exige la línea de D36 exacta y como mucho 20 peticiones a API Biblia en español.
- **U-CFG-10** comprueba que `LoadFrom` pide exactamente las 11 variables, y que con un valor no válido en cualquier otra el resultado es el de U-CFG-1. La mutación de §16.2 lo hace fallar (M1 y M2, §12.4).
- **Pruebas manuales.** M-T-7, M-T-24 y M-T-29 cambian en el README como dice §16.3.
- **Definición de terminado (§16.5):**
  - la búsqueda de §16.5 no encuentra nada: `git grep` sale con `1`;
  - `go list ./...` no tiene `youversion` ni `secret`, y no hay `.env.example`;
  - I-T-3…I-T-6, I-T-21…I-T-31, I-T-42 e I-T-44…I-T-50 pasan, y `attribution` sólo va en `nvi`, con la línea de D36;
  - `config` sólo lee las variables de §6;
  - Git y Docker ignoran `.env` y `.env.*` en cualquier carpeta (M-T-24);
  - el contrato, el README, compose y `fake.env` hablan de tres proveedores, sin clave ni `.env`;
  - §16.4 está hecha: el resultado del Worker está en `worker-notes.md` y en el README, y el del orquestador, en la fila 43 de `AGENTS.md`, como en el ciclo anterior;
  - `go test -race ./...` y `go vet -tags live ./...` pasan (§12.4), y no hay texto bíblico ni claves (§12.8).
- **El contrato frente al código:**
  - `provider` sólo puede valer `bible-api`, `bolls.life` o `spanish-bible-api`, las tres constantes de `internal/provider`;
  - `attribution` va si y sólo si la versión es `nvi`, siempre con la línea de D36, que también fija `internal/bible/credit_test.go`;
  - las filas de `details.fallback` coinciden con la demo (§12.4): `unsupported_version` con `bolls.life` si API Biblia en español está desactivada, `upstream_status` con su estado, `invalid_payload` con otra traducción, y nada con `FALLBACK_ENABLED=false`;
  - `config` lee 11 de las 12 variables de §6, todas menos `GIN_MODE`, y compose fija 10, todas menos `PORT` y `GIN_MODE`;
  - el proveedor falso lee las 10 variables de su tabla, y compose le pasa 9, todas menos `FAKE_PROVIDER_ADDR`.

**Resultado:** el código cumple el plan, la definición de terminado y el contrato.

### 12.4 Suite, mis pruebas y mutaciones, en `6a27179`

- **Suite.** `go test -race -count=1 ./...` en Docker: 13 paquetes `ok`, con 213 tests y 137 subtests, sin fallos, saltos ni carreras.
- **Análisis estático.**
  - `gofmt -l` no lista ningún archivo.
  - `go vet ./...` y `go vet -tags live ./...` están limpios.
  - `go mod verify` y `go mod tidy` no cambian nada.
- **Commit a commit.** Probé los 7 commits de código, de `3cc37af` a `a2b9f4b`, cada uno en su copia y sin red. Todos pasan `gofmt`, `go build ./...`, `go vet ./...`, `go vet -tags live ./...` y `go test ./...`, con 15, 14 y después 13 paquetes `ok`, como dice el Worker. `97e6a76` y `9dba9ce` sólo cambian documentación.
- **Repetición.** `go test -race -count=10` de `topics`, `app`, `config`, `cmd/api` y `fakeprovider` pasa.

**Mutaciones.** Las 14 hacen fallar algún test:

| # | Mutación | La detecta |
|---|---|---|
| M1 | `LoadFrom` pide además `YOUVERSION_APP_KEY` y no la usa (§16.2) | U-CFG-10 |
| M2 | `LoadFrom` valida además `YOUVERSION_TIMEOUT`, como antes de §16 | U-CFG-10 |
| M3 | `LoadFrom` deja de leer `FALLBACK_CACHE_TTL` | U-CFG-10 y U-CFG-5 |
| M4 | La línea de arranque recupera una clave `youversion` | `TestStartupAttrs` |
| M5 | `spanishBible` sólo mira `SPANISH_BIBLE_ENABLED` | `TestStartupAttrs` |
| M6 | `SpanishBibleActive` no mira `FALLBACK_ENABLED` | I-T-49, U-CFG-9 y `TestStartupAttrs` |
| M7 | `SpanishBibleActive` no mira `SPANISH_BIBLE_ENABLED` | I-T-22, I-T-49, U-CFG-9 y `TestStartupAttrs` |
| M8 | El crédito sólo va cuando responde Bible API | U-SVC-26 e I-T-42 |
| M9 | El crédito va también en `rv1960` | U-SVC-26, I-T-3…I-T-6, I-T-49 y `TestHandlerProviderField` |
| M10 | API Biblia en español se conecta aunque `FALLBACK_ENABLED=false` | I-T-49 |
| M11 | La fuente de API Biblia en español pierde `Supports` | I-T-49 |
| M12 | Sólo se prueba el primer respaldo de la versión (D57) | U-SVC-23…U-SVC-25 y `TestFallbackChainCache` |
| M13 | El log del proveedor falso muestra la consulta | `TestLogRequests` |
| M14 | El log del proveedor falso dice siempre `200` | `TestLogRequests` |

**Demo sin red,** con `fake.env` y `FAKE_PROVIDER_EMPTY=true`:

- **Los 5 temas en las dos versiones,** más M-T-14, M-T-25 y la repetición de `soul`: 13 respuestas `200`, con el orden de claves del contrato y texto de marcador limpio.
  - En `nvi`, de `spanish-bible-api` y con la línea de D36. En `rv1960`, de `bolls.life` y sin `attribution`.
  - El proveedor falso recibió 24 peticiones a `/api/books/` (4 por petición `nvi`), 5 a `/get-verses/` y ninguna a `/v1/`. Las dos repeticiones de `rv1960` salieron de la caché (`cache=hit`).
- **Línea de arranque.** Tras el nivel y el mensaje, exactamente las 11 claves de `TestStartupAttrs`, con `spanishBible=on`. Con `FALLBACK_ENABLED=false` y con `SPANISH_BIBLE_ENABLED=false`, `spanishBible=off`.
- **M-T-29, sin red.**
  - Con `FALLBACK_ENABLED=false`, `nvi` da `502` con `details` = `{"reason":"invalid_payload"}`, y ningún respaldo recibe peticiones.
  - Con `SPANISH_BIBLE_ENABLED=false`, `502` con `details.fallback` = `{"provider":"bolls.life","reason":"unsupported_version"}` y ninguna petición a `/api/books/`. `rv1960` sigue dando `200` de bolls.life.
  - En los dos casos, el log de la API no nombra a `spanish-bible-api`.
- **M-T-27 y M-T-28.** Otra traducción da `invalid_payload`, y un `503`, `upstream_status` con `503`. Con `Cache-Control`, dos `200` idénticos y 4 peticiones.
- **Favoritos.** Un versículo `nvi` da `201`, y el duplicado, `200`. Después de recrear los contenedores sigue ahí, con el mismo `id` y el mismo texto. Al borrarlo, `204`, y la lista queda vacía.
- **Variables sobrantes (D49).**
  - Con cinco `YOUVERSION_*` y tres `FAKE_YV_*`, inventadas o no válidas, en la sesión, la línea de arranque es idéntica, salvo la hora, a la de sin ellas. `nvi` da `200` de `spanish-bible-api`, con el crédito.
  - El binario, sin compose y con las cinco `YOUVERSION_*`, arranca `healthy`, con la misma línea que sin ellas, salvo la hora. Con `SPANISH_BIBLE_TIMEOUT=abc` sale con `1` y un mensaje que nombra la variable.
- **LT-6 y LT-4 contra el proveedor falso,** sin red y con cuatro `YOUVERSION_*` inventadas, entre ellas `YOUVERSION_TIMEOUT=abc`: pasan, con 23 peticiones a `/api/books/`, 5 a `/get-verses/` y ninguna a `/v1/`.
- **M-T-24 (act.).** En una copia con los cinco archivos de M-T-24 (`VALOR=inventado`), la etapa `build` sólo tiene los dos `main.go`. En el clon, sin crear nada, `git check-ignore` lista `.env`, `.env.example` y `cmd/api/.env.local`.

### 12.5 Pruebas en vivo

No hice ninguna. Dos ejecuciones ya cubren §16.4, y repetirlas sólo cargaría a dos servicios de terceros:

- **El Worker,** tras la tarea 66 (`worker-notes.md`): LT-6 y la mitad `nvi` de LT-4 pasan, con 23 peticiones a API Biblia en español. En la mitad `rv1960`, bolls.life respondió `429` en `clothing`, y esa subprueba se saltó sin repetirse.
- **El orquestador,** en un clon limpio de `9dba9ce`, sin clave ni `.env` (fila 43 de `AGENTS.md`). Según su informe:
  - **M-T-7.** Los 5 temas en `nvi` dan `200` de `spanish-bible-api`, con la línea de D36 y 5, 6, 5, 11 y 6 versículos limpios. En `rv1960`, `200` de `bolls.life` sin `attribution`, y la repetición de `soul` sale de la caché. Los 33 versículos NVI son distintos entre sí y del texto de la RVR1960.
  - **Favorito.** Uno de la NVI se guarda, sigue tras reiniciar y se borra.
  - **Log.** La línea de arranque tiene las claves de `TestStartupAttrs`, con `spanishBible=on`, y ni el log ni las respuestas nombran a YouVersion.
  - **M-T-29.** Con `FALLBACK_ENABLED=false`, `502` sin `details.fallback`. Con `SPANISH_BIBLE_ENABLED=false`, `502` con `unsupported_version`. En los dos, `spanishBible=off` y ninguna línea del log nombra a API Biblia en español.

Lo que no depende de la red coincide con mis resultados (§12.4). Además, los clientes de los proveedores reales no cambian desde `73dd9cd` (§12.2), y son los que probé en vivo en §11.8.

### 12.6 Desviaciones Y-D33…Y-D43

Las acepto:

- **Y-D33.** Las ayudas que usan otros tests cambian de archivo en lugar de borrarse. Sin ellas, `internal/app` no compila.
- **Y-D34.** U-CFG-1 deja en blanco las 11 variables que lee `config`, no sólo las de antes. Es más estricto.
- **Y-D35.** LT-4 compara la atribución con la línea de D36, y la igualdad ya garantiza un texto limpio.
- **Y-D36.** El caso con respaldo de U-SVC-26 usa el respaldo real de `nvi`. El crédito no depende del respaldo, y M8 lo confirma.
- **Y-D37.** La petición que da `404` en `TestLogRequests` es la que detecta mi M14.
- **Y-D38 y Y-D39.** Una etiqueta propia y `--network none` no cambian lo que se comprueba.
- **Y-D40.** Con `--profile fake`, `docker compose config` muestra también el servicio que tenía las `FAKE_YV_*`.
- **Y-D41.** El `429` de bolls.life llegó en la mitad que §16 no cambia, y la mitad `nvi`, que sí cambia, pasó entera. Después, el orquestador probó `rv1960` en los 5 temas (M-T-7).
- **Y-D42.** M2 es el caso de D49, y mi M2 da lo mismo.
- **Y-D43.** Repetir R4 con los paquetes que cambian es más de lo que pide §16.

### 12.7 Evidencia del ciclo en `AGENTS.md` (`6a27179`)

| # | En la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 38 | `2c9115f`, orquestador | `docs: record the NVI evidence in AGENTS.md`, el asunto que citaba la fila (§11.9). El resto de la fila no cambia | ✅ |
| 39 | `73dd9cd`, Reviewer | `review: final review of the NVI through API Biblia en español`: §11 de este archivo | ✅ |
| 40 | `5d35a07`, orquestador | `docs: record the decision to remove YouVersion`: «Actualización del entorno (2026-12-22)» de `docs/challenge.md`, que sólo crece | ✅ |
| 41 | `36cc305`, Planner | `plan: remove YouVersion`: contrato y §16 del plan, con D46–D57 y las tareas 61–69 | ✅ |
| 42 | `3cc37af`…`9dba9ce` (9), Worker | 9 commits, todos del Worker: las tareas 61–68, una por commit, y `worker-notes.md` (tarea 69). Lo que resume la fila coincide con el código (§12.2) y con `worker-notes.md` | ✅ |
| 43 | El commit `docs: record the YouVersion removal in AGENTS.md` | Es `6a27179`, del orquestador, y sólo toca `AGENTS.md`: los hashes de las filas 38 y 39, las filas 40–44 y un párrafo. La prueba en vivo que describe coincide con su informe (§12.5) | ✅ |
| 44 | El commit `review: removal of YouVersion` | Es este commit, con ese asunto exacto | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de este commit hay 132 commits, sin merges, y las filas 0–43 los cubren todos, cada uno en una sola fila: 120 hasta la fila 39 y 12 en las filas 40–43. La 44 es este commit. Autores: Worker 97, Project Setup 13, Reviewer 12 y Planner 10.
- **Los commits nuevos.** En los 12 commits desde `73dd9cd` coinciden autor y committer, y todos llevan `Co-Authored-By: Claude Opus 5.5`.
- **Roles.** El orquestador sólo toca `docs/challenge.md` y `AGENTS.md`, y el Planner, el contrato y su plan. Ningún commit del Worker toca el plan, el contrato, las revisiones, `AGENTS.md` ni `docs/challenge.md`.
- **El párrafo nuevo.** Es cierto que las filas 40–44 son un cuarto ciclo, abierto por el usuario, que la NVI sigue llegando de API Biblia en español y que M-T-19…M-T-23 y M-T-26 salieron del README. La frase siguiente no lo es: T-19 (§12.9).
- **El párrafo de los ciclos.** «No hubo ninguno en ninguna revisión ni re-verificación» sigue siendo cierto con esta revisión. «Todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron» volverá a serlo cuando T-19 se corrija y se re-verifique.

**Resultado:** los hashes, los rangos, los recuentos y los autores coinciden con Git, y el texto también, salvo una frase (T-19).

### 12.8 Ni texto bíblico real ni secretos

- **Las líneas nuevas.** Revisé las 880 líneas que se añaden de `73dd9cd` a `6a27179`. No hay ningún correo, ninguna clave ni nada con forma de clave, y tampoco texto bíblico: los textos de los tests son marcadores.
- **Mis pruebas.** Sólo usé el proveedor falso y valores inventados. No hay ningún `.env` en la copia de trabajo ni en mi clon. Los cinco archivos de M-T-24, con `VALOR=inventado`, estaban en una copia aparte, que borré.
- **Docker.** Borré todo lo que creé, también los dos volúmenes anónimos de `/data` que dejaron mis dos contenedores de la API sin compose. Los contenedores, las etiquetas de imagen, las redes y los volúmenes coinciden con la línea base. No toqué el contenedor del usuario ni otros proyectos.

### 12.9 Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado |
|---|---|---|---|---|
| T-19 | Sugerencia | `docs/challenge.md`, «Flujo de agentes» (evidencia del ciclo) | El párrafo de las filas 40–44 de `AGENTS.md` dice que las filas 26–39 citan seis pruebas retiradas, y sólo la 38 cita dos. | Abierto |

#### T-19 · `AGENTS.md`: «Las filas 26–39 las citan»

Lo introduce `6a27179`.

**Severidad:** Sugerencia. Es una inexactitud de hecho, pero sólo en el texto que resume el historial. Las filas coinciden con Git, y no afecta a ningún AC.

**Criterio afectado:** `docs/challenge.md`, «Flujo de agentes»: el historial de Git conserva la evidencia del ciclo, y `AGENTS.md` es la guía para leerla.

**Cómo reproducir** (desde la raíz del repo):

```bash
grep -n 'Las filas 26–39 las citan' AGENTS.md
for m in 19 20 21 22 23 26; do printf 'M-T-%s: ' $m; grep -E '^\| (2[6-9]|3[0-9]) \|' AGENTS.md | grep -cE "M-T-$m\b"; done
```

**Resultado esperado:** las filas 26–39 citan las pruebas de las que habla la frase.

**Resultado obtenido:** la frase sigue a «salieron del README las pruebas que usaban la clave, M-T-19 a M-T-23 y M-T-26». De las seis, sólo la fila 38 cita dos, M-T-22 y M-T-23. M-T-19, M-T-20, M-T-21 y M-T-26 no están en ninguna fila; sí en el plan y en `worker-notes.md`.

**Corrección sugerida** (orquestador, en `AGENTS.md`): por ejemplo, «La fila 38 cita dos de ellas, M-T-22 y M-T-23. Todas siguen en el historial de Git.»

### 12.10 Matriz de aceptación

Sustituye a la de §11.12.

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ | <ul><li>**`rv1960`:** Bible API y, si falla, bolls.life. `200` en los 5 temas, sin `attribution` (I-T-3…I-T-6, I-T-49, mi demo y la M-T-7 del orquestador).</li><li>**`nvi`:** Bible API y, si falla, API Biblia en español. `200` en los 5 temas, con las mismas tuplas y la línea de D36, sin ninguna clave (I-T-42, la LT-4 del Worker, mi demo y la M-T-7 del orquestador).</li></ul> |
| AC2 | ✅ | Favoritos no cambia en este ciclo. Un favorito `nvi` se guarda, el duplicado no crea otro, sigue después de recrear los contenedores y se borra (mi demo y la M-T-7 del orquestador) |
| AC3 | ✅ | `details.fallback` ya no tiene filas de YouVersion, y las que quedan coinciden con el contrato §5: `unsupported_version`, `upstream_status`, `invalid_payload`, y nada con `FALLBACK_ENABLED=false` (I-T-44, I-T-47, I-T-49 y §12.4) |
| AC4 | ✅ | Sin cambios: `internal/favorites` y sus tests no cambian desde `73dd9cd` |
| AC5 | ✅ | <ul><li>La suite pasa con `-race`, y cada commit del Worker deja todo en verde.</li><li>El contrato, el README, compose y `fake.env` coinciden con el código, sin ninguna clave ni `.env`.</li><li>`config` sólo lee las variables del contrato, y una `YOUVERSION_*` que quede no cambia nada.</li><li>T-19 es una sugerencia sobre el texto de `AGENTS.md`.</li></ul> |

### 12.11 Veredicto

**Aprobado con observaciones.**

- El plan cumple la decisión del usuario: YouVersion sale entero, y lo que funcionaba sigue igual. Bible API sigue siendo la fuente principal.
- El código cumple D46–D57, el plan de pruebas y la definición de terminado de §16, y coincide con el contrato.
- La suite pasa con `-race`, cada commit del Worker deja todo en verde, y las 14 mutaciones hacen fallar algún test. Una `YOUVERSION_*` que quede en el entorno no cambia nada.
- Sin bloqueantes. Queda abierta una sugerencia, T-19, sobre una frase de `AGENTS.md`.
- Favoritos no cambia, así que [`../favorites/review.md`](../favorites/review.md) tampoco.

## 13. Re-verificación de T-19 (2026-12-22)

Revisé `efb2521`, del orquestador, que sólo toca `AGENTS.md`. Lo hice en la copia de trabajo, con `git` y dos scripts propios fuera del repositorio: uno resuelve cada fila de la tabla «Evidencia del ciclo» contra el historial, y el otro compara `AGENTS.md` celda por celda con el de `9e7f375`. No ejecuté la suite ni pruebas en vivo, ni usé Docker: desde `6a27179`, el commit de §12.4, sólo cambian `AGENTS.md` y este archivo.

### 13.1 T-19 · Corregido (`efb2521`)

**Cambio:** `efb2521` sustituye la frase de T-19 por la que sugerí en §12.9: «La fila 38 cita dos de ellas, M-T-22 y M-T-23. Todas siguen en el historial de Git.» El mismo párrafo pasa a cubrir las filas 40–46.

**Cómo lo verifiqué:**

| Comprobación | Resultado |
|---|---|
| Los dos comandos de §12.9 | La frase antigua ya no está. En las filas 26–39, los recuentos siguen siendo 0, 0, 0, 1, 1 y 0: sólo la 38 cita alguna de las seis, M-T-22 y M-T-23, como dice ahora la frase. |
| Las pruebas M-T que cita cada una de las 47 filas | De las seis pruebas retiradas, sólo aparecen M-T-22 y M-T-23: en la fila 38 y en la 45, que describe esta corrección. Las otras citas (M-T-12 en la fila 7; M-T-7 y M-T-29 en la 43) son de pruebas que siguen en el README. |
| «Salieron del README … M-T-19 a M-T-23 y M-T-26» | Las pruebas que están en el README de `73dd9cd` y no en el de `efb2521` son exactamente esas seis. |
| «Todas siguen en el historial de Git» | Las seis están en el README de `73dd9cd`. |
| «Las filas 40–46 son un cuarto ciclo» | Las filas 45 y 46 son la corrección de T-19 y esta re-verificación, dentro de ese ciclo. La sección que cita el párrafo, «Actualización del entorno (2026-12-22)», está en `docs/challenge.md`. |

**Resultado:** **Corregido.** La frase coincide con las filas.

### 13.2 Evidencia del ciclo en `AGENTS.md` (`efb2521`)

**Cómo lo verifiqué:** el script resuelve cada fila contra `git rev-list` y `git log`: los hashes, los rangos con su recuento y su exclusión (fila 34), y los asuntos citados. Después comprueba que cada commit del historial está en una sola fila y que su autor es el agente de la fila.

| # | En la tabla | Lo que muestra Git | Resultado |
|---|---|---|---|
| 43 | `6a27179`, orquestador | `docs: record the YouVersion removal in AGENTS.md`, el asunto que citaba la fila (§12.7). El resto de la fila no cambia | ✅ |
| 44 | `9e7f375`, Reviewer: *Aprobado con observaciones*, sin bloqueantes, y la sugerencia T-19 | `review: removal of YouVersion`: §12 de este archivo, con ese veredicto (§12.11). T-19 trata de una frase de esta misma sección de `AGENTS.md` | ✅ |
| 45 | El commit `docs: fix agent-cycle evidence wording (T-19)` | Es `efb2521`, del orquestador, y sólo toca `AGENTS.md`: el párrafo del cuarto ciclo (las filas 40–46 y la frase de T-19), los hashes de las filas 43 y 44, la celda «Resultado» de la 44, las filas 45 y 46, y, en el párrafo de los ciclos, la lista de correcciones sólo de documentación | ✅ |
| 46 | El commit `review: re-verify T-19` | Es este commit, con ese asunto exacto | ✅ |

**Fuera de las filas:**

- **Totales.** Antes de este commit hay 134 commits, sin merges, y las filas 0–45 los cubren todos, cada uno en una sola fila: 120 hasta la fila 39, 12 en las filas 40–43 y uno en cada una de las filas 44 y 45. La 46 es este commit. Los recuentos de los rangos coinciden con Git, y cada commit es del agente de su fila. Autores: Worker 97, Project Setup 14, Reviewer 13 y Planner 10.
- **Los commits nuevos.** En los 14 commits desde `73dd9cd` coinciden autor y committer, y todos llevan `Co-Authored-By: Claude Opus 5.5`.
- **Orquestador.** Sus 14 commits sólo tocan `.gitignore`, `AGENTS.md` y `docs/challenge.md`, así que la introducción («no editó código, planes, README ni revisiones») sigue siendo cierta.
- **El párrafo de los ciclos.**
  - T-19 entra en la lista de correcciones sólo de documentación que fueron directo al commit de corrección. Es cierto: el único commit desde `9e7f375` es `efb2521`, que sólo toca `AGENTS.md`, y el Planner no cambió nada.
  - «No hubo ninguno en ninguna revisión ni re-verificación» sigue siendo cierto con §12 y con esta re-verificación.
  - «Todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron» vuelve a ser cierto con este commit: T-01…T-19, F-01 y F-02.
- **Nada más cambió.** De `9e7f375` a `efb2521` sólo cambia `AGENTS.md`, y en él sólo lo que dice la fila 45 de esta tabla. Las filas 0–42 y el resto del archivo son idénticos. El árbol de trabajo está limpio, sin archivos sin seguimiento ni `.env`.
- **Formato.** Las 47 filas tienen cinco celdas y van del 0 al 46 sin huecos. `git diff --check` no da nada, y `AGENTS.md` sigue con LF.

**Resultado:** los hashes, los rangos, los recuentos y los autores coinciden con Git, y el texto también.

### 13.3 Ni texto bíblico real ni secretos

- **Las líneas nuevas.** Las 6 líneas que añade `efb2521` son prosa, hashes y asuntos de commit: ni texto bíblico, ni claves, ni correos.
- **Mis comprobaciones.** Sólo leyeron Git y `AGENTS.md`. No hice peticiones a ningún proveedor ni usé Docker.

### 13.4 Veredicto

**Aprobado.**

- T-19 está corregido, con evidencia propia: la frase de `AGENTS.md` coincide con las filas.
- La sección de evidencia de `AGENTS.md` coincide con Git: cada commit está en una sola fila, con su hash, su recuento y su autor.
- Desde `9e7f375` sólo cambia `AGENTS.md`, así que el código sigue siendo el de §12, y la matriz de §12.10 sigue valiendo, ya sin la nota de T-19 en AC5.
- No hay hallazgos nuevos. T-01…T-19, F-01 y F-02 están corregidos, sin bloqueantes.
- Favoritos no cambia, así que [`../favorites/review.md`](../favorites/review.md) tampoco.
