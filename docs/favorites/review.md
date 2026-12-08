# Revisión · Slice 2 (favoritos con persistencia en archivo JSON)

| Campo | Valor |
|---|---|
| Revisor | Reviewer Agent |
| Commit revisado | `5d6fff6aa364da40eac254c550db2df661ff304a` (`docs: worker notes for the review corrections`, rama `main`) |
| Primera revisión | `ae3e553`, sobre `4e6ae3febd339e0d2fe839dc18be7a279915f132` (`docs: README and worker notes`) |
| Fecha | 2026-12-07 |
| Veredicto | **Aprobado** |

Sin hallazgos bloqueantes.

- **Primera revisión:** un hallazgo no bloqueante (F-01) y una sugerencia (F-02).
- **Re-verificación (§5):** los dos están corregidos, con evidencia propia. La regla nueva de F-02 es una lectura fiel del enunciado y no impide usar favoritos sin Bible API.

AC2, AC3 (parte de favoritos) y AC4 se siguen cumpliendo: concurrencia, reinicios, fallos de escritura reales y archivo corrupto en la primera revisión; reinicios, concurrencia y M-F-9 de nuevo sobre `5d6fff6`. No queda ningún hallazgo abierto en este slice.

Los hallazgos de README y Docker que afectan a ambos slices están en [`../topics/review.md`](../topics/review.md):

- T-02 también afectaba a `/api/v1/favorites/`; T-04 y T-05, al README. Los tres están corregidos.
- La sugerencia nueva T-06 sólo afecta a M-T-12 (Docker).

§1–§3 conservan la primera revisión tal como se hizo; §3 añade la columna de estado. §4 y §5 reflejan la re-verificación.

## 1. Revisión del plan

### 1.1 Cobertura de la especificación

| Requisito (`docs/challenge.md`) | Dónde lo cubren el plan o el contrato | Valoración |
|---|---|---|
| Guardar un tema del catálogo | plan §3 decisión 5; contrato §2.5; I-F-2, I-F-10 | ✅ |
| Guardar un versículo devuelto por la API, con su referencia, texto y versión | plan §3 decisión 3; I-F-3 (flujo `GET …/verses` → `POST`) | ✅ (ver F-02) |
| La misma referencia en dos versiones son dos favoritos | clave natural (§3 decisiones 1 y 2); U-F-17, I-F-6 | ✅ |
| Listar todos y eliminar cualquiera por su ID | contrato §2.4 y §2.6; I-F-2, I-F-11 | ✅ |
| Una sola lista local en un archivo JSON, vacía si el archivo no existe, que sobrevive a reinicios | plan §4.4; contrato §7; I-F-1, I-F-7 | ✅ |
| El listado funciona sin Bible API | `favorites` no importa `bibleapi`, así que no puede llamarlo; I-F-8 | ✅ |
| Sin base de datos ni autenticación | plan §2 | ✅ |
| Esquema JSON de cada tipo y formato común de errores | contrato §3 y §4 | ✅ |
| AC2: un duplicado no crea un segundo registro | devuelve `200` con el existente y no escribe; U-F-16, U-F-22, I-F-4, I-F-5 | ✅ |
| AC4: un fallo de escritura se informa y se conservan los favoritos previos | escritura atómica, y la memoria sólo cambia después de persistir; U-F-14, U-F-18, U-F-20, I-F-13…I-F-15 | ✅ |

### 1.2 Puntos fuertes

- **AC4 está bien resuelto:**
  - El repositorio trabaja sobre una copia, la guarda y sólo entonces la asigna, todo bajo un mutex.
  - U-F-14 inyecta un fallo en cada paso de la escritura atómica.
  - I-F-15 prueba con el `FileStore` real sin depender de permisos (pone un archivo donde debería estar el directorio).
  - Un duplicado nunca escribe, por lo que nunca puede producir E12.
