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

## Correcciones tras la revisión

Ronda de correcciones de la revisión `ae3e553`, según el plan y el contrato actualizados en `7118bd2`. Un commit `fix:` por hallazgo.

| ID | Commit | Cambio | Pruebas y verificación |
|---|---|---|---|
| F-01 | `3a1aa62` fix(favorites): ignore a leading UTF-8 BOM in request bodies (F-01) | `body = bytes.TrimPrefix(body, utf8BOM)` como primera operación de `DecodeCreate`: como mucho un BOM y sólo en el byte 0. El límite de 64 KiB se sigue aplicando a los bytes recibidos, BOM incluido. | U-F-24 (`TestDecodeBOM`): los casos del plan y además BOM tras un salto de línea, BOM tras el objeto y UTF-16 BE; 65 536 bytes con BOM se decodifican y 65 537 → 413. I-F-20. README: cómo crear cuerpos en PowerShell 5.1 y M-F-11. |
| F-02 | `c77f5de` fix(favorites): accept only verses returned by the API (F-02) | `CatalogLookup` (sustituye a `TopicLookup`: `TopicName` + `HasVerse`), `DecodeCreate(body, cat)` y `DecodeCreateRequest(w, r, cat)`; indicadores `bookOK`, `chapterOK` y `verseOK` y la entrada E17 con el texto exacto del contrato §2.5. El handler usa `h.cat`. La aserción `var _ favorites.CatalogLookup = (*topics.Catalog)(nil)` está en `internal/app/router.go`. Fixtures de versículo a `Juan 15:16`. | U-F-25, U-F-26 (más un caso con todas las incidencias a la vez: `study`, `text`, `verse`, `version`), U-F-27, I-F-21 (además compara el texto de la entrada con el ejemplo de `docs/contract.md` §2.5), I-F-22 (66 × 201 y 66 × 200 con los mismos `id`), I-F-23 y `TestHandlerRejectsVerseOutsideCatalog`. README: ejemplos con `Juan 15:16`, la regla en "Favoritos y persistencia" y M-F-12. |
| T-02 (compartido) | `9a2a89f` fix(app): disable trailing-slash and fixed-path redirects (T-02) | La configuración del router está en el slice de temas. | I-F-19: `GET`/`POST`/`DELETE /api/v1/favorites/`, `DELETE /api/v1/favorites/{id}/` y `GET /API/v1/favorites` → `404 ROUTE_NOT_FOUND` sin `Location`; la lista y el archivo no cambian. README M-F-13. |

### Desviaciones de esta ronda

| # | Plan | Implementación | Motivo |
|---|---|---|---|
| F-C1 | §6.1, tarea 11: commit propio `test(favorites): no redirect on trailing slash (T-02)`. | I-F-19 va en el commit `fix:` de T-02, junto con el cambio del router. | Un único commit `fix:` por hallazgo, como pidió el coordinador. |
| F-C2 | §6.1, tarea 12: un commit de README para F-01, F-02, T-04 y T-05. | Cada commit `fix:` actualiza la parte del README de su hallazgo (T-02: M-T-11 y M-F-13; T-03: M-T-12; F-01: PowerShell y M-F-11; F-02: `Juan 15:16` y M-F-12; T-04 y T-05: sus secciones). | Cada commit queda completo y se puede revisar por separado. |
| F-C3 | §5.1: los tests de `decode` usan un `CatalogLookup` falso. | `stubCatalog` (temas `baptism` y `election`; versículos `Juan 15:16` y `1 Corintios 11:23-26`). Las dos pruebas de límites de campo (`Juan 21:176` y `Salmos 150:1` con 2000 runas) usan `anyVerse`, que acepta cualquier versículo, porque prueban los límites de los campos y no la pertenencia al catálogo. | Así esas pruebas siguen probando lo mismo que antes de F-02. |
| F-C4 | §5.1: los tests de `model`, `store` y `repository` pueden seguir usando referencias arbitrarias. | `model_test.go` (U-F-1) pasa a `Juan 15:16`, como indica la tabla del plan; `store_test.go` y `repository_test.go` conservan `Juan 3:16` y `Salmos 119`. | U-F-27 confirma que la regla no se aplica ni al cargar ni en el repositorio. |
| F-C5 | I-F-8 (sin proveedor) creaba después del reinicio `Juan 3:17`, una variante de `verseBody`. | Ahora crea `Juan 15:16` en `nvi`. | `Juan 15:17` no está en el catálogo y daría `400`. |
| F-C6 | §4.5 paso 7: `chapterOK` cuando el libro es desconocido. | Con un libro desconocido, el capítulo se valida contra 1–150 (F-D5) y puede quedar `chapterOK = true`. No hay diferencia observable, porque E17 también exige `bookOK`. | Lectura literal del plan. |
| F-C7 | — | `RegisterRoutes` y `DecodeCreate*` documentan que `cat` no puede ser `nil`; no se comprueba en tiempo de ejecución. | El router sólo registra favoritos si `Deps.Catalog != nil`. |

Comprobaciones de PowerShell 5.1 para el README (F-01): la consola de esta máquina tiene valores por defecto modificados, así que se verificaron con `powershell.exe -NoProfile`. Resultado: `Out-File` y `>` escriben UTF-16 LE (`FF FE …`), `$OutputEncoding` es US-ASCII, `Set-Content` sin `-Encoding` escribe ANSI cp1252 (`—` = `97`, `á` = `E1`), `Set-Content -Encoding utf8` escribe `EF BB BF` + texto + CRLF, y `[IO.File]::WriteAllText` escribe UTF-8 sin BOM.

Contrapruebas de mutación (cambio revertido después de cada una): sin `TrimPrefix` fallan U-F-24 e I-F-20; quitando todos los BOM iniciales (en lugar de uno) fallan las mismas pruebas, por el caso de dos BOM; sin la comprobación E17 fallan U-F-25, U-F-26, I-F-21, I-F-23 y la prueba del handler; evaluando E17 aunque `chapter` o `verse` tengan su propia incidencia fallan U-F-8, U-F-9 y U-F-26.

Verificación final con Docker Compose (perfil `fake`):
- F-02: `Juan 15:16` en `rv1960` y en `nvi` → `201` y `201`. Un versículo copiado de `GET /topics/holy-supper/verses?version=nvi` → `201`. `Salmos 150:176` → `400` con la entrada exacta del contrato.
- F-01 (bash, `--data-binary`): con un BOM → `201`; el mismo cuerpo sin BOM → `200` con el mismo `id`; con dos BOM → `400 INVALID_JSON`.
- PowerShell 5.1 sin perfil, con `curl.exe`: M-F-11 → `201` y luego `200`. Con `WriteAllText` el `—` se conserva. Las tres advertencias del README se cumplen: `Out-File` → `400 INVALID_JSON`; `Set-Content` sin `-Encoding` guarda `�`; canalizar a `curl.exe` guarda `?`.
- M-F-5 (`docker compose restart api`): los mismos 11 `id`. M-F-6: `204` y luego `404 FAVORITE_NOT_FOUND`.

Observación nueva (no es un hallazgo de la revisión), documentada en el README en `09e6964`: en Git Bash, el `curl` de Git for Windows (`/mingw64/bin/curl`) corrompe los caracteres no ASCII pasados con `-d '…'`. El `—` de M-F-4 se guardó como `�` (`EF BF BD`); la petición sigue dando `201`. Se guarda bien con el `curl.exe` de Windows (`/c/Windows/System32/curl.exe`) o con el cuerpo en un archivo UTF-8 (`--data-binary @body.json` o `-d @body.json`). En Linux y macOS no ocurre.
