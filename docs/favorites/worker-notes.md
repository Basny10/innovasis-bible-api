# Worker notes · Slice 2 (favorites)

Autor: Worker Agent. Desviaciones, interpretaciones y observaciones respecto de [`plan.md`](plan.md) y [`../contract.md`](../contract.md). Ninguna cambia el contrato HTTP. Las notas comunes del entorno (Smart App Control en Windows, tests ejecutados en Docker) están en [`../topics/worker-notes.md`](../topics/worker-notes.md).

## Desviaciones / interpretaciones

| # | Plan / contrato | Implementación | Motivo |
|---|---|---|---|
| F-D1 | §4.5: `text` ≤ 2000 runas; no dice si antes o después de recortar. | El máximo se mide sobre el valor **recibido** (como `maxLength` del esquema JSON); se guarda recortado. | El esquema del contrato valida la cadena tal cual. |
| F-D2 | §4.6: mensaje de `STORAGE_WRITE_FAILED` sólo definido para `POST`. | En `DELETE` el mensaje es "No se pudo eliminar el favorito; los favoritos anteriores se conservan." | El código (`STORAGE_WRITE_FAILED`) es el contractual; el mensaje es informativo. |
| F-D3 | §4.4: archivo corrupto = JSON inválido o `schemaVersion != 1`; validación ligera. | También se considera corrupto: `schemaVersion` ausente, `createdAt` no RFC 3339, favorito sin `id`, `type` desconocido o `id` duplicado. | Nunca arrancar sobre datos que no se entienden (contrato §7). |
| F-D4 | §4.5: reglas de `book`. | `book:""` → "es obligatorio y no puede estar vacío"; más de 40 caracteres → error de longitud (sin consultar el registro). | `minLength`/`maxLength` del esquema. |
| F-D5 | §4.5: capítulo con libro desconocido. | Se valida contra 1–150 y sólo se reporta si está fuera de ese rango (el libro ya tiene su propio issue). | Literal del plan. |
| F-D6 | §4.4 paso 7 (opcional). | `fsync` del directorio tras el `rename` en sistemas no Windows, ignorando errores. | Durabilidad del rename en Linux/Docker. |
| F-D7 | §4.2 API pública. | Se exportan además `DecodeCreate` (cuerpo ya leído), `DecodeCreateRequest` (con límite de 64 KiB), `NewUUID` y `FileStore.Path()`. | Tests unitarios y logs. |
| F-D8 | Tarea 7/8: Docker y README del slice. | El README se escribió una sola vez al final (ver T-D1). | Igual que en el slice 1. |

## Observaciones de verificación

- `go test -race ./...` (en `golang:1.27`) pasa, incluido U-F-22 (50 `Add` concurrentes del mismo favorito + 50 distintos → 51 registros y archivo coherente).
- Docker Compose (perfil `fake`): M-F-1…M-F-9 verificados manualmente. En M-F-9 (`chmod 0555 /data`), `POST` y `DELETE` devolvieron `500 STORAGE_WRITE_FAILED`, el listado mostró la lista previa y, tras restaurar permisos, `POST` → `201`. El log del contenedor registra la causa (`permission denied`) sin exponerla al cliente.
- Arranque con `/data/favorites.json` corrupto: el contenedor termina con código 1 y mensaje `favorites file /data/favorites.json is corrupt: …`; el archivo no se modifica.
- La imagen corre como `uid=10001(app)`; el archivo de favoritos se crea con permisos `0600` (lo crea `os.CreateTemp`), suficiente porque sólo lo usa ese usuario.