- **Archivo corrupto:** el proceso no arranca, así que nunca sobrescribe datos que no pudo leer.
- **Validación:**
  - Un único `VALIDATION_ERROR` reúne todas las violaciones, ordenadas por campo.
  - La precedencia es explícita: E2 → E1 → E3 → E4 → E6.

### 1.3 Huecos, contradicciones y puntos no verificables

1. **«Versículo devuelto por la API» (→ F-02).** El contrato acepta cualquier referencia con libro válido, capítulo dentro del libro y versículo entre 1 y 176. Eso incluye versículos que no existen (por ejemplo, Salmos 150:176) o que la API nunca devuelve. Es una decisión documentada: el texto del cliente se acepta como válido y no se consulta al proveedor. Aun así, se podría acotar sin red, porque el catálogo está embebido.
2. **Guía manual en Windows (→ F-01).**
   - El §5.3 propone `--data @body.json` en PowerShell, pero no explica cómo crear el archivo sin BOM.
   - El contrato no dice qué hacer con un BOM ni con UTF-8 inválido.
3. **Detalles no especificados, pero coherentes y sin cambios necesarios:**
   - Los IDs son opacos y distinguen mayúsculas: un ID existente escrito en mayúsculas devuelve `404`.
   - `createdAt` tiene precisión de segundos; el orden lo da el array guardado.
   - El archivo se crea con permisos `0600`.

Las desviaciones F-D1…F-D8 de [`worker-notes.md`](worker-notes.md) son compatibles con el contrato:

- F-D1 mide las 2000 runas sobre el valor recibido, igual que `maxLength` en el esquema.
- F-D3 valida el archivo al cargarlo de forma más estricta que el plan, lo que refuerza AC4.

## 2. Verificaciones ejecutadas

Usé el mismo entorno y las mismas herramientas (fuera del repo) que en [`../topics/review.md`](../topics/review.md) §2. Allí están también las verificaciones comunes:

- `gofmt`, `go vet` y `go mod`;
- `go test -race`: 136 PASS, 0 FAIL, 0 carreras;
- el camino Docker desde un clon limpio.

### 2.1 Tests y mutación del slice

| Verificación | Resultado |
|---|---|
| Cobertura de `internal/favorites` | 96.6 % |
| Trazabilidad | Los 41 IDs del plan (U-F-1…U-F-23, I-F-1…I-F-18) aparecen en los tests. |
| U-F-22 con `-race` | Pasa: 50 `Add` del mismo favorito más 50 distintos. |
| Mutación (7 mutaciones sobre un clon temporal) | Los tests detectan las 7: asignar en memoria antes de persistir (en `Add` y en `Delete`), aceptar datos tras el objeto JSON, responder `201` a un duplicado, dejar el archivo temporal tras un fallo, no recortar `text` y aceptar campos desconocidos. |

### 2.2 Caja negra con Docker (clon limpio, perfil `fake`)

**Suite `favorites` del verificador: 160/160.**

| Código | Casos |
|---|---|
| E1 | Vacío, `{`, `[]`, `"x"`, `null`, `42`, `{} {}`, datos tras el objeto. |
| E2 | Exactamente 65 536 B → `201`; 65 537 B y 1 MiB → `413` con `maxBytes`. |
| E3 | 14 casos. |
| E4 | 76 casos, con `details.fields` exactos y ordenados. |
| E6 | Tema inexistente → `404 TOPIC_NOT_FOUND`. |
| E7 | IDs raros: UUID inexistente, mayúsculas, `%20`, `..`, `é`, 5000 caracteres. |
| E13 | 5 casos de duplicado. |

La suite también comprueba:

- la precedencia E2→E1, E3→E4 y E4→E6;
- que sin `Content-Type`, o con `text/plain`, se responde `201`;
- que las peticiones inválidas no cambian la lista.

**Otras verificaciones:**

