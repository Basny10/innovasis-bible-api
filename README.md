# Innovasis Bible API

API REST en Go (Gin) que devuelve versículos en español por tema (Reina Valera 1960 o Nueva Versión Internacional) obtenidos de [Bible API](https://docs-bible-api.netlify.app/api/verses), con [bolls.life](https://bolls.life) como respaldo automático para `rv1960` y, con la clave del operador, [YouVersion Platform](https://platform.youversion.com) para `nvi`, y permite guardar temas y versículos favoritos en un archivo JSON local.

- Especificación: [`docs/challenge.md`](docs/challenge.md)
- **Contrato HTTP (fuente de verdad)**: [`docs/contract.md`](docs/contract.md)
- Planes por slice: [`docs/topics/plan.md`](docs/topics/plan.md), [`docs/favorites/plan.md`](docs/favorites/plan.md)
- Notas del Worker (desviaciones del plan): [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md), [`docs/favorites/worker-notes.md`](docs/favorites/worker-notes.md)
- Flujo de agentes: [`AGENTS.md`](AGENTS.md)

> **Aviso sobre el proveedor (2026-12-09; ampliado el 2026-12-15).** Bible API se mudó a `https://bibleapi.atticus64.deno.net`, el nuevo valor por defecto de `BIBLE_API_BASE_URL` (el host anterior, `bible-api.deno.dev`, ya no resuelve en DNS). Pero el host nuevo **no tiene datos de versículos**: toda lectura responde `200 []`. Por eso el servicio usa **respaldos automáticos**: **bolls.life** para `rv1960` y, con la clave del operador, **YouVersion Platform** para `nvi`:
>
> - Bible API se consulta siempre primero. Si falla por cualquier motivo, falta de datos incluida, se pide el **tema completo** al respaldo de la versión. Una respuesta nunca mezcla proveedores, y el campo `provider` (`"bible-api"`, `"bolls.life"` o `"youversion"`) dice cuál sirvió el texto.
> - **bolls.life sólo cubre `rv1960`**, porque tiene retirada la NVI. El respaldo de `nvi` es YouVersion (viñeta siguiente). Sin él, mientras Bible API no recargue sus datos, `?version=nvi` responde `502 PROVIDER_ERROR` con `details.fallback.reason: "unsupported_version"`. Nunca se sirve otra traducción con la etiqueta `nvi`.
> - **NVI con YouVersion (2026-12-15).** `nvi` se sirve desde [YouVersion Platform](https://platform.youversion.com) cuando Bible API falla, **sólo con una App Key propia** (`YOUVERSION_APP_KEY`) **y la licencia de Biblica aceptada** en el Platform Portal. La respuesta lleva `"provider":"youversion"` y `attribution`, la nota de copyright de la edición, que el cliente debe mostrar junto al texto. Sin clave, `nvi` responde el `502` de siempre. Ver [«NVI con YouVersion (opcional)»](#nvi-con-youversion-opcional).
> - **Límite de tasa de bolls.life (2026-12-10).** bolls.life limita la tasa: responde `429`, sin `Retry-After`, y el bloqueo dura minutos. El síntoma es un `502 PROVIDER_ERROR` con `details.fallback.upstreamStatus: 429`. Espere unos 5 minutos y repita; no lance M-T-7 justo después de las pruebas en vivo. Para no provocarlo, el respaldo pide cada tema en **una sola petición** (`POST /get-verses/`), sin reintentos, y guarda sus éxitos en una **caché en memoria**: un tema ya servido no vuelve a llamar a bolls.life durante `FALLBACK_CACHE_TTL` (por defecto `24h`) mientras el proceso siga vivo. Bible API se sigue consultando primero en cada petición.
> - Es una desviación consciente del enunciado («el texto se recupera de Bible API»), documentada en el contrato (§2.3). `FALLBACK_ENABLED=false` restaura el comportamiento estricto: sin respaldo (ni bolls.life ni YouVersion), los versículos responden `502 PROVIDER_ERROR` con `reason: "invalid_payload"`.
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

# Proveedores reales (valores por defecto): Bible API y, como respaldos, bolls.life
# y, si el .env trae la clave, YouVersion
docker compose up --build
```

Hoy (Bible API sin datos), `rv1960` responde `200` con `"provider":"bolls.life"`, salvo cuando bolls.life limita la tasa, y `nvi` responde `502` (ver el aviso), salvo con YouVersion configurado (ver [«NVI con YouVersion (opcional)»](#nvi-con-youversion-opcional)).

Demo sin red: la API y el proveedor falso (perfil `fake`), con las tres URLs apuntando al falso y una clave de marcador:

```bash
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba docker compose --profile fake up --build
```

PowerShell:

```powershell
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_BASE_URL = "http://fakeprovider:8081"
$env:YOUVERSION_BASE_URL = "http://fakeprovider:8081"; $env:YOUVERSION_APP_KEY = "clave-de-prueba"
docker compose --profile fake up --build
# Al terminar (Ctrl+C): en PowerShell las variables siguen definidas en toda la sesión
# y las heredarían los siguientes "docker compose". Quítelas:
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:YOUVERSION_BASE_URL, Env:YOUVERSION_APP_KEY
```

La API queda en `http://localhost:8080` y el proveedor falso en `http://localhost:8081`.

En las demos, la clave de marcador (`clave-de-prueba`) va en la línea de comandos. Tiene prioridad sobre el `.env`, así que una clave real guardada allí no viaja al falso. No omita `YOUVERSION_BASE_URL`: sin ella, en una demo con Bible API fallando, una petición `nvi` saldría a la red, hacia YouVersion, con la clave del `.env`.

Otras variantes:

```bash
# Demo de los respaldos sin red: el Bible API falso responde sin datos, como el real hoy,
# y responden el bolls.life falso (rv1960, M-T-14) y el YouVersion falso (nvi, M-T-19)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build

# Comportamiento estricto del enunciado, sin respaldos (hoy: 502 "invalid_payload"; M-T-13)
FALLBACK_ENABLED=false docker compose up --build

# Proveedores reales sin YouVersion, aunque el .env tenga la clave (M-T-23)
YOUVERSION_ENABLED=false docker compose up --build

# Otro proveedor compatible con Bible API
BIBLE_API_BASE_URL=https://mi-espejo-de-bible-api.example docker compose up --build

# 502 upstream_status y 504 timeout de Bible API, sin respaldos para aislarlos (M-T-8 y M-T-9)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_ENABLED=false FAKE_PROVIDER_FAIL_STATUS=500 docker compose --profile fake up --build
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_ENABLED=false FAKE_PROVIDER_DELAY=10s docker compose --profile fake up --build

# Fallan Bible API y bolls.life: error de Bible API con details.fallback (M-T-15 y M-T-16)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503 docker compose --profile fake up --build
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s docker compose --profile fake up --build

# Caché de bolls.life: como M-T-14, pero sin caché (M-T-17)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true FALLBACK_CACHE_TTL=0 docker compose --profile fake up --build

# bolls.life limita la tasa (429), sin red (M-T-18)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true FAKE_BOLLS_FAIL_STATUS=429 docker compose --profile fake up --build

# YouVersion: licencia no aceptada (403), sin red (M-T-20; también con 401 y con 429)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true FAKE_YV_FAIL_STATUS=403 docker compose --profile fake up --build

# Caché de YouVersion según su Cache-Control, sin red (M-T-21)
BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true FAKE_YV_CACHE_CONTROL="public, max-age=60" docker compose --profile fake up --build

# Detener (conserva los favoritos) / detener y borrar los favoritos
docker compose --profile fake down
docker compose --profile fake down -v
```

En bash, `VAR=valor docker compose …` sólo afecta a ese comando. En PowerShell, `$env:VAR` dura toda la sesión. Antes de cambiar de variante (en especial antes de probar los proveedores reales, M-T-7), detenga la demo y quite las variables:

```powershell
docker compose --profile fake down
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_ENABLED, Env:FALLBACK_BASE_URL, Env:FALLBACK_TIMEOUT, Env:FALLBACK_CACHE_TTL, Env:YOUVERSION_APP_KEY, Env:YOUVERSION_ENABLED, Env:YOUVERSION_BASE_URL, Env:YOUVERSION_BIBLE_ID, Env:YOUVERSION_TIMEOUT, Env:FAKE_PROVIDER_DELAY, Env:FAKE_PROVIDER_FAIL_STATUS, Env:FAKE_PROVIDER_EMPTY, Env:FAKE_BOLLS_DELAY, Env:FAKE_BOLLS_FAIL_STATUS, Env:FAKE_YV_DELAY, Env:FAKE_YV_FAIL_STATUS, Env:FAKE_YV_CACHE_CONTROL -ErrorAction SilentlyContinue

# Proveedores reales: sin variables (con la clave del .env, si la hay)
docker compose up --build

# Demo de los respaldos sin red (M-T-14 y M-T-19)
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_BASE_URL = "http://fakeprovider:8081"; $env:FAKE_PROVIDER_EMPTY = "true"
$env:YOUVERSION_BASE_URL = "http://fakeprovider:8081"; $env:YOUVERSION_APP_KEY = "clave-de-prueba"
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:FAKE_PROVIDER_EMPTY, Env:YOUVERSION_BASE_URL, Env:YOUVERSION_APP_KEY

# YouVersion sin red: las variables de la demo anterior y, además, UNA de estas dos
$env:FAKE_YV_FAIL_STATUS = "403"                    # M-T-20; también "401" y "429"
$env:FAKE_YV_CACHE_CONTROL = "public, max-age=60"   # M-T-21
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:FAKE_PROVIDER_EMPTY, Env:YOUVERSION_BASE_URL, Env:YOUVERSION_APP_KEY, Env:FAKE_YV_FAIL_STATUS, Env:FAKE_YV_CACHE_CONTROL -ErrorAction SilentlyContinue

# 502 upstream_status de Bible API sin respaldos (M-T-8; para el 504 de M-T-9, use $env:FAKE_PROVIDER_DELAY = "10s")
$env:BIBLE_API_BASE_URL = "http://fakeprovider:8081"; $env:FALLBACK_ENABLED = "false"; $env:FAKE_PROVIDER_FAIL_STATUS = "500"
docker compose --profile fake up --build
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_ENABLED, Env:FAKE_PROVIDER_FAIL_STATUS
```

Quitar una variable de la sesión no toca el `.env`, que Compose sigue leyendo: tras `Remove-Item Env:YOUVERSION_APP_KEY`, Compose vuelve a usar la clave guardada allí. Para arrancar sin YouVersion con la clave en el `.env`, use `$env:YOUVERSION_ENABLED = "false"` (o, en bash, `YOUVERSION_ENABLED=false docker compose …`).

Para comprobar qué URLs usará la API: `docker compose config | Select-String "BIBLE_API_BASE_URL|FALLBACK_|YOUVERSION_BASE_URL"` (PowerShell) o `docker compose config | grep -E "BIBLE_API_BASE_URL|FALLBACK_|YOUVERSION_BASE_URL"` (bash). Filtre siempre la salida: completa, `docker compose config` muestra la clave del `.env`.

La imagen se construye en varias etapas, corre como usuario no root (`uid 10001`) y guarda los favoritos en el volumen con nombre `favorites-data` montado en `/data` (`FAVORITES_FILE=/data/favorites.json`). Su `HEALTHCHECK` consulta `/health` en el `PORT` configurado (por defecto `8080`), así que con `docker run -e PORT=9090 -p 9090:9090 …` el contenedor también queda `healthy` (M-T-12).

## Ejecutar con Go

Dos terminales desde la raíz del repo:

```bash
# Terminal 1: proveedor falso en :8081 (emula a Bible API, bolls.life y YouVersion)
go run ./cmd/fakeprovider

# Terminal 2: API en :8080 apuntando al proveedor falso, con una clave de marcador
BIBLE_API_BASE_URL=http://localhost:8081 FALLBACK_BASE_URL=http://localhost:8081 YOUVERSION_BASE_URL=http://localhost:8081 YOUVERSION_APP_KEY=clave-de-prueba go run ./cmd/api
```

PowerShell (terminal 2):

```powershell
$env:BIBLE_API_BASE_URL = "http://localhost:8081"; $env:FALLBACK_BASE_URL = "http://localhost:8081"
$env:YOUVERSION_BASE_URL = "http://localhost:8081"; $env:YOUVERSION_APP_KEY = "clave-de-prueba"
go run ./cmd/api
# Al terminar (Ctrl+C), quite las variables de la sesión:
Remove-Item Env:BIBLE_API_BASE_URL, Env:FALLBACK_BASE_URL, Env:YOUVERSION_BASE_URL, Env:YOUVERSION_APP_KEY
```

Sin variables, `go run ./cmd/api` usa los proveedores reales. `go run` no lee el `.env`: sin cargarlo antes en la sesión (paso 4 de la sección siguiente), YouVersion queda inactivo.

Los favoritos se guardan por defecto en `data/favorites.json` (relativo al directorio de trabajo; ignorado por Git).

## NVI con YouVersion (opcional)

Bible API no tiene datos y bolls.life retiró la NVI, así que sin más configuración `?version=nvi` responde `502`. Con una App Key de [YouVersion Platform](https://platform.youversion.com), el servicio sirve la NVI desde YouVersion cuando Bible API falla (contrato §2.3):

1. Cree una cuenta en el Platform Portal (`https://platform.youversion.com`) y registre una app: eso le da la **App Key**, que es gratuita.
2. Acepte en el Portal la **licencia de Biblica** de la edición (`128`, «Nueva Versión Internacional 2025», por defecto; ver `YOUVERSION_BIBLE_ID`). Hasta entonces, `nvi` responde `502` con `details.fallback.upstreamStatus: 403`.
3. Copie la plantilla, `cp .env.example .env` (en PowerShell, `Copy-Item .env.example .env`), y escriba la clave tras `YOUVERSION_APP_KEY=`, sin comillas ni espacios.
4. Arranque con `docker compose up --build`: Compose lee el `.env`. Con `go run`, cárguelo antes en la sesión:

   ```bash
   set -a; . ./.env; set +a
   go run ./cmd/api
   ```

   ```powershell
   Get-Content .env | Where-Object { $_ -match '^[A-Z_][A-Z0-9_]*=' } | ForEach-Object { $name, $value = $_ -split '=', 2; Set-Item "Env:$name" $value }
   go run ./cmd/api
   # Al terminar: Remove-Item Env:YOUVERSION_APP_KEY
   ```

5. Compruébelo con `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"`: deben aparecer `"provider":"youversion"` y `attribution`. La línea de arranque del log dice `youversion=on`.
6. Sin clave, o con `YOUVERSION_ENABLED=false`, la respuesta es el `502` documentado (`details.fallback.reason: "unsupported_version"`), y la línea de arranque dice `youversion=off` con el motivo en `youversionOff` (`"no key"`, `disabled` o `"fallback disabled"`).
7. Si `nvi` responde `502` con `details.fallback.provider: "youversion"`, mire `details.fallback`:

   | `details.fallback` | Qué significa | Qué hacer |
   |---|---|---|
   | `upstreamStatus: 401` | La clave no es válida. | Revísela en el `.env`, o genere otra en el Portal. |
   | `upstreamStatus: 403` | La licencia de la edición no está aceptada. | Acéptela en el Portal para la edición de `YOUVERSION_BIBLE_ID`. |
   | `upstreamStatus: 429` | YouVersion limita la tasa. | Espere `retryAfter` segundos. Mientras tanto, el servicio no llama a YouVersion. |
   | `upstreamStatus: 404` o `422` | Fallo de integración. | Avise: un versículo del catálogo no existe por separado en la edición, o YouVersion cambió su API. |
   | `upstreamStatus` `5xx`, `reason: "timeout"` o `reason: "network"` | YouVersion no responde bien. | Repita más tarde. |

8. Cuidados con la clave:
   - No se sube a Git (`.gitignore`) ni entra en la imagen (`.dockerignore`).
   - `docker compose config` y `docker inspect` la muestran: no pegue su salida en ningún sitio.
   - Si construyó imágenes antes de este cambio, `docker builder prune` borra la caché de construcción, que pudo copiar el `.env`.
   - Si se filtra, regenérela en el Portal.
   - El servicio sólo la envía en la cabecera `X-YVP-App-Key`, sólo a `YOUVERSION_BASE_URL` y nunca siguiendo una redirección. Esa URL es HTTPS, salvo con los pocos hosts que admite su fila en «Variables de entorno», pensados para la propia máquina y los servicios de Compose. Nunca aparece en los logs, los errores ni las respuestas.
9. Caché: cada respuesta de YouVersion se reutiliza mientras su `Cache-Control` lo permita, sólo en memoria; nunca se guarda texto en disco. Sin caché, un tema cuesta una petición de metadatos más una por versículo (`soul` 6, `election` 7, `baptism` 6, `holy-supper` 12, `clothing` 7).

## Variables de entorno

| Variable | Defecto | Descripción |
|---|---|---|
| `PORT` | `8080` | Puerto HTTP de la API. El `HEALTHCHECK` de la imagen consulta `/health` en este puerto. |
| `BIBLE_API_BASE_URL` | `https://bibleapi.atticus64.deno.net` | URL base del proveedor principal (la `/` final se recorta). Hoy responde `200` sin datos a toda lectura de versículos, así que el texto lo sirve el respaldo. Se mantiene por defecto para volver a Bible API sin cambios el día que recargue sus datos. Proveedor falso: `http://localhost:8081` (Go) o `http://fakeprovider:8081` (compose). |
| `BIBLE_API_TIMEOUT` | `5s` | Plazo **total** (formato `time.ParseDuration`, > 0) del intento con Bible API: todas las referencias de un tema. |
| `FALLBACK_ENABLED` | `true` | Activa los respaldos: bolls.life y, si tiene clave, YouVersion. Valores de `strconv.ParseBool` (`true`/`false`, `1`/`0`, `t`/`f`, `TRUE`/`FALSE`, `True`/`False`). Con `false` sólo se usa Bible API y los errores no llevan `details.fallback`. |
| `FALLBACK_BASE_URL` | `https://bolls.life` | URL base del respaldo (misma validación que `BIBLE_API_BASE_URL`). Habla la API de bolls.life (`POST {base}/get-verses/`, una petición por tema), así que sólo puede apuntar a bolls.life o al proveedor falso. |
| `FALLBACK_TIMEOUT` | `5s` | Plazo total (> 0) del intento con bolls.life. Los dos plazos son separados y uno sigue al otro: el peor caso de una petición es `BIBLE_API_TIMEOUT + FALLBACK_TIMEOUT` (10 s por defecto). |
| `FALLBACK_CACHE_TTL` | `24h` | Vida (formato `time.ParseDuration`, ≥ 0) de cada éxito del respaldo en la caché en memoria, por tema y versión. `0` desactiva la caché. Sólo se consulta cuando Bible API ya falló, así que Bible API sigue respondiendo primero en cada petición. Es de cada proceso, se pierde al reiniciar y nunca se escribe en disco ni en los logs. No afecta a YouVersion, cuya caché sigue el `Cache-Control` de cada respuesta. |
| `YOUVERSION_APP_KEY` | vacío | App Key de YouVersion Platform del operador, **secreta**. Sólo se lee del entorno, p. ej. desde un `.env` que Git y Docker ignoran (plantilla: `.env.example`). Se recortan los espacios de los extremos; el resto deben ser caracteres ASCII visibles, sin comillas. Vacía → YouVersion inactivo y `nvi` mantiene el error documentado. Nunca se registra, ni siquiera en parte, ni aparece en errores o respuestas. |
| `YOUVERSION_ENABLED` | `true` | Interruptor de YouVersion, con los valores de `strconv.ParseBool`. YouVersion sólo está activo con `FALLBACK_ENABLED=true`, `YOUVERSION_ENABLED=true` y clave. Con `false` se desactiva sin quitar la clave del `.env`. |
| `YOUVERSION_BASE_URL` | `https://api.youversion.com` | Origen de la API de YouVersion, **sin ruta**: el cliente añade `/v1/…`. Una ruta (p. ej. `/v1`), una consulta, un fragmento o credenciales en la URL son un error; la `/` final se recorta. Debe usar `https`, para que la clave no viaje sin cifrar. Se admite `http` sólo hacia una IP de loopback (`127.0.0.0/8` o `::1`, sin zona) o hacia un nombre sin puntos que empiece por una letra y sólo tenga letras ASCII, cifras, `-` o `_`: `localhost` o un servicio de Compose, como `http://fakeprovider:8081`. La API no distingue un servicio de Compose de otro equipo de la red con un nombre así (`http://nas:8081`); hacia ese equipo, la clave viajaría sin cifrar. |
| `YOUVERSION_BIBLE_ID` | `128` | Edición de la NVI en YouVersion: `128` («Nueva Versión Internacional 2025»), `2664` (NVI 2015) o `1637` (NVI en castellano peninsular). Cualquier otro valor es un error, porque serviría otra traducción como `nvi`. La licencia de Biblica de esa edición debe estar aceptada en el Platform Portal. |
| `YOUVERSION_TIMEOUT` | `5s` | Plazo total (formato `time.ParseDuration`, > 0) del intento con YouVersion: metadatos y todos los versículos del tema. Peor caso de `nvi`: `BIBLE_API_TIMEOUT + YOUVERSION_TIMEOUT`. |
| `FAVORITES_FILE` | `data/favorites.json`; en Docker `/data/favorites.json` | Ruta del archivo JSON de favoritos. |
| `GIN_MODE` | `release` en Docker | Modo de Gin. |

Una variable vacía equivale a no definida. Los valores inválidos hacen que el proceso termine al arrancar con un mensaje claro y código de salida ≠ 0:

- `PORT` no numérico.
- Un plazo no parseable o ≤ 0.
- `FALLBACK_CACHE_TTL` no parseable o < 0, como `-1s` o `1` sin unidad.
- `BIBLE_API_BASE_URL` o `FALLBACK_BASE_URL` sin esquema `http`/`https` o sin host, y `YOUVERSION_BASE_URL` fuera de la regla de la tabla.
- `FALLBACK_ENABLED` o `YOUVERSION_ENABLED` fuera de los valores de `strconv.ParseBool`.
- `YOUVERSION_BIBLE_ID` distinto de `128`, `2664` y `1637`.
- `YOUVERSION_APP_KEY` con espacios interiores, comillas o caracteres que no sean ASCII visible. El mensaje nombra la variable, pero **nunca muestra su valor**.

`FALLBACK_BASE_URL`, `FALLBACK_TIMEOUT`, `FALLBACK_CACHE_TTL` y todas las `YOUVERSION_*` se validan aunque el respaldo esté desactivado o falte la clave. El log de arranque indica si YouVersion está activo y, si no, por qué; nunca incluye la clave.

**Archivo `.env`.** Docker Compose lee el `.env` del directorio del proyecto para rellenar las variables de `docker-compose.yml`, y así la clave llega al contenedor `api`. Con `go run` o en las pruebas en vivo hay que cargarlo a mano en la sesión: el servicio sólo lee el entorno, nunca el archivo. `.env` y `.env.*` están en `.gitignore` y en `.dockerignore`. Los dos los ignoran en cualquier carpeta del proyecto, no sólo en la raíz. `.env.example` es una excepción sólo para Git, que lo versiona como plantilla; Docker también lo ignora. Así, la clave no entra en el contexto de construcción de la imagen, ni siquiera en la etapa de compilación.

Proveedor falso (`cmd/fakeprovider`), que emula a los tres proveedores en el mismo puerto:

| Variable | Defecto | Efecto |
|---|---|---|
| `FAKE_PROVIDER_ADDR` | `:8081` | Dirección de escucha. |
| `FAKE_PROVIDER_DELAY` | `0s` | Retardo de cada lectura de Bible API (`/api/read/…`), para demostrar `504`. |
| `FAKE_PROVIDER_FAIL_STATUS` | vacío | Estado con el que responde cada lectura de Bible API (p. ej. `500`). |
| `FAKE_PROVIDER_EMPTY` | `false` | Con `true`, cada lectura de Bible API responde `200 []`, como el host real hoy (demo del respaldo sin red). |
| `FAKE_BOLLS_DELAY` | `0s` | Retardo de cada `POST /get-verses/` (bolls.life). |
| `FAKE_BOLLS_FAIL_STATUS` | vacío | Estado con el que responde cada `POST /get-verses/` (p. ej. `429`, como cuando bolls.life limita la tasa, o `503`). |
| `FAKE_YV_DELAY` | `0s` | Retardo de cada petición a las rutas de YouVersion (`/v1/…`). Respeta la cancelación de la petición. |
| `FAKE_YV_FAIL_STATUS` | vacío | Estado con el que responde cada petición a `/v1/…`, con el cuerpo de YouVersion para ese estado. `401` y `403` sirven para demostrar una clave no válida y una licencia no aceptada. `429` responde `text/plain` con `Retry-After: 30`. |
| `FAKE_YV_CACHE_CONTROL` | vacío | Valor de `Cache-Control` en cada respuesta `200` de `/v1/…`, p. ej. `public, max-age=60` para demostrar la caché. Vacío → sin cabecera, y por tanto sin caché. |

El proveedor falso exige la cabecera `X-YVP-App-Key` no vacía en `/v1/…` (si falta, `401`), pero acepta cualquier valor: en las demos se usa una clave de marcador, nunca la real. Registra cada petición en su log (`fake request method=GET path=/v1/bibles/128 status=200`), sin cuerpos ni cabeceras, así que `docker compose logs fakeprovider` permite contarlas.

## Endpoints

Resumen; el detalle (cuerpos, esquemas JSON, tabla de errores y precedencias) está en [`docs/contract.md`](docs/contract.md).

| Método | Ruta | Éxito | Errores principales |
|---|---|---|---|
| `GET` | `/health` | `200 {"status":"ok"}` | — |
| `GET` | `/api/v1/topics` | `200` catálogo de 5 temas | — |
| `GET` | `/api/v1/topics/{topicId}/verses?version=rv1960\|nvi` | `200` versículos del tema, `provider` y, si sirvió YouVersion, `attribution` | `404 TOPIC_NOT_FOUND`, `400 INVALID_VERSION`, `502 PROVIDER_ERROR`, `504 PROVIDER_TIMEOUT` (con `details.fallback` cuando corresponde) |
| `GET` | `/api/v1/favorites` | `200 {"favorites":[…]}` | — |
| `POST` | `/api/v1/favorites` | `201` nuevo / `200` duplicado (devuelve el existente) | `400 INVALID_JSON`, `400 UNKNOWN_FAVORITE_TYPE`, `400 VALIDATION_ERROR`, `404 TOPIC_NOT_FOUND`, `413 PAYLOAD_TOO_LARGE`, `500 STORAGE_WRITE_FAILED` |
| `DELETE` | `/api/v1/favorites/{id}` | `204` | `404 FAVORITE_NOT_FOUND`, `500 STORAGE_WRITE_FAILED` |

Temas: `soul` (Alma), `election` (Elección), `baptism` (Bautismo), `holy-supper` (Santa Cena), `clothing` (Vestimenta). Sin `version` se usa `rv1960`; `nvi` devuelve exactamente las mismas referencias. Si cualquier referencia falla, la petición completa falla (todo o nada). Para cada referencia `desde-hasta` del catálogo, el proveedor debe devolver exactamente esos versículos, sin huecos, extras ni repetidos; si no, la respuesta es `502 PROVIDER_ERROR` con `reason: "invalid_payload"`, nunca una lista incompleta. Así `rv1960` y `nvi` no pueden devolver referencias distintas.

Respuesta (texto de marcador del proveedor falso en su papel de bolls.life, ya limpio):

```json
{"topic":{"id":"soul","name":"Alma"},"version":"rv1960","provider":"bolls.life","verses":[{"book":"Génesis","chapter":2,"verse":7,"text":"[RV1960] Génesis 2:7 — texto de prueba, respaldo bolls","version":"rv1960"}, …]}
```

Con `nvi` servido por YouVersion, la respuesta lleva además `attribution`, justo después de `provider`. El cliente debe mostrarla junto al texto. Texto y atribución de marcador del proveedor falso, ya limpios:

```json
{"topic":{"id":"election","name":"Elección"},"version":"nvi","provider":"youversion","attribution":"[NVI] Atribución de marcador del proveedor falso","verses":[{"book":"Efesios","chapter":1,"verse":4,"text":"[NVI] Efesios 1:4 — texto de prueba, YouVersion","version":"nvi"}, …]}
```

Con cualquier otro proveedor, la respuesta no tiene la clave `attribution`.

Proveedores de respaldo (contrato §2.3):

- **Cuándo.** Cualquier fallo del intento con Bible API (red, estado no 2xx, payload inválido o vacío, rango inexacto, plazo vencido) activa el respaldo de la versión si `FALLBACK_ENABLED=true` y el cliente sigue conectado: bolls.life para `rv1960` y, si está activo (con clave), YouVersion para `nvi`.
- **Qué.** Se piden al respaldo **todas** las referencias del tema y se descarta lo que hubiera devuelto Bible API: una respuesta nunca mezcla proveedores. El todo o nada y el rango exacto se aplican igual al respaldo. A bolls.life, en **una sola petición** (`POST /get-verses/`) y sin reintentos (tampoco ante un `429`).
- **YouVersion.** Primero los metadatos de la edición (`GET /v1/bibles/{id}`), que dan la atribución; si fallan, no se pide ningún versículo. Después, **una petición por versículo** en formato texto, sin reintentos ni redirecciones. No se acepta ningún marcado en el texto ni en la atribución. Un `429` abre una pausa de `Retry-After` segundos sin peticiones, y `details.fallback.retryAfter` dice cuántos quedan. Detalles en [«NVI con YouVersion (opcional)»](#nvi-con-youversion-opcional).
- **Caché.** Los éxitos de bolls.life se guardan en memoria, por tema y versión, durante `FALLBACK_CACHE_TTL` (`24h`; `0` la desactiva). Sólo se consultan cuando el intento con Bible API ya falló y el respaldo aplica, y un acierto responde lo mismo que un intento nuevo (`200`, `"provider":"bolls.life"`). Los errores no se guardan. La línea `provider fallback used` del log lleva `cache=hit`, `cache=miss` o `cache=off`. Esta caché por tema no se aplica a YouVersion (su línea lleva siempre `cache=off`): cada respuesta de YouVersion se reutiliza mientras su `Cache-Control` lo permita.
- **Texto.** De bolls.life se usa sólo `text`: los saltos `<br>` pasan a ser espacios, la cursiva `<i>` se quita conservando su contenido, se decodifican las entidades HTML y se colapsan los espacios. Cualquier otra etiqueta invalida el versículo (`invalid_payload`), y también lo invalida cualquier `<`, `>` o referencia de carácter HTML (un `&` seguido de una letra o de `#`, con o sin `;`) que quede tras la limpieza (una etiqueta sin cerrar, un `&lt;…&gt;` decodificado, una doble codificación como `&amp;lt`): el texto servido nunca lleva marcado. Un `&` seguido de un espacio o de un signo se conserva (`A & B`).
- **Plazos.** `BIBLE_API_TIMEOUT` y el del respaldo (`FALLBACK_TIMEOUT` para bolls.life, `YOUVERSION_TIMEOUT` para YouVersion) son separados, y el segundo empieza cuando termina el primer intento.
- **Si fallan los dos.** Estado, `code` y `details` son los del intento con Bible API (como sin respaldo), y `details.fallback` dice qué pasó con el respaldo:

```json
{"error":{"code":"PROVIDER_ERROR","message":"Bible API no respondió correctamente; inténtelo más tarde.","details":{"fallback":{"provider":"bolls.life","reason":"unsupported_version"},"reason":"invalid_payload"}}}
```

`details.fallback.provider` es `bolls.life` o `youversion`, y `details.fallback.reason` vale:

- `upstream_status`, con `upstreamStatus` (`429` cuando el respaldo limita la tasa; con YouVersion, además, `retryAfter` en segundos);
- `invalid_payload`, `network`, o `timeout` (con `timeout`);
- `unsupported_version`: `nvi` sin YouVersion activo, así que no se llama a ningún respaldo.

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
- Favoritos **nunca** llama a un proveedor (ni a Bible API, ni a bolls.life, ni a YouVersion): el texto enviado por el cliente se guarda tal cual (validado y recortado).
- Un favorito de versículo sólo se acepta si (libro, capítulo, versículo) está dentro de una referencia de algún tema del catálogo, en cualquiera de las dos versiones. Si no, la respuesta es `400 VALIDATION_ERROR` con la entrada `{"field":"verse","issue":"no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"}`, que se acumula con las demás incidencias (sólo aparece si `book`, `chapter` y `verse` son válidos por sí mismos). La comprobación usa el catálogo embebido, sin red. Los favoritos guardados antes de esta regla se siguen cargando, listando y borrando; volver a enviarlos da `400`.
- El cuerpo de `POST` debe ser JSON en UTF-8. Se ignora **un** BOM UTF-8 inicial (el que escribe, p. ej., `Set-Content -Encoding utf8`); dos BOM, un BOM tras espacios o un cuerpo en UTF-16 → `400 INVALID_JSON`. El BOM cuenta para el límite de 64 KiB.

Reiniciar sólo la API (los favoritos se conservan): `docker compose restart api`. Borrar los datos: `docker compose down -v`.

## Pruebas automáticas

Los tests no usan la red ni una clave real: los tres proveedores se simulan con `httptest`, YouVersion con una clave canario, y los archivos con `t.TempDir()`. Las pruebas en vivo, que sí usan la red (y, si la hay, la clave), sólo se compilan con una etiqueta (ver más abajo).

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

- Unitarios por paquete: `internal/config` (incluidas las `YOUVERSION_*` y que la clave nunca se muestra), `internal/secret` (la clave sale como `[REDACTED]` en cualquier formato), `internal/apierr`, `internal/bible` (incluidos los números de libro y los códigos USFM), `internal/provider` (incluidas las reglas de texto limpio L5–L7), `internal/bibleapi` (formas objeto/array, cuerpo vacío, espacios, 502/504), `internal/bolls` (petición por lotes, limpieza del HTML, forma y rango exacto, estados sin reintento, redirecciones no seguidas, red y plazo), `internal/youversion` (una petición por versículo y en serie, cabeceras exactas, atribución, estados sin reintento ni redirección, `429` con `Retry-After` y pausa, caché según `Cache-Control`, red y plazo, errores sin la clave ni el texto), `internal/fakeprovider` (las rutas de los tres proveedores y sus opciones), `internal/topics` (catálogo, servicio concurrente todo-o-nada, lotes, respaldos: disparador, uno por versión, sin mezcla, plazos separados, atribución, `details.fallback` con `retryAfter`; caché con reloj falso; handler), `internal/favorites` (validación, almacén atómico con fallos inyectados, repositorio con rollback, handler).
- Integración: `internal/app/*_test.go` (router completo + proveedor falso + archivo real: reinicio, duplicados, fallo de escritura que conserva favoritos, listado con el proveedor caído). `topics_fallback_test.go` cubre bolls.life y `topics_youversion_test.go` cubre YouVersion de extremo a extremo, con el proveedor falso emulando a los tres proveedores; este último comprueba también que la clave canario sólo viaja en `X-YVP-App-Key` y nunca aparece en respuestas ni logs. Los IDs de prueba del plan (`U-*`, `I-*`) aparecen como comentarios sobre cada test.

### Pruebas en vivo (opcionales)

LT-1…LT-5 ([`docs/topics/plan.md`](docs/topics/plan.md) §10.7.3, §11.5.3 y §12.6.3) comprueban los proveedores reales:

- **LT-1.** bolls.life sirve las 20 referencias del catálogo en `rv1960`, en una sola petición, con texto limpio.
- **LT-2.** bolls.life sigue con la NVI retirada (una petición).
- **LT-3.** Bible API, en `rv1960` y `nvi`. Se salta mientras no tenga datos.
- **LT-4.** El servicio completo, de extremo a extremo, con `config.Load()`: como mucho 5 peticiones a bolls.life. Sin clave de YouVersion, `nvi` da el `502` documentado. Con clave, los 5 temas en `nvi` desde YouVersion, con 1 s entre temas: `attribution` no vacía, los versículos del catálogo y texto limpio.
- **LT-5.** YouVersion: los metadatos de la edición y Juan 15:16 (2 peticiones, separadas por 1 s). Anota el estado, la latencia y las cabeceras de caché de cada respuesta, el campo del que sale la atribución y su longitud. Comprueba que el texto está limpio y no empieza por el número del versículo.

**Usan la red**, así que llevan la etiqueta de compilación `live`: no forman parte de `go test ./...` ni de los comandos anteriores. Respetan `BIBLE_API_BASE_URL`, `FALLBACK_BASE_URL` y las `YOUVERSION_*`; sin ellas, usan los valores por defecto. Van de una en una, sin paralelismo, y `-p 1` hace que los paquetes también:

- **bolls.life:** como mucho **7 peticiones**, cada una tras una pausa de 5 s (≈ 1 min en total). Si responde `429`, la prueba se salta («bolls.life limita la tasa (429): espere unos 5 minutos y repita») y las siguientes del paquete también, sin hacer peticiones.
- **Bible API:** entre 50 y 80 peticiones; no tiene límite observado.
- **YouVersion:** como mucho **40 peticiones** (2 de LT-5 y 38 de LT-4). Sin clave, LT-5 se salta («YouVersion inactivo: no key») y LT-4 no la llama. Con clave, un `403` salta las pruebas («licencia de la edición 128 no aceptada en el Platform Portal (403)») y un `429` también, con su `retryAfter`; los temas que faltan no hacen peticiones. Un `401` es un fallo («YouVersion rechaza la clave (401)»).

No imprimen texto bíblico, la atribución ni la clave: sólo referencias, estados, cantidades y longitudes.

Para pasar la clave sin escribirla, cargue el `.env` en la sesión antes de `go test`, o pase `--env-file .env` a `docker run` (sin `.env`, quite esa opción):

```bash
set -a; . ./.env; set +a
go test -tags live -run Live -count=1 -p 1 -v ./...
unset YOUVERSION_APP_KEY

# Con Docker, Linux / macOS
docker run --rm --env-file .env -v "$PWD":/src -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

```bash
# Git Bash (Windows)
MSYS_NO_PATHCONV=1 docker run --rm --env-file .env -v "$(pwd -W)":/src -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

```powershell
# PowerShell (Windows)
docker run --rm --env-file .env -v "${PWD}:/src" -w /src golang:1.27 go test -tags live -run Live -count=1 -p 1 -v ./...
```

Resultado del 2026-12-13: LT-1, LT-2 y LT-4 pasan y LT-3 se salta («Bible API sin datos»), con 7 peticiones a bolls.life y ningún `429`. LT-5 y la parte de YouVersion de LT-4 aún no se han ejecutado con clave: falta la licencia de Biblica. El detalle está en [`docs/topics/worker-notes.md`](docs/topics/worker-notes.md).

## Guía de pruebas manuales (curl)

Arranque la demo sin red: `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba docker compose --profile fake up --build` (en PowerShell, las variables como en «Ejecutar con Docker»). Las tres URLs apuntan al proveedor falso, para que ni los respaldos usen la red, y la clave de marcador tiene prioridad sobre la del `.env`, si lo hay.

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
| M-T-7 | Proveedores reales. `docker compose --profile fake down`; en PowerShell, además, la línea `Remove-Item Env:…` de «Ejecutar con Docker» (si no, la API seguiría apuntando al proveedor falso). Luego `docker compose up --build` (sin perfil fake ni variables), `curl -s localhost:8080/api/v1/topics/soul/verses` y `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"`. Después, repetir `curl -s localhost:8080/api/v1/topics/soul/verses` y mirar `docker compose logs api` | Sin `version`: `200`, `"version":"rv1960"`, `"provider":"bolls.life"`, 5 versículos (Génesis 2:7 … Eclesiastés 12:7) con texto real limpio: sin `<`, `>`, entidades ni dobles espacios. Con `nvi`, según la clave de YouVersion: sin clave (o con `YOUVERSION_ENABLED=false`), `502 PROVIDER_ERROR`, `reason: "invalid_payload"` y `details.fallback.reason: "unsupported_version"`; con la clave y la licencia aceptada, `200` con `"provider":"youversion"` y `attribution` (texto real: no lo copie a ningún sitio); con la clave y la licencia pendiente, `502` con `details.fallback.upstreamStatus: 403`. En la repetición, la misma respuesta, y la línea `provider fallback used` lleva `cache=hit` (bolls.life no recibe otra petición). Si la respuesta es `502` con `details.fallback.upstreamStatus: 429`, bolls.life está limitando la tasa: espere unos 5 minutos y repita (no lance M-T-7 justo después de las pruebas en vivo). Si Bible API recupera sus datos: `"provider":"bible-api"` y `nvi` → `200` |
| M-T-8 | arrancar con `FAKE_PROVIDER_FAIL_STATUS=500 FALLBACK_ENABLED=false` + perfil fake (en PowerShell, quite después las variables) | `502`, `reason: "upstream_status"`, `upstreamStatus: 500`, sin `details.fallback` (con respaldo, ver M-T-15) |
| M-T-9 | arrancar con `FAKE_PROVIDER_DELAY=10s FALLBACK_ENABLED=false` + perfil fake (en PowerShell, quite después las variables) | `504 PROVIDER_TIMEOUT` tras ~5 s, sin `details.fallback` (con respaldo, ver M-T-16) |
| M-T-11 | `curl -si localhost:8080/api/v1/topics/` y `curl -si localhost:8080/api/v1/topics/soul/verses/` | `404 ROUTE_NOT_FOUND` en JSON, sin `Location` ni cuerpo HTML |
| M-T-12 | `docker build --target api -t rv-api .`, `docker run -d --name rv-port -e PORT=9090 -p 9090:9090 rv-api`, esperar ~30 s, `docker inspect --format '{{.State.Health.Status}}' rv-port` y `curl -s localhost:9090/health`; limpiar con `docker rm -fv rv-port` y `docker rmi rv-api` (`-v` borra también el volumen anónimo que el `VOLUME /data` de la imagen crea para el contenedor) | `healthy` y `{"status":"ok"}`; tras la limpieza no queda ningún volumen nuevo |
| M-T-13 | Sin respaldo: `FALLBACK_ENABLED=false docker compose up --build` (sin perfil fake) y `curl -i localhost:8080/api/v1/topics/soul/verses` | `502 PROVIDER_ERROR`, `reason: "invalid_payload"`, sin `details.fallback` (comportamiento estricto del enunciado) |
| M-T-14 | Respaldo sin red: `BIBLE_API_BASE_URL=http://fakeprovider:8081 FALLBACK_BASE_URL=http://fakeprovider:8081 YOUVERSION_BASE_URL=http://fakeprovider:8081 YOUVERSION_APP_KEY=clave-de-prueba FAKE_PROVIDER_EMPTY=true docker compose --profile fake up --build` y `curl -s localhost:8080/api/v1/topics/holy-supper/verses` | `200`, `"provider":"bolls.life"`, 11 versículos `[RV1960] … — texto de prueba, respaldo bolls` (sin `<br>` ni dobles espacios) |
| M-T-15 | Como M-T-14, pero con `FAKE_PROVIDER_FAIL_STATUS=500 FAKE_BOLLS_FAIL_STATUS=503` en lugar de `FAKE_PROVIDER_EMPTY` | `502`, `reason: "upstream_status"`, `upstreamStatus: 500` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":503}` |
| M-T-16 | Como M-T-14, pero con `FAKE_PROVIDER_DELAY=10s FAKE_BOLLS_DELAY=10s` en lugar de `FAKE_PROVIDER_EMPTY` | `504 PROVIDER_TIMEOUT` tras ≈ 10 s (5 s + 5 s), `details.timeout: "5s"` y `details.fallback.reason: "timeout"` |
| M-T-17 | Caché sin red: como M-T-14, `curl -s localhost:8080/api/v1/topics/soul/verses` dos veces y `docker compose logs api`. Después, lo mismo arrancando además con `FALLBACK_CACHE_TTL=0` | dos `200` iguales con `"provider":"bolls.life"`; la primera línea `provider fallback used` lleva `cache=miss` y la segunda, `cache=hit`. Con `FALLBACK_CACHE_TTL=0`, las dos llevan `cache=off` |
| M-T-18 | `429` sin red: como M-T-14, pero con `FAKE_BOLLS_FAIL_STATUS=429` además de `FAKE_PROVIDER_EMPTY=true` | `502`, `reason: "invalid_payload"` y `details.fallback` = `{"provider":"bolls.life","reason":"upstream_status","upstreamStatus":429}`; repetir la petición da lo mismo (el error no se guarda en la caché) |
| M-T-19 | YouVersion sin red: como M-T-14 (las tres URLs al falso, la clave de marcador y `FAKE_PROVIDER_EMPTY=true`) y `curl -s "localhost:8080/api/v1/topics/holy-supper/verses?version=nvi"` | `200`, `"provider":"youversion"`, `"attribution":"[NVI] Atribución de marcador del proveedor falso"` y 11 versículos `[NVI] … — texto de prueba, YouVersion` |
| M-T-20 | Como M-T-19, con `FAKE_YV_FAIL_STATUS=403`; después, con `401` y con `429`. Con `429`, repetir la petición antes de 30 s y contar las peticiones a YouVersion con `docker compose logs fakeprovider \| grep -c /v1/` | `502`, `reason: "invalid_payload"` y `details.fallback` = `{"provider":"youversion","reason":"upstream_status","upstreamStatus":403}` (y `401`). Con `429`, además, `"retryAfter":30`; la repetición da el mismo error con los segundos que quedan (p. ej. `28`), y el recuento sigue en `1` |
| M-T-21 | Como M-T-19, con `FAKE_YV_CACHE_CONTROL="public, max-age=60"`: `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` dos veces y `docker compose logs fakeprovider \| grep -c /v1/`. Después, lo mismo sin la variable | dos `200` iguales y `6` (la segunda vez todo sale de la caché); sin la variable, `12` |
| M-T-22 | Con la clave en `.env`: `docker compose up --build` (sin perfil fake ni variables) y los 5 temas con `?version=nvi` | Con la licencia aceptada, `200` con `"provider":"youversion"` y `attribution` (texto real: no lo copie). Sin ella, `502` con `details.fallback.upstreamStatus: 403` |
| M-T-23 | Primero, `YOUVERSION_ENABLED=false docker compose up --build`, `curl -s "localhost:8080/api/v1/topics/soul/verses?version=nvi"` y `docker compose logs api \| grep "api listening"`. Después de M-T-22, con la clave real ya en uso, cuente las líneas del log que la contienen, sin imprimirlas: `set -a; . ./.env; set +a` y `test -n "$YOUVERSION_APP_KEY" && docker compose logs api \| grep -cF -e "$YOUVERSION_APP_KEY"` | Primero, el `502` con `"unsupported_version"` de siempre y, en la línea de arranque, `youversion=off youversionOff=disabled`. Después, `0` |
| M-T-24 | **En una copia limpia, nunca en la copia de trabajo:** allí el `.env` puede tener la clave real, y esta prueba lo sobrescribiría. Esta línea hace la copia de `HEAD` y crea en ella cuatro archivos con una clave inventada: `d=$(mktemp -d) && git archive HEAD \| tar -x -C "$d" && cd "$d" && for f in .env .env.local cmd/api/.env internal/config/.env.local; do echo YOUVERSION_APP_KEY=clave-inventada > "$f"; done`. No la parta: gracias a los `&&`, si falla la copia no se escribe nada en la copia de trabajo. Después, `docker build --target build -t rv-build .`, `docker run --rm --entrypoint find rv-build /src -name ".env*" -o -name main.go` (en Git Bash, con `MSYS_NO_PATHCONV=1` delante) y `docker rmi rv-build` | Sólo `/src/cmd/api/main.go` y `/src/cmd/fakeprovider/main.go`, que prueban que `find` miró donde debía. Ningún `.env*`, tampoco `.env.example` |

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
cmd/fakeprovider    proveedor falso de Bible API, bolls.life y YouVersion (texto de marcador)
internal/app        router Gin, middlewares, cableado de proveedores y tests de integración
internal/apierr     sobre común de errores y códigos
internal/bible      versiones y registro de los 66 libros (con su número canónico y su código USFM)
internal/bibleapi   cliente HTTP de Bible API (proveedor principal)
internal/bolls      cliente HTTP de bolls.life (respaldo de rv1960) y limpieza de su HTML
internal/youversion cliente HTTP de YouVersion Platform (respaldo de nvi) y su caché por Cache-Control
internal/config     configuración por variables de entorno
internal/secret     tipo para la clave, que nunca se imprime
internal/fakeprovider handler del proveedor falso
internal/provider   tipos comunes de los proveedores (referencia, versículo, clases de error, texto limpio)
internal/topics     slice 1: catálogo embebido, servicio con respaldos por versión, caché de bolls.life y handler
internal/favorites  slice 2: validación, archivo JSON atómico, repositorio y handler
docs/               especificación, contrato, planes y revisiones
```
