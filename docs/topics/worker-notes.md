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