| Verificación | Resultado |
|---|---|
| Suite `concurrency` (5 ejecuciones) | 20 `POST` duplicados en paralelo → un `201` y 19 `200`, todos con el mismo `id`. 20 distintos → 20 × `201`. 20 `DELETE` del mismo favorito → un `204` y 19 `404`. Los `GET` durante las escrituras no fallan y no hay claves naturales duplicadas. |
| Pruebas manuales M-F-1…M-F-6 y M-F-8 | Resultado esperado según el plan. |
| Flujo I-F-3 de punta a punta | Un versículo de `GET …/verses?version=nvi`, con `"type":"verse"` añadido → `201` con los mismos `book`, `chapter`, `verse`, `text` y `version`. |
| M-F-5 (reinicio) | Tanto con `docker compose restart api` como con `down` + `up`: el listado es idéntico byte a byte (`id`, `createdAt` y orden). |
| Archivo en el volumen | JSON válido con `schemaVersion:1`; propietario uid `10001`; modo `0600`; ningún `.favorites-*.tmp`. |
| M-F-7 (proveedor detenido) | `GET`, `POST` y `DELETE` → `200`, `201` y `204`. Sólo los versículos fallan (`502 network`). |
| Listado sin archivo | Devuelve `{"favorites":[]}` y no crea el archivo. |
| Casos adicionales | JSON con 20 000 niveles de anidamiento → `400 INVALID_JSON`; cuerpo *chunked* de más de 64 KiB → `413`. |

### 2.3 AC4 · Fallos de escritura reales

| Escenario | Resultado |
|---|---|
| M-F-9: `docker compose exec -u root api chmod 0555 /data` | `POST` de un favorito nuevo → `500 STORAGE_WRITE_FAILED`, sin `details` y con el mensaje «No se pudo guardar el favorito; los favoritos anteriores se conservan.». `DELETE` → `500`. `POST` de un duplicado → `200` (no escribe). El `GET` no cambia y el SHA-256 del archivo tampoco. La causa (`permission denied`) sólo aparece en el log. |
| Reinicio con `/data` en sólo lectura | El listado sigue intacto y `POST` sigue dando `500`. |
| `chmod 0755 /data` | `POST` → `201`. |
| Disco lleno (tmpfs de 8 KiB montado en `/data`) | Las primeras 13 creaciones funcionan; la 14.ª → `500` (log: `write temp file: no space left on device`). Los 13 favoritos siguen en el listado y en disco, con JSON válido y sin temporales. Tras un `DELETE` (`204`), la siguiente creación → `201` y la posterior → `500`. |
| Archivo corrupto al arrancar: JSON roto, `schemaVersion:2`, archivo vacío, sin `schemaVersion` o con un `id` duplicado | El proceso termina con código 1 y el mensaje `favorites file /data/favorites.json is corrupt: …`. El SHA-256 del archivo no cambia. |

### 2.4 AC5 · Camino con Go y uso desde Windows

- **Clon limpio con los comandos del README**, dentro de `golang:1.27`: suite `favorites` 160/160 y `concurrency` 6/6. Por defecto, `data/favorites.json` se crea relativo al directorio de trabajo y Git lo ignora.
- **M-F-10:** con `FAVORITES_FILE=./tmp/fav.json go run ./cmd/api`, los favoritos persisten entre reinicios con SIGINT y el apagado ordenado queda registrado. Git ignora `tmp/`.
- **PowerShell 5.1 con `curl.exe --data "@body.json"`**, como indica el README (→ F-01):
  - si el archivo se crea con `Out-File` o con `Set-Content -Encoding utf8` → `400 INVALID_JSON`;
  - con `Set-Content` sin opciones (ANSI) → `201`, pero el `—` se guarda como `U+FFFD`;
  - con `[IO.File]::WriteAllText` → `201`.

## 3. Hallazgos

| ID | Severidad | Criterio afectado | Resumen | Estado (§5) |
|---|---|---|---|---|
| F-01 | No bloqueante | AC5 (README); AC2 (M-F-2 y M-F-4 en PowerShell) | Un cuerpo JSON creado con los cmdlets habituales de PowerShell 5.1 lleva BOM y la API responde `400 INVALID_JSON`; si se guarda en ANSI, el texto se corrompe sin error. | Corregido |
| F-02 | Sugerencia | Enunciado («versículo devuelto por la API»); contrato §2.5 | Se acepta como favorito cualquier referencia dentro de rango, aunque el versículo no exista (Salmos 150:176). | Corregido |

