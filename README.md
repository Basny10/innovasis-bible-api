# Innovasis Bible API

API REST en Go (Gin) que devuelve versículos en español por tema (Reina Valera 1960 o Nueva Versión Internacional) obtenidos de [Bible API](https://docs-bible-api.netlify.app/api/verses), y permite guardar temas y versículos favoritos en un archivo JSON local. Si Bible API falla, responden unos respaldos automáticos que no necesitan clave ni configuración: [bolls.life](https://bolls.life) para `rv1960` y [API Biblia en español](https://samueldaviddelacruz.github.io/spanish-bible-api) para `nvi`.

- Especificación: [`docs/challenge.md`](docs/challenge.md)
- **Contrato HTTP (fuente de verdad)**: [`docs/contract.md`](docs/contract.md)
- Planes por slice: [`docs/topics/plan.md`](docs/topics/plan.md), [`docs/favorites/plan.md`](docs/favorites/plan.md)
- Notas del Worker (desviaciones del plan): [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md), [`docs/favorites/worker-notes.md`](docs/favorites/worker-notes.md)
- Flujo de agentes: [`AGENTS.md`](AGENTS.md)

> **Aviso sobre el proveedor (2026-12-09; ampliado el 2026-12-18 y revisado el 2026-12-22).** Bible API se mudó a `https://bibleapi.atticus64.deno.net`, el nuevo valor por defecto de `BIBLE_API_BASE_URL` (el host anterior, `bible-api.deno.dev`, ya no resuelve en DNS). Pero el host nuevo **no tiene datos de versículos**: toda lectura responde `200 []`. Por eso el servicio usa **respaldos automáticos**:
>
> | Versión | Proveedores, en orden |
> |---|---|
> | `rv1960` | Bible API → bolls.life |
> | `nvi` | Bible API → API Biblia en español |
>
> - Bible API se consulta siempre primero. Si falla por cualquier motivo, falta de datos incluida, se pide el **tema completo** al respaldo de la versión. Una respuesta nunca mezcla proveedores, y el campo `provider` (`"bible-api"`, `"bolls.life"` o `"spanish-bible-api"`) dice cuál sirvió el texto.
> - **NVI sin clave (2026-12-18).** Sin configurar nada, `nvi` llega de [API Biblia en español](https://samueldaviddelacruz.github.io/spanish-bible-api). Es un proyecto independiente: no indica con qué licencia sirve los textos, no garantiza el servicio y podría desaparecer o retirar la NVI. Si eso ocurre, `nvi` responde `502 PROVIDER_ERROR` con `details.fallback.provider: "spanish-bible-api"`. Nunca se sirve otra traducción con la etiqueta `nvi`.
> - **Crédito de la NVI.** Toda respuesta `nvi` lleva `attribution`, el crédito de la traducción, que es siempre la misma línea, y el cliente debe mostrarlo junto al texto.
> - **bolls.life sólo cubre `rv1960`**, porque tiene retirada la NVI.
> - **Límite de tasa de bolls.life (2026-12-10).** bolls.life limita la tasa: responde `429`, sin `Retry-After`, y el bloqueo dura minutos. El síntoma es un `502 PROVIDER_ERROR` con `details.fallback.upstreamStatus: 429`. Espere unos 5 minutos y repita; no lance M-T-7 justo después de las pruebas en vivo. Para no provocarlo, el respaldo pide cada tema en **una sola petición** (`POST /get-verses/`), sin reintentos, y guarda sus éxitos en una **caché en memoria**: un tema ya servido no vuelve a llamar a bolls.life durante `FALLBACK_CACHE_TTL` (por defecto `24h`) mientras el proceso siga vivo. Bible API se sigue consultando primero en cada petición.
> - Es una desviación consciente del enunciado («el texto se recupera de Bible API»), documentada en el contrato (§2.3). `FALLBACK_ENABLED=false` restaura el comportamiento estricto: sin ningún respaldo, los versículos responden `502 PROVIDER_ERROR` con `reason: "invalid_payload"`.
> - Para una demo sin red use el **proveedor falso** incluido (`cmd/fakeprovider`). Emula a los tres proveedores con **texto de marcador** (`[rv1960] Juan 15:16 — texto de prueba`), nunca con texto bíblico real.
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

# Proveedores reales (valores por defecto): Bible API y, como respaldos sin
# clave, bolls.life (rv1960) y API Biblia en español (nvi)
docker compose up --build
```

La API queda en `http://localhost:8080`. No hace falta ninguna clave ni configuración. Hoy (Bible API sin datos), `rv1960` responde `200` con `"provider":"bolls.life"`, salvo cuando bolls.life limita la tasa, y `nvi` responde `200` con `"provider":"spanish-bible-api"` y su `attribution`.

### Demos sin red

Este comando, igual en bash y en PowerShell, arranca la API y el proveedor falso (perfil `fake`), que queda en `http://localhost:8081`:

```bash
docker compose --env-file fake.env --profile fake up --build
```

El archivo [`fake.env`](fake.env) apunta las URLs de los tres proveedores al falso. Con `--env-file`, Compose lo lee **en lugar del `.env`**, si lo hubiera. No omita `--env-file fake.env`: sin él, la API usaría los proveedores reales. Las variables de la sesión tienen prioridad sobre el archivo, así que quite antes las que haya definido (ver [«Detener y volver a los valores por defecto»](#detener-y-volver-a-los-valores-por-defecto)).

Cada variante sólo añade sus propias variables. En bash, delante del comando:

```bash
# Los respaldos: el Bible API falso responde sin datos, como el real hoy, y contestan
# el bolls.life falso (rv1960, M-T-14) y la API Biblia en español falsa (nvi, M-T-25)
FAKE_PROVIDER_EMPTY=true docker compose --env-file fake.env --profile fake up --build

# API Biblia en español sirve otra traducción, o falla: 502, nunca otro texto (M-T-27)
FAKE_PROVIDER_EMPTY=true FAKE_SB_OTHER_TRANSLATION=true docker compose --env-file fake.env --profile fake up --build
FAKE_PROVIDER_EMPTY=true FAKE_SB_FAIL_STATUS=503 docker compose --env-file fake.env --profile fake up --build

# Caché de API Biblia en español según su Cache-Control (M-T-28)
FAKE_PROVIDER_EMPTY=true FAKE_SB_CACHE_CONTROL="public, max-age=60" docker compose --env-file fake.env --profile fake up --build

# 502 upstream_status y 504 timeout de Bible API, sin respaldos para aislarlos (M-T-8 y M-T-9)
FALLBACK_ENABLED=false FAKE_PROVIDER_FAIL_STATUS=500 docker compose --env-file fake.env --profile fake up --build
FALLBACK_ENABLED=false FAKE_PROVIDER_DELAY=10s docker compose --env-file fake.env --profile fake up --build

# Fallan Bible API y bolls.life: error de Bible API con details.fallback (M-T-15 y M-T-16)
FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503 docker compose --env-file fake.env --profile fake up --build
FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s docker compose --env-file fake.env --profile fake up --build

# bolls.life sin caché (M-T-17), y limitando la tasa con 429 (M-T-18)
FAKE_PROVIDER_EMPTY=true FALLBACK_CACHE_TTL=0 docker compose --env-file fake.env --profile fake up --build
FAKE_PROVIDER_EMPTY=true FAKE_BOLLS_FAIL_STATUS=429 docker compose --env-file fake.env --profile fake up --build
```

En PowerShell, `$env:VAR` dura toda la sesión, así que cada variante tiene tres pasos: definir sus variables, arrancar y, al terminar (Ctrl+C), quitarlas. Con las demás variantes de la lista se hace igual:

```powershell
# Los respaldos (M-T-14 y M-T-25)
$env:FAKE_PROVIDER_EMPTY = "true"
docker compose --env-file fake.env --profile fake up --build
Remove-Item Env:FAKE_PROVIDER_EMPTY

# 502 upstream_status de Bible API sin respaldos (M-T-8; para el 504 de M-T-9, use $env:FAKE_PROVIDER_DELAY = "10s" en lugar de FAKE_PROVIDER_FAIL_STATUS)
$env:FALLBACK_ENABLED = "false"; $env:FAKE_PROVIDER_FAIL_STATUS = "500"
docker compose --env-file fake.env --profile fake up --build
Remove-Item Env:FALLBACK_*, Env:FAKE_PROVIDER_*   # con comodines, sirve para las dos variantes
```

### Otras variantes con los proveedores reales

```bash
# Comportamiento estricto del enunciado, sin respaldos (hoy: 502 "invalid_payload"; M-T-13 y M-T-29)
FALLBACK_ENABLED=false docker compose up --build

# Sin API Biblia en español: nvi responde 502 con details.fallback unsupported_version (M-T-29)
SPANISH_BIBLE_ENABLED=false docker compose up --build

# Otro proveedor compatible con Bible API
BIBLE_API_BASE_URL=https://mi-espejo-de-bible-api.example docker compose up --build
```

### Detener y volver a los valores por defecto

```bash
docker compose --profile fake down      # conserva los favoritos
docker compose --profile fake down -v   # borra también los favoritos
```

En PowerShell, antes de volver a los proveedores reales (M-T-7), quite además todas las variables de la sesión:

```powershell
docker compose --profile fake down
Remove-Item Env:BIBLE_API_*, Env:FALLBACK_*, Env:SPANISH_BIBLE_*, Env:FAKE_*
docker compose up --build
```

Quitar una variable de la sesión no toca un `.env`, si lo hubiera: `docker compose up` lo sigue leyendo. El servicio no necesita ninguno (ver «Archivo `.env`» en [«Variables de entorno»](#variables-de-entorno)).

Para comprobar qué URLs usará la API: `docker compose config | grep -E "BIBLE_API_BASE_URL|FALLBACK_|SPANISH_BIBLE_"` (bash) o `docker compose config | Select-String "BIBLE_API_BASE_URL|FALLBACK_|SPANISH_BIBLE_"` (PowerShell); para una demo, `docker compose --env-file fake.env config` con el mismo filtro.

### La imagen

La imagen se construye en varias etapas, corre como usuario no root (`uid 10001`) y guarda los favoritos en el volumen con nombre `favorites-data` montado en `/data` (`FAVORITES_FILE=/data/favorites.json`). Su `HEALTHCHECK` consulta `/health` en el `PORT` configurado (por defecto `8080`), así que con `docker run -e PORT=9090 -p 9090:9090 …` el contenedor también queda `healthy` (M-T-12).

## Ejecutar con Go

Dos terminales desde la raíz del repo. Aquí no sirve `fake.env`, porque usa el nombre del servicio de Compose:

```bash
# Terminal 1: proveedor falso en :8081 (emula a los tres proveedores)
go run ./cmd/fakeprovider

# Terminal 2: API en :8080 apuntando al proveedor falso
BIBLE_API_BASE_URL=http://localhost:8081 FALLBACK_BASE_URL=http://localhost:8081 SPANISH_BIBLE_BASE_URL=http://localhost:8081 go run ./cmd/api
```

PowerShell (terminal 2):

```powershell
$env:BIBLE_API_BASE_URL = "http://localhost:8081"; $env:FALLBACK_BASE_URL = "http://localhost:8081"
$env:SPANISH_BIBLE_BASE_URL = "http://localhost:8081"
go run ./cmd/api
# Al terminar (Ctrl+C), quite las variables de la sesión:
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:SPANISH_BIBLE_BASE_URL
```

Sin variables, `go run ./cmd/api` usa los proveedores reales.

Los favoritos se guardan por defecto en `data/favorites.json` (relativo al directorio de trabajo; ignorado por Git).

## Variables de entorno

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. El `HEALTHCHECK` de la imagen consulta `/health` en este puerto. |
| `BIBLE_API_BASE_URL` | `https://bibleapi.atticus64.deno.net` | URL base del proveedor principal (la `/` final se recorta). Hoy responde `200` sin datos a toda lectura de versículos, así que el texto lo sirve el respaldo. Se mantiene por defecto para volver a Bible API sin cambios el día que recargue sus datos. Proveedor falso: `http://localhost:8081` (Go) o `http://fakeprovider:8081` (compose). |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo **total** (formato `time.ParseDuration`, > 0) del intento con Bible API: todas las referencias de un tema. |
| `FALLBACK_ENABLED` | `true` | Activa **todos** los respaldos: bolls.life y API Biblia en español. Valores de `strconv.ParseBool` (`true`/`false`, `1`/`0`, `t`/`f`, `TRUE`/`FALSE`, `True`/`False`). Con `false` sólo se usa Bible API y los errores no llevan `details.fallback`. |
| `FALLBACK_BASE_URL` | `https://bolls.life` | URL base del respaldo (misma validación que `BIBLE_API_BASE_URL`). Habla la API de bolls.life (`POST {base}/get-verses/`, una petición por tema), así que sólo puede apuntar a bolls.life o al proveedor falso. |
| `FALLBACK_TIMEOUT` | `5s` | Plazo total (> 0) del intento con bolls.life. Los dos plazos son separados y uno sigue al otro: el peor caso de una petición `rv1960` es `BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT` (10 s por defecto). |
| `FALLBACK_CACHE_TTL` | `24h` | Vida (formato `time.ParseDuration`, ≥ 0) de cada éxito de bolls.life en la caché en memoria, por tema y versión. `0` desactiva la caché. Sólo se consulta cuando Bible API ya falló, así que Bible API sigue respondiendo primero en cada petición. Es de cada proceso, se pierde al reiniciar y nunca se escribe en disco ni en los logs. No afecta a API Biblia en español, cuya caché sigue el `Cache-Control` de cada respuesta. |
| `SPANISH_BIBLE_ENABLED` | `true` | Interruptor de API Biblia en español, el respaldo de `nvi`, con los valores de `strconv.ParseBool`. Está activa con `FALLBACK_ENABLED=true` y `SPANISH_BIBLE_ENABLED=true`. |
| `SPANISH_BIBLE_BASE_URL` | `https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev` | URL base de API Biblia en español, **con su ruta** (`/dev`): el cliente añade `/api/books/…`. Misma validación que `BIBLE_API_BASE_URL`. Sólo puede apuntar a esa API o al proveedor falso. |
| `SPANISH_BIBLE_TIMEOUT` | `10s` | Plazo total (formato `time.ParseDuration`, > 0) del intento con API Biblia en español: todas las referencias del tema, también la espera de turno. Alcanza para los cinco temas a la vez sin nada guardado: 20 peticiones, de 4 en 4. Peor caso de `nvi`: `BIBLE_API_TIMEOUT + SPANISH_BIBLE_TIMEOUT` (15 s por defecto). |
| `FAVORITES_FILE` | `data/favorites.json`; en Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin. |

Una variable vacía equivale a no definida. Los valores inválidos hacen que el proceso termine al arrancar con un mensaje claro y código de salida ≠ 0:

- `PORT` no numérico.
- Un plazo no parseable o ≤ 0.
- `FALLBACK_CACHE_TTL` no parseable o < 0, como `-1s` o `1` sin unidad.
- `BIBLE_API_BASE_URL`, `FALLBACK_BASE_URL` o `SPANISH_BIBLE_BASE_URL` sin esquema `http`/`https` o sin host.
- `FALLBACK_ENABLED` o `SPANISH_BIBLE_ENABLED` fuera de los valores de `strconv.ParseBool`.

`FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT`, `FALLBACK_CACHE_TTL` y las `SPANISH_BIBLE_*` se validan aunque su respaldo esté desactivado. El log de arranque indica si API Biblia en español está activa. El servicio sólo lee las variables de esta tabla: cualquier otra se ignora, sin error ni aviso.

**Archivo `.env`.** El servicio no necesita ningún `.env`: ninguna variable es secreta, y todas tienen un defecto. Como protección, Git (`.gitignore`) y Docker (`.dockerignore`) siguen ignorando `.env` y `.env.*` en cualquier carpeta del proyecto, no sólo en la raíz, sin excepciones: `.env.example` se retiró. Así, nada de un `.env` entra en el repositorio ni en el contexto de construcción de la imagen, ni siquiera en la etapa de compilación. Si existe un `.env`, Docker Compose lo sigue leyendo para rellenar las variables de `docker-compose.yml`; las demos sin red usan `fake.env` en su lugar. El servicio sólo lee el entorno, nunca el archivo.

**Archivo `fake.env`.** Reúne las tres URLs base, todas hacia el proveedor falso de Compose. Es para las demos sin red: `docker compose --env-file fake.env --profile fake up --build`. Con `--env-file`, Compose no lee el `.env`. Las variables de la sesión o de la línea de comandos tienen prioridad sobre el archivo. Git lo versiona; la imagen no lo incluye (`.dockerignore`).

Proveedor falso (`cmd/fakeprovider`), que emula a los tres proveedores en el mismo puerto:

| Variable | Defecto | Efecto |
|---|---|---|
| `FAKE_PROVIDER_ADDR` | `:8081` | Dirección de escucha. |
| `FAKE_PROVIDER_DELAY` | `0s` | Retardo de cada lectura de Bible API (`/api/read/…`), para demostrar `504`. |
| `FAKE_PROVIDER_FAIL_STATUS` | vacío | Estado con el que responde cada lectura de Bible API (p. ej. `500`). |
| `FAKE_PROVIDER_EMPTY` | `false` | Con `true`, cada lectura de Bible API responde `200 []`, como el host real hoy (demo de los respaldos sin red). |
| `FAKE_BOLLS_DELAY` | `0s` | Retardo de cada `POST /get-verses/` (bolls.life). |
| `FAKE_BOLLS_FAIL_STATUS` | vacío | Estado con el que responde cada `POST /get-verses/` (p. ej. `429`, como cuando bolls.life limita la tasa, o `503`). |
| `FAKE_SB_DELAY` | `0s` | Retardo de cada petición a la ruta de API Biblia en español (`/api/books/…`). Respeta la cancelación de la petición. |
| `FAKE_SB_FAIL_STATUS` | vacío | Estado con el que responde cada petición a `/api/books/…` (p. ej. `503`), con un cuerpo `application/problem+json`, como la API real. |
| `FAKE_SB_CACHE_CONTROL` | vacío | Valor de `Cache-Control` en cada respuesta `200` de `/api/books/…`, p. ej. `public, max-age=60` para demostrar la caché. Vacío → sin cabecera, y por tanto sin caché. |
| `FAKE_SB_OTHER_TRANSLATION` | `false` | Con `true`, las peticiones de la NVI reciben los `id` y los textos de marcador de RVR1960, para demostrar que el servicio responde `502` y nunca otra traducción. |

El proveedor falso registra cada petición en su log (`fake request method=GET path=/api/books/spa-NVI:John/verses/15:15-16 status=200`), sin la consulta, los cuerpos ni las cabeceras, así que `docker compose logs fakeprovider` permite contarlas.

## Endpoints

Resumen; el detalle (cuerpos, esquemas JSON, tabla de errores y precedencias) está en [`docs/contract.md`](docs/contract.md).

| Método | Ruta | Éxito | Errores principales |
|---|---|---|---|
| `GET` | `/health` | `200 {"status":"ok"}` | — |
| `GET` | `/api/v1/topics` | `200` catálogo de 5 temas | — |
| `GET` | `/api/v1/topics/{topicId}/verses?version=rv1960\|nvi` | `200` versículos del tema, `provider` y, en `nvi`, `attribution` | `404 TOPIC_NOT_FOUND`, `400 INVALID_VERSION`, `502 PROVIDER_ERROR`, `504 PROVIDER_TIMEOUT` (con `details.fallback` cuando corresponde) |
| `GET` | `/api/v1/favorites` | `200 {"favorites":[…]}` | — |
| `POST` | `/api/v1/favorites` | `201` nuevo / `200` duplicado (devuelve el existente) | `400 INVALID_JSON`, `400 UNKNOWN_FAVORITE_TYPE`, `400 VALIDATION_ERROR`, `404 TOPIC_NOT_FOUND`, `413 PAYLOAD_TOO_LARGE`, `500 STORAGE_WRITE_FAILED` |
| `DELETE` | `/api/v1/favorites/{id}` | `204` | `404 FAVORITE_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |

Temas: `soul` (Alma), `election` (Elección), `baptism` (Bautismo), `holy-supper` (Santa Cena), `clothing` (Vestimenta). Sin `version` se usa `rv1960`; `nvi` devuelve exactamente las mismas referencias. Si cualquier referencia falla, la petición completa falla (todo o nada). Para cada referencia `desde-hasta` del catálogo, el proveedor debe devolver exactamente esos versículos, sin huecos, extras ni repetidos; si no, la respuesta es `502 PROVIDER_ERROR` con `reason: "invalid_payload"`, nunca una lista incompleta. Así `rv1960` y `nvi` no pueden devolver referencias distintas.

Respuesta (texto de marcador del proveedor falso en su papel de bolls.life, ya limpio):

```json
{"topic":{"id":"soul","name":"Alma"},"version":"rv1960","provider":"bolls.life","verses":[{"book":"Génesis","chapter":2,"verse":7,"text":"[RV1960] Génesis 2:7 — texto de prueba, respaldo bolls","version":"rv1960"}, …]}
```

En `nvi`, la respuesta lleva además `attribution`, el crédito de la traducción, justo después de `provider`. El cliente debe mostrarlo junto al texto. Es siempre la línea de este ejemplo, sirva quien sirva el texto. Texto de marcador del proveedor falso, ya limpio:

```json
{"topic":{"id":"election","name":"Elección"},"version":"nvi","provider":"spanish-bible-api","attribution":"Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc.","verses":[{"book":"Efesios","chapter":1,"verse":4,"text":"[NVI] Efesios 1:4 — texto de prueba, API Biblia en español","version":"nvi"}, …]}
```

Las respuestas `rv1960` no tienen la clave `attribution`.

Proveedores de respaldo (contrato §2.3):

- **Cuándo.** Cualquier fallo del intento con Bible API (red, estado no 2xx, payload inválido o vacío, rango inexacto, plazo vencido) activa el respaldo de la versión si `FALLBACK_ENABLED=true` y el cliente sigue conectado. Para `rv1960`, bolls.life; para `nvi`, API Biblia en español. Cada versión tiene un solo respaldo, y ninguno necesita clave.
- **Qué.** Se piden al respaldo **todas** las referencias del tema y se descarta lo que hubiera devuelto el intento anterior: una respuesta nunca mezcla proveedores. El todo o nada y el rango exacto se aplican igual a los respaldos. Ninguno se reintenta, tampoco ante un `429`, ni sigue redirecciones. A bolls.life se le pide el tema en **una sola petición** (`POST /get-verses/`).
- **API Biblia en español.** **Una petición por referencia** (`GET /api/books/spa-NVI:{libro}/verses/{capítulo}:{desde}-{hasta}?version=NVI`), como mucho 4 a la vez en todo el servicio. Un solo versículo se pide junto con el anterior, o con el siguiente si es el 1 (para Juan 15:16, `15:15-16`), y sólo se devuelve el pedido: así, toda respuesta trae al menos dos versículos. Cada versículo, también el que no se devuelve, debe traer el `id` de la NVI y del versículo pedido, y dos versículos de una misma respuesta no pueden tener el mismo texto. Si la API sirviera otra traducción, otro versículo o el mismo aviso en todos los versículos en lugar del texto, la respuesta sería `502` con `invalid_payload`, nunca un `200`. Un aviso distinto en cada versículo no se puede detectar, porque nada lo distingue de un texto real. Un `429` con `Retry-After` abre una pausa de esos segundos sin peticiones a la API: mientras dura, lo que no esté en su caché falla al momento, con los segundos que quedan en `retryAfter`.
- **Caché.** Los éxitos de bolls.life se guardan en memoria, por tema y versión, durante `FALLBACK_CACHE_TTL` (`24h`; `0` la desactiva). Sólo se consultan cuando el intento con Bible API ya falló y el respaldo aplica, y un acierto responde lo mismo que un intento nuevo (`200`, `"provider":"bolls.life"`). Los errores no se guardan. La línea `provider fallback used` del log lleva `cache=hit`, `cache=miss` o `cache=off`. Esta caché por tema no se aplica a API Biblia en español (su línea lleva siempre `cache=off`): cada respuesta suya se reutiliza, sólo en memoria, mientras su `Cache-Control` lo permita, hoy 4 horas.
- **Texto.** De API Biblia en español se usa `cleanText`, que trae el número del versículo pegado al principio (`16Texto`). El servicio quita ese número; si no lo hay, el texto se usa tal cual. Si después queda cualquier otra cifra antes de la primera letra (en el versículo 16, `17Texto` o `16 17Texto`), el versículo no es válido, porque el texto puede ser de otro versículo. De bolls.life se usa sólo `text`: los saltos `<br>` pasan a ser espacios, la cursiva `<i>` se quita conservando su contenido, se decodifican las entidades HTML y se colapsan los espacios. Cualquier otra etiqueta invalida el versículo (`invalid_payload`), y también lo invalida cualquier `<`, `>` o referencia de carácter HTML (un `&` seguido de una letra o de `#`, con o sin `;`) que quede tras la limpieza (una etiqueta sin cerrar, un `&lt;…&gt;` decodificado, una doble codificación como `&amp;lt`). Esta última regla vale para todos los respaldos, así que el texto servido nunca lleva marcado. Un `&` seguido de un espacio o de un signo se conserva (`A & B`).
- **Plazos.** `BIBLE_API_TIMEOUT` y el del respaldo (`FALLBACK_TIMEOUT` para bolls.life y `SPANISH_BIBLE_TIMEOUT` para API Biblia en español) son separados, y el del respaldo empieza cuando termina el intento con Bible API.
- **Si falla también el respaldo.** Estado, `code` y `details` son los del intento con Bible API (como sin respaldos), y `details.fallback` describe el resultado del respaldo. Su fallo deja una línea `provider fallback failed` en el log:

```json
{"error":{"code":"PROVIDER_ERROR","message":"Bible API no respondió correctamente; inténtelo más tarde.","details":{"fallback":{"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":503},"reason":"invalid_payload"}}}
```

`details.fallback.provider` es `bolls.life` o `spanish-bible-api`, y `details.fallback.reason` vale:

- `upstream_status`, con `upstreamStatus` (`429` cuando el respaldo limita la tasa; en API Biblia en español, también `retryAfter` en segundos, si envió `Retry-After`);
- `invalid_payload`, `network`, o `timeout` (con `timeout`);
- `unsupported_version`: `nvi` sin su respaldo (`SPANISH_BIBLE_ENABLED=false`), así que no se llama a ninguno. `provider` es entonces `bolls.life`.

Con `FALLBACK_ENABLED=false` no hay `details.fallback`.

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
- Favoritos **nunca** llama a un proveedor (ni a Bible API, ni a bolls.life, ni a API Biblia en español): el texto enviado por el cliente se guarda tal cual (validado y recortado).
- `provider` y `attribution` no se guardan en el favorito. Quien muestre un favorito de la NVI debe mostrar también su crédito.
- Un favorito de versículo sólo se acepta si (libro, capítulo, versículo) está dentro de una referencia de algún tema del catálogo, en cualquiera de las dos versiones. Si no, la respuesta es `400 VALIDATION_ERROR` con la entrada `{"field":"verse","issue":"no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, que se acumula con las demás incidencias (sólo aparece si `book`, `chapter` y `verse` son válidos por sí mismos). La comprobación usa el catálogo embebido, sin red. Los favoritos guardados antes de esta regla se siguen cargando, listando y borrando; volver a enviarlos da `400`.
- El cuerpo de `POST` debe ser JSON en UTF-8. Se ignora **un** BOM UTF-8 inicial (el que escribe, p. ej., `Set-Content -Encoding utf8`); dos BOM, un BOM tras espacios o un cuerpo en UTF-16 → `400 INVALID_JSON`. El BOM cuenta para el límite de 64 KiB.

Reiniciar sólo la API (los favoritos se conservan): `docker compose restart api`. Borrar los datos: `docker compose down -v`.

## Pruebas automáticas

Los tests no usan la red: los tres proveedores se simulan con `httptest`, y los archivos con `t.TempDir()`. Las pruebas en vivo, que sí usan la red, sólo se compilan con una etiqueta (ver más abajo).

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

- Unitarios por paquete: `internal/config` (incluidas las `SPANISH_BIBLE_*` y que sólo lee las variables de su tabla), `internal/apierr`, `internal/bible` (incluidos los números de libro, los códigos OSIS y el crédito de la NVI), `internal/provider` (incluidas las reglas de texto limpio L5–L7), `internal/bibleapi` (formas objeto/array, cuerpo vacío, espacios, 502/504), `internal/bolls` (petición por lotes, limpieza del HTML, forma y rango exacto, estados sin reintento, redirecciones no seguidas, red y plazo), `internal/upstream` (caché según `Cache-Control` y pausa según `Retry-After`, para API Biblia en español), `internal/spanishbible` (petición exacta, `id` de la traducción y del versículo, número pegado al texto, avisos repetidos, estados sin reintento ni redirección, 4 peticiones a la vez como mucho, pausa, caché, red y plazo, errores sin el texto), `internal/fakeprovider` (las rutas de los tres proveedores, sus opciones y su log), `internal/topics` (catálogo, servicio concurrente todo-o-nada, lotes, respaldos: disparador, el de cada versión, sin mezcla, plazos separados, crédito de la NVI, `details.fallback` con `retryAfter`; caché con reloj falso; handler), `internal/favorites` (validación, almacén atómico con fallos inyectados, repositorio con rollback, handler).
- Integración: `internal/app/*_test.go` (router completo + proveedor falso + archivo real: reinicio, duplicados, fallo de escritura que conserva favoritos, listado con el proveedor caído). `topics_fallback_test.go` cubre bolls.life y `topics_spanish_test.go`, API Biblia en español, de extremo a extremo, con el proveedor falso emulando a los tres. Los IDs de prueba del plan (`U-*`, `I-*`) aparecen como comentarios sobre cada test.

### Pruebas en vivo (opcionales)

LT-1…LT-4 y LT-6 ([`docs/topics/plan.md`](docs/topics/plan.md) §10.7.3, §11.5.3, §14.6.3 y §16.3) comprueban los proveedores reales, sin clave:

- **LT-1.** bolls.life sirve las 20 referencias del catálogo en `rv1960`, en una sola petición, con texto limpio.
- **LT-2.** bolls.life sigue con la NVI retirada (una petición).
- **LT-3.** Bible API, en `rv1960` y `nvi`. Se salta mientras no tenga datos.
- **LT-4.** El servicio completo, de extremo a extremo, con `config.Load()`: los 5 temas en `rv1960` y en `nvi`. En `nvi` exige `200`, la `attribution` fija de la NVI, los versículos del catálogo y texto limpio que no empiece por una cifra, y anota qué proveedor respondió: API Biblia en español o, si recupera sus datos, Bible API.
- **LT-6.** API Biblia en español: Juan 15:16 y Salmos 42:1-2 en la NVI, y Juan 15:16 en RVR1960, que debe ser distinto (3 peticiones, separadas por 1 s). Anota el estado, la latencia, las cabeceras de caché y si el número sigue pegado al texto.

**Usan la red**, así que llevan la etiqueta de compilación `live`: no forman parte de `go test ./...` ni de los comandos anteriores. Respetan `BIBLE_API_BASE_URL`, `FALLBACK_BASE_URL` y las `SPANISH_BIBLE_*`; sin ellas, usan los valores por defecto. Van de una en una, sin paralelismo, y `-p 1` hace que los paquetes también:

- **bolls.life:** como mucho **7 peticiones**, cada una tras una pausa de 5 s (≈ 1 min en total). Si responde `429`, la prueba se salta («bolls.life limita la tasa (429): espere unos 5 minutos y repita») y las siguientes del paquete también, sin hacer peticiones.
- **Bible API:** entre 50 y 80 peticiones; no tiene límite observado.
- **API Biblia en español:** como mucho **23 peticiones** (3 de LT-6 y 20 de LT-4), con 1 s entre temas. Es el proyecto de una persona: no las repita sin necesidad. Un `429`, un `5xx`, un fallo de red o un plazo vencido saltan la prueba, porque no son regresiones. Un `404`, un `422`, un `3xx` o una respuesta inválida son un fallo: la API cambió o retiró la NVI.

No imprimen texto bíblico ni la atribución: sólo referencias, estados, cantidades y longitudes.

Para ejecutar sólo las de la NVI (LT-6 y la parte `nvi` de LT-4: las 23 peticiones a API Biblia en español y ninguna a bolls.life):

```bash
go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd/nvi' -count=1 -p 1 -v ./internal/spanishbible ./internal/app
```

Para ejecutarlas todas (no hace falta ningún `.env`):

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

Resultados:

- **2026-12-22, sin `.env`, LT-6 y LT-4 en una sola ejecución** (`go test -tags live -run 'TestLiveSpanishBible|TestLiveTopicsEndToEnd' -count=1 -p 1 -v ./internal/spanishbible ./internal/app`). LT-6 pasa: 3 respuestas `200`, con `Cache-Control: public, max-age=14400` y el número pegado al texto. La parte `nvi` de LT-4 pasa: los 5 temas llegan de API Biblia en español con la línea fija en `attribution` y 5, 6, 5, 11 y 6 versículos, el primero en 0,8 s y los demás en ≈ 0,6 s. En total, 23 peticiones a esa API. En `rv1960`, los 4 primeros temas llegan de bolls.life y el quinto, `clothing`, recibe un `429`, así que esa subprueba se salta (no se repitió). Fueron 5 peticiones a bolls.life.
- **2026-12-21, sin clave, sólo las de la NVI** (el comando de arriba): LT-6 y la parte `nvi` de LT-4 pasan. Juan 15:16 se pide como `15:15-16` y sólo vuelve el 16. Los 5 temas llegan de API Biblia en español, el primero en 1,9 s y los demás en ≈ 0,6 s, con 23 peticiones a esa API y ninguna a bolls.life.
- **2026-12-20, sin clave:** LT-6 y LT-4 pasan. Los 5 temas en `nvi` llegan de API Biblia en español, cada uno en menos de 1 s, con 23 peticiones a esa API, 5 a bolls.life y ningún `429`.
- **2026-12-13:** LT-1 y LT-2 pasan y LT-3 se salta («Bible API sin datos»).

El detalle está en [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md).

## Guía de pruebas manuales (curl)

Arranque la demo sin red: `docker compose --env-file fake.env --profile fake up --build`, igual en bash y en PowerShell. Ningún proveedor usa la red, y un `.env`, si lo hay, no entra en la demo (ver [«Demos sin red»](#demos-sin-red)). En las tablas, «la demo con `VAR=valor`» es ese comando con las variables delante; en PowerShell, defínalas antes con `$env:VAR = "valor"` y quítelas al terminar.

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
| M-T-7 | Proveedores reales, en un clon limpio, sin `.env` ni variables (si viene de una demo, deténgala y, en PowerShell, quite las variables; ver «Detener y volver a los valores por defecto»): `docker compose up --build` y `for t in soul election baptism holy-supper clothing; do curl -s localhost:8080/api/v1/topics/$t/verses; echo; curl -s "localhost:8080/api/v1/topics/$t/verses?version=nvi"; echo; done`. Después, repetir `curl -s localhost:8080/api/v1/topics/soul/verses` y mirar `docker compose logs api` | Cada tema, `200` en las dos versiones, con 5, 6, 5, 11 y 6 versículos de texto real (no lo copie a ningún sitio) y limpio: sin `<`, `>`, entidades, dobles espacios ni un número al principio. Sin `version`: `"version":"rv1960"` y `"provider":"bolls.life"`. Con `nvi`: `"provider":"spanish-bible-api"` y `"attribution":"Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc."`. La línea de arranque (`api listening`) lleva, tras `level` y `msg`, exactamente estas claves, en este orden: `addr`, `bibleApiBaseUrl`, `bibleApiTimeout`, `fallbackEnabled`, `fallbackBaseUrl`, `fallbackTimeout`, `fallbackCacheTtl`, `spanishBible`, `spanishBibleBaseUrl`, `spanishBibleTimeout` y `favoritesFile`, con `spanishBible=on`. En la repetición, la misma respuesta, y la línea `provider fallback used` lleva `cache=hit` (bolls.life no recibe otra petición). Si `rv1960` responde `502` con `details.fallback.upstreamStatus: 429`, bolls.life está limitando la tasa: espere unos 5 minutos y repita (no lance M-T-7 justo después de las pruebas en vivo). Si Bible API recupera sus datos: `"provider":"bible-api"` en las dos versiones |
| M-T-8 | la demo con `FALLBACK_ENABLED=false FAKE_PROVIDER_FAIL_STATUS=500` y `curl -i localhost:8080/api/v1/topics/soul/verses` | `502`, `reason: "upstream_status"`, `upstreamStatus: 500`, sin `details.fallback` (con respaldo, ver M-T-15) |
| M-T-9 | la demo con `FALLBACK_ENABLED=false FAKE_PROVIDER_DELAY=10s` y `curl -i localhost:8080/api/v1/topics/soul/verses` | `504 PROVIDER_TIMEOUT` tras ~5 s, sin `details.fallback` (con respaldo, ver M-T-16) |
| M-T-11 | `curl -si localhost:8080/api/v1/topics/` y `curl -si localhost:8080/api/v1/topics/soul/verses/` | `404 ROUTE_NOT_FOUND` en JSON, sin `Location` ni cuerpo HTML |
| M-T-12 | `docker build --target api -t rv-api .`, `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api`, esperar ~30 s, `docker inspect --format '{{.State.Health.Status}}' rv-port` y `curl -s localhost:9090/health`; limpiar con `docker rm -fv rv-port` y `docker rmi rv-api` (`-v` borra también el volumen anónimo que el `VOLUME /data` de la imagen crea para el contenedor) | `healthy` y `{"status":"ok"}`; tras la limpieza no queda ningún volumen nuevo |
| M-T-13 | Sin respaldo: `FALLBACK_ENABLED=false docker compose up --build` (sin perfil fake) y `curl -i localhost:8080/api/v1/topics/soul/verses` | `502 PROVIDER_ERROR`, `reason: "invalid_payload"`, sin `details.fallback` (comportamiento estricto del enunciado) |
| M-T-14 | Respaldo de `rv1960` sin red: la demo con `FAKE_PROVIDER_EMPTY=true` y `curl -s localhost:8080/api/v1/topics/holy-supper/verses` | `200`, `"provider":"bolls.life"`, 11 versículos `[RV1960] … — texto de prueba, respaldo bolls` (sin `<br>` ni dobles espacios) |
| M-T-15 | la demo con `FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503` y el `curl` de M-T-14 | `502`, `reason: "upstream_status"`, `upstreamStatus: 500` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":503}` |
| M-T-16 | la demo con `FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s` y el `curl` de M-T-14 | `504 PROVIDER_TIMEOUT` tras ≈ 10 s (5 s + 5 s), `details.timeout: "5s"` y `details.fallback.reason: "timeout"` |
| M-T-17 | Caché sin red: como M-T-14, `curl -s localhost:8080/api/v1/topics/soul/verses` dos veces y `docker compose logs api`. Después, lo mismo arrancando además con `FALLBACK_CACHE_TTL=0` | dos `200` iguales con `"provider":"bolls.life"`; la primera línea `provider fallback used` lleva `cache=miss` y la segunda, `cache=hit`. Con `FALLBACK_CACHE_TTL=0`, las dos llevan `cache=off` |
| M-T-18 | `429` de bolls.life sin red: la demo con `FAKE_PROVIDER_EMPTY=true FAKE_BOLLS_FAIL_STATUS=429` y el `curl` de M-T-14 | `502`, `reason: "invalid_payload"` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}`; repetir la petición da lo mismo (el error no se guarda en la caché) |
| M-T-24 | **En una copia limpia, nunca en la copia de trabajo:** esta prueba sobrescribiría un `.env` que hubiera allí. Esta línea hace la copia de `HEAD` y crea en ella cinco archivos con un valor inventado: `d=$(mktemp -d) && git archive HEAD \| tar -x -C "$d" && cd "$d" && for f in .env .env.example .env.local cmd/api/.env internal/config/.env.local; do echo VALOR=inventado > "$f"; done`. No la parta: gracias a los `&&`, si falla la copia no se escribe nada en la copia de trabajo. Después, `docker build --target build -t rv-build .`, `docker run --rm --entrypoint find rv-build /src -name ".env*" -o -name main.go` (en Git Bash, con `MSYS_NO_PATHCONV=1` delante) y `docker rmi rv-build`. Además, en la copia de trabajo y sin crear nada: `git check-ignore .env .env.example cmd/api/.env.local` | Sólo `/src/cmd/api/main.go` y `/src/cmd/fakeprovider/main.go`, que prueban que `find` miró donde debía. Ningún `.env*`, tampoco `.env.example`. `git check-ignore` lista las tres rutas: `.env.example` ya no es una excepción |
| M-T-25 | La NVI sin clave y sin red: la demo con `FAKE_PROVIDER_EMPTY=true` y `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | `200`, `"provider":"spanish-bible-api"`, la `attribution` de M-T-7 y 11 versículos `[NVI] … — texto de prueba, API Biblia en español` |
| M-T-27 | La demo con `FAKE_PROVIDER_EMPTY=true FAKE_SB_OTHER_TRANSLATION=true` y el `curl` de M-T-25; después, con `FAKE_SB_FAIL_STATUS=503` en lugar de `FAKE_SB_OTHER_TRANSLATION` | `502` con `details.fallback` = `{"provider":"spanish-bible-api","reason":"invalid_payload"}`; después, `{"provider":"spanish-bible-api","reason":"upstream_status","upstreamStatus":503}` |
| M-T-28 | La demo con `FAKE_PROVIDER_EMPTY=true FAKE_SB_CACHE_CONTROL="public, max-age=60"`, `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` dos veces y `docker compose logs fakeprovider \| grep -c /api/books/` | dos `200` iguales y `4`, no `8`: la segunda vez todo sale de la caché |
| M-T-29 | Los interruptores, con los proveedores reales y `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` en cada caso: `FALLBACK_ENABLED=false docker compose up --build`; después, `SPANISH_BIBLE_ENABLED=false docker compose up --build` | Primero, `502` sin `details.fallback`. Después, `502` con `details.fallback` = `{"provider":"bolls.life","reason":"unsupported_version"}`. En los dos, `spanishBible=off` en la línea de arranque |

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
cmd/fakeprovider    proveedor falso de Bible API, bolls.life y API Biblia en español (texto de marcador)
internal/app        router Gin, middlewares, cableado de proveedores y tests de integración
internal/apierr     sobre común de errores y códigos
internal/bible      versiones, crédito de la NVI y registro de los 66 libros (número canónico y código OSIS)
internal/bibleapi   cliente HTTP de Bible API (proveedor principal)
internal/bolls      cliente HTTP de bolls.life (respaldo de rv1960) y limpieza de su HTML
internal/spanishbible cliente HTTP de API Biblia en español (respaldo de nvi)
internal/upstream   caché por Cache-Control y pausa por Retry-After, para API Biblia en español
internal/config     configuración por variables de entorno
internal/fakeprovider handler del proveedor falso
internal/provider   tipos comunes de los proveedores (referencia, versículo, clases de error, texto limpio)
internal/topics     slice 1: catálogo embebido, servicio con respaldos por versión, caché de bolls.life y handler
internal/favorites  slice 2: validación, archivo JSON atómico, repositorio y handler
docs/               especificación, contrato, planes y revisiones
fake.env            URLs del proveedor falso, para las demos con docker compose --env-file
```