Hallazgos que afectan a ambos slices, descritos en [`../topics/review.md`](../topics/review.md):

- **T-02:** `GET /api/v1/favorites/` → `301` con HTML; `POST /api/v1/favorites/` → `307`. Corregido.
- **T-04 y T-05:** problemas del README en shells de Windows. Corregidos.

### F-01 · PowerShell: `--data "@body.json"` falla con BOM y corrompe el texto en ANSI

**Severidad:** No bloqueante. La API cumple el contrato (JSON en UTF-8), pero la guía manual del README no funciona tal cual en PowerShell: M-F-2 y M-F-4 devuelven `400`.

**Criterio afectado:**

- AC5: el README debe permitir ejecutar el proyecto desde un clon limpio, incluida la guía manual en PowerShell.
- AC2: los pasos manuales de creación.
- Contrato §1: JSON en UTF-8.

**Cómo reproducir** (Windows PowerShell 5.1, con la demo en marcha):

```powershell
'{"type":"topic","topicId":"baptism"}' | Set-Content -Encoding utf8 body.json   # o: | Out-File body.json
curl.exe -i -X POST localhost:8080/api/v1/favorites --data "@body.json"

Set-Content body2.json '{"type":"verse","book":"Juan","chapter":3,"verse":16,"text":"[rv1960] Juan 3:16 — texto de prueba","version":"rv1960"}'
curl.exe -s -X POST localhost:8080/api/v1/favorites --data "@body2.json"
```

**Resultado esperado:** `201`, igual que con bash, o bien que el README indique una forma de crear un archivo válido.

**Resultado obtenido:**

- **Primer `POST`:** `400 INVALID_JSON`, porque el archivo empieza con el BOM UTF-8 (`EF BB BF`). En una instalación estándar de PS 5.1, `Out-File` escribe por defecto UTF-16 LE con BOM; comprobé con `favorites.DecodeCreate` que esa codificación también da `INVALID_JSON`.
- **Segundo `POST`:** `201`, pero `text` queda guardado como `"[rv1960] Juan 3:16 � texto de prueba"`. En ANSI, el `—` es el byte `0x97`, que no es UTF-8 válido, y `encoding/json` lo sustituye sin avisar.
- **Lo que sí funciona:** `[IO.File]::WriteAllText("$PWD\body.json", '{"type":"topic","topicId":"baptism"}')`, que escribe UTF-8 sin BOM → `201`.

**Corrección sugerida:**

- En el README, indicar cómo crear los cuerpos: `[IO.File]::WriteAllText(...)`, o `Set-Content -Encoding utf8NoBOM` en PowerShell 7.
- Opcional, y sólo tras actualizar el contrato con un commit `plan:`:
  - ignorar un BOM UTF-8 inicial (RFC 8259 §8.1 permite que el parser lo ignore);
  - rechazar el UTF-8 inválido con `INVALID_JSON` en lugar de sustituirlo.

### F-02 · Se acepta cualquier versículo dentro de rango, no sólo los que devuelve la API

**Severidad:** Sugerencia. Es una decisión documentada (plan §3, decisión 3; contrato §2.5), no contradice el contrato y AC2 se cumple. La señalo porque el enunciado habla de guardar «un versículo devuelto por la API».

**Criterio afectado:**

- El alcance funcional de favoritos en `docs/challenge.md`.
- Contrato §2.5 y §3, que permiten `verse` entre 1 y 176.

**Cómo reproducir:**

```bash
curl -si -X POST localhost:8080/api/v1/favorites \
  -d '{"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}'
```

**Resultado esperado** (leyendo el enunciado de forma estricta): `400 VALIDATION_ERROR`, porque Salmos 150 sólo tiene 6 versículos y ningún tema del catálogo devuelve esa referencia.

**Resultado obtenido:** `201`. El favorito `Salmos 150:176` se guarda con el texto enviado. El verificador también lo comprobó con un texto de 2000 runas.

**Corrección sugerida** (requiere un commit `plan:` que actualice el contrato §2.5 y §3): aceptar sólo tuplas (libro, capítulo, versículo) que estén en las referencias del catálogo embebido.

- Funciona sin red, así que favoritos sigue funcionando con Bible API caída.
- El `text` se seguiría aceptando tal como lo envía el cliente.

## 4. Matriz de aceptación

| AC | Estado | Evidencia |
|---|---|---|
| AC1 | ✅ | Ver [`../topics/review.md`](../topics/review.md) §4. |
| AC2 | ✅ | Se crean, listan y eliminan favoritos de ambos tipos (M-F-1…M-F-6 y suite `favorites`, 158/158 en `5d6fff6`). Un duplicado responde `200` con el mismo `id` y no escribe. La misma referencia en dos versiones da dos favoritos. Los 66 versículos que devuelve la API se pueden guardar (I-F-22). Tras un reinicio (`restart` o `down`/`up`) el listado es idéntico. 20 duplicados concurrentes dejan un solo registro: 5 de 5 ejecuciones en la primera revisión y 2 de 2 con `Juan 15:16`. Funciona con el proveedor caído (M-F-7). |
| AC3 | ✅ | Verificados de caja negra E1, E2, E3, E4, E6, E7 y E13, con sus `details`. La precedencia es E2→BOM→E1→E3→E4/E17→E6. E17 tiene el texto exacto del contrato y se acumula ordenado. E12, en §2.3 y en M-F-9 de §5. E14: las variantes de `/api/v1/favorites/` dan `404` sin redirección. E15: `PUT`, `PATCH` y `GET /favorites/{id}` → `405`. Las peticiones inválidas no cambian la lista. |
| AC4 | ✅ | Con `chmod 0555` y con el disco lleno: `500 STORAGE_WRITE_FAILED`, y el listado y el archivo (mismo SHA-256) quedan intactos, también tras reiniciar. Se recupera al restaurar los permisos y no deja temporales. M-F-9 repetido en `5d6fff6` da el mismo resultado. Con el archivo corrupto, la API no arranca ni lo modifica. Los tests detectan las mutaciones que asignan en memoria antes de persistir. |
| AC5 | ✅ | La implementación coincide con el contrato §1 (BOM), §2.4–2.6 (E17), §3, §5 y §7 (E17 no se aplica al cargar). Desde un clon limpio, siguiendo el README, funciona con Docker y con Go. La guía de PowerShell ya funciona (M-F-11) y sus advertencias, igual que la nota sobre `curl` en Git Bash, coinciden con lo observado. |

## 5. Re-verificación

Re-verifiqué sobre `5d6fff6`, con el mismo entorno y las mismas herramientas que en [`../topics/review.md`](../topics/review.md) §5. Allí están también la enmienda de T-01…T-03 y las regresiones comunes: `go test -race` (170 PASS, 0 FAIL, 0 carreras), el camino Docker desde un clon limpio y la mutación de T-01/T-02.

### 5.1 Enmienda del plan (`7118bd2`)

**F-02 es una lectura fiel de «un versículo devuelto por la API».** Los versículos que devuelve `GET /topics/{id}/verses` son exactamente las tuplas del catálogo expandido, en cualquiera de las dos versiones y con el texto de Bible API. E17 acepta justo esas:

- **De caja negra (propiedad I-F-22).** Los 66 versículos que devuelve la API (33 tuplas × 2 versiones) → 66 × `201`. Al reenviarlos → 66 × `200` con el mismo `id`. Cualquier otra tupla → `400`.
- **Funciona sin red.** La regla usa el catálogo embebido, así que favoritos sigue funcionando sin Bible API. Lo comprobé con el proveedor caído: los temas → `502 network`, y aun así `Juan 15:16` → `201` y `Salmos 150:176` → `400` (E17).
- **El `text` se acepta tal como lo envía el cliente** (plan §3, decisión 3). Comprobarlo exigiría llamar al proveedor y rompería el funcionamiento sin red.

**E17 no se aplica al cargar** (contrato §7). Los favoritos antiguos fuera del catálogo siguen cargándose, listándose y borrándose. Si se vuelven a enviar, la respuesta es `400`, porque la validación va antes de la detección de duplicados. Está documentado en el contrato §5.

**F-01.** Contrato §1 y E1; plan §4.5, paso 2. El plan §9 descarta de forma explícita rechazar el UTF-8 inválido, y el README lo advierte. Es coherente con mi sugerencia, que era opcional.

**Desviaciones F-C1…F-C7.** Son compatibles con el contrato. En F-C6, un libro desconocido puede dejar `chapterOK = true`, pero no se nota desde fuera: E17 también exige `bookOK`.

### 5.2 Estado por hallazgo

| ID | Estado | Commits |
|---|---|---|
| F-01 | **Corregido** | `7118bd2`, `3a1aa62`; añadido: la nota del README sobre `curl` en `09e6964` |
| F-02 | **Corregido** | `7118bd2`, `c77f5de` |
| T-02, T-04, T-05 (compartidos) | **Corregidos** | ver [`../topics/review.md`](../topics/review.md) §5 |

#### F-01 · Corregido

**Cómo lo verifiqué:** la reproducción de §3 en PowerShell 5.1, con `powershell.exe -NoProfile` (ACP 1252, `$OutputEncoding` US-ASCII), y `curl.exe --data "@…"` contra el clon limpio.

| Cómo se crea el cuerpo | Primeros bytes | Resultado |
|---|---|---|
| M-F-11: `Set-Content -Encoding utf8` | `EF BB BF 7B` | `201`; al repetirlo, `200` con el mismo `id` |
| `Out-File` y `>` | `FF FE 7B 00` | `400 INVALID_JSON` |
| `Set-Content` sin `-Encoding` (ANSI) | — | `201`, pero `—`, `á` y `é` se guardan como `U+FFFD` |
| `[IO.File]::WriteAllText` | — | `201`, con `U+2014 U+00E1 U+00E9` intactos |
| Canalizado: `… \| curl.exe --data "@-"` | — | `201`, con `?` en lugar de esos caracteres |

Las tres advertencias del README coinciden con lo observado.

**Caja negra (suite `bom`, 40/40):**

- Con un BOM → `201`. Sin BOM, o de nuevo con BOM → `200` con el mismo `id`. Con BOM, el `—` y las tildes se conservan.
- Dan `400 INVALID_JSON`, sin `details`:
  - dos BOM;
  - un BOM tras un espacio o tras un salto de línea;
  - sólo el BOM, o BOM más espacios;
  - un BOM dentro del objeto o detrás de él;
  - UTF-16 LE o BE con BOM, y UTF-16 LE sin BOM;
  - BOM+`[]`.
- BOM+`{}` y BOM+`"Topic"` → `400 UNKNOWN_FAVORITE_TYPE`.
- BOM+`{"type":"verse"}` → E4 con los 5 campos. BOM+`Salmos 150:176` → E17.
- Límite de tamaño, con el BOM contado:
  - 65 536 B con BOM incluido → se decodifica (`200`);
  - 65 534 B sin BOM → `200`;
  - ese mismo cuerpo con BOM (65 537 B) → `413` con `maxBytes:65536`.
- Las peticiones inválidas no cambian la lista.

**Nota nueva del README sobre `curl` en Git Bash (`09e6964`):** es exacta en este equipo (ACP 1252).

- `/mingw64/bin/curl -d '…—…'` → `201`, pero el texto se guarda con `EF BF BD`.
- `/c/Windows/System32/curl.exe -d '…'` → se guarda `E2 80 94`, intacto.
- `curl --data-binary @body.json` (y también `-d @body.json`) → intacto.
- Los cuerpos sólo ASCII funcionan con los dos `curl`.

#### F-02 · Corregido

**Cómo lo verifiqué:** la reproducción de §3 (`Salmos 150:176`) y la suite `e17` (63/63) contra el clon limpio.

**Resultado:**

- **Reproducción de §3:** `400 VALIDATION_ERROR` con una sola entrada, `verse`, y el texto exacto del contrato: `no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)`.
- **El mensaje usa el nombre canónico:** `salmos` → «Salmos»; `1-corintios` 12:23 → «1 Corintios 12:23»; `GENESIS` 2:8 → «Génesis 2:8».
- **Justo fuera de los rangos del catálogo** → `400`: `1 Corintios 11:22` y `11:27`; `Juan 3:16`, `15:15`, `15:17` y `15:99`; `Mateo 26:29`.
- **Dentro del catálogo** → `201`: `1 Corintios 11:23` y `11:26` (con *slug*), `JUAN 15:16` y `genesis 3:21` en `nvi`. El duplicado enviado con *slug* → `200`.
- **Acumulación con otras incidencias, ordenadas por campo:** `[text, verse]`, `[verse, version]`, `[a, verse]` y `[text, verse, version, zz]`.
- **Cuándo no se evalúa E17:** cuando `book`, `chapter` o `verse` ya tienen su propia incidencia. En esos casos `verse` nunca lleva dos entradas ni el texto de E17. Probé:
  - libro desconocido, vacío o ausente;
  - capítulo mayor que los del libro, `"15"` o `null`;
  - versículo 177, 0, `16.0` o ausente.
- **Precedencia:** E1, E2 y E3 ganan a E17. Un `topic` con campos de versículo → campos desconocidos (E4), no E17.
- **Sin efectos laterales:** las peticiones rechazadas no cambian la lista.
- **Favoritos antiguos.** Archivo con `Salmos 150:176` y `Juan 3:16` en un volumen con propietario `10001`, y la API sin proveedor alcanzable:
  - cargan y se listan sin cambios;
  - al reenviarlos → `400` E17, no `200`;
  - el duplicado del tema antiguo → `200` con su `id`;
  - `DELETE` → `204`, y repetido → `404`;
  - tras `docker restart`, el borrado persiste y el otro se borra con `204`;
  - el log no muestra errores de carga.
- **Suites de regresión, ajustadas a versículos del catálogo:**
  - `favorites` 158/158;
  - `concurrency` 7/7 dos veces: 20 duplicados de `Juan 15:16` → un `201` y 19 `200`; 20 tuplas distintas del catálogo → 20 × `201`;
  - el listado es idéntico tras `restart` y tras `down`/`up`;
  - M-F-7: con el proveedor detenido, `GET` → `200`, `POST` de un versículo del catálogo → `201`, `Salmos 150:176` → `400` y `DELETE` → `204`;
  - M-F-9 (AC4): `chmod 0555` → `500 STORAGE_WRITE_FAILED`, el listado no cambia; tras `chmod 0755` → `201`, sin temporales.
- **Mutación (clon temporal):** los tests detectan las 11 mutaciones de F-01/F-02.
  - F-01: quitar `TrimPrefix`, quitar todos los BOM, aceptar un BOM tras espacios.
  - E17: quitarlo, o evaluarlo aunque otra incidencia ya afecte a `book`, `chapter` o `verse`.
  - `HasVerse`: con `verse < r.To`, con `r.From < verse`, o sin comparar el capítulo.
  - El mensaje: cambiar el texto, o usar el *slug* en lugar del nombre canónico.
  - No ordenar las incidencias.

### 5.3 Veredicto

**Aprobado.** F-01 y F-02 están corregidos y no hay hallazgos nuevos en este slice. La sugerencia T-06 sólo afecta a M-T-12 (Docker) y está en la revisión de topics.
