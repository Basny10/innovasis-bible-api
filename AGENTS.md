# Flujo de agentes (ODD + Vertical Slices)

Este repositorio se construye con tres agentes independientes. Cada uno firma sus commits con su propia identidad de Git, para que el historial muestre quién produjo qué.

| Agente   | Identidad de commit                          | Prefijo   | Escribe en |
|----------|----------------------------------------------|-----------|------------|
| Planner  | `Planner Agent <planner@agents.local>`       | `plan:`   | `docs/<feature>/plan.md`, `docs/contract.md` |
| Worker   | `Worker Agent <worker@agents.local>`         | `feat:` / `fix:` / `test:` / `chore:` | código, tests, Dockerfile, README |
| Reviewer | `Reviewer Agent <reviewer@agents.local>`     | `review:` | `docs/<feature>/review.md` |
| Orquestador | `Project Setup <setup@agents.local>`      | `chore:` / `docs:` | arranque del repo (`docs/challenge.md`, este archivo) y la sección de evidencia; no toca código ni los entregables de los agentes |

Ejemplo de commit con identidad:

```sh
git -c user.name="Worker Agent" -c user.email="worker@agents.local" commit -m "feat(favorites): ..."
```

## Slices

Cada feature es un slice vertical (handler → servicio → almacenamiento/proveedor → tests) en `internal/<feature>/` y su documentación en `docs/<feature>/`.

## Ciclo

1. Planner escribe `docs/<feature>/plan.md` (y el contrato común) **antes** de cualquier código.
2. Worker implementa slice por slice, con tests, en commits pequeños.
3. Reviewer verifica el plan contra `docs/challenge.md` y el código contra el plan, ejecuta sus propias pruebas y escribe `docs/<feature>/review.md`. Cada hallazgo: criterio afectado, pasos para reproducir, resultado esperado vs. obtenido, severidad (bloqueante / no bloqueante).
4. Si hay bloqueantes: Worker corrige en commits `fix:` que citan el ID del hallazgo; Reviewer re-verifica y actualiza `review.md` con el resultado.

## Evidencia del ciclo

Herramienta: subagentes de Claude Code (modelo Claude Opus 5.5). Cada rol corrió como un agente separado, con su propio contexto. El orquestador sólo les pasó instrucciones; no editó código, planes, README ni revisiones.

| # | Paso | Agente | Commits | Resultado |
|---|---|---|---|---|
| 0 | Arranque | Orquestador | `3ea5606` | Especificación (`docs/challenge.md`) y este flujo |
| 1 | Plan | Planner | `f6ffa32` | `docs/contract.md`, `docs/topics/plan.md`, `docs/favorites/plan.md`, antes de cualquier código |
| 2 | Implementación | Worker | `db1dcf2`…`4e6ae3f` (18) | Código por slice, tests, Docker, README y `worker-notes.md` |
| 3 | Revisión | Reviewer | `ae3e553` | Ambos `review.md`: *Aprobado con observaciones*, sin bloqueantes; hallazgos T-01…T-05, F-01 y F-02 |
| 4 | Ajuste del plan | Planner | `7118bd2` | Decisiones para T-01, T-02, T-03, F-01 y F-02 en el contrato y en el §9 de cada plan |
| 5 | Correcciones | Worker | `76b393e`…`5d6fff6` (9) | 7 commits `fix:`, uno por hallazgo y citando su ID (T-01…T-05, F-01, F-02), más 2 commits `docs:` (aviso sobre el `curl` de Git Bash y `worker-notes.md`) |
| 6 | Re-verificación | Reviewer | `18fa08b` | §5 de cada `review.md`: los 7 hallazgos corregidos; nueva sugerencia T-06 |
| 7 | Corrección T-06 | Worker | `822e627` | Limpieza de M-T-12 en el README; sin cambio de plan (la diferencia queda en `docs/topics/worker-notes.md`) |
| 8 | Evidencia | Orquestador | `69b830d` | Esta sección |
| 9 | Re-verificación T-06 y evidencia | Reviewer | `8169e48` | T-06 corregido; nueva sugerencia T-07 sobre el texto de esta sección |
| 10 | Corrección T-07 | Orquestador | `414a723` | Texto de esta sección |
| 11 | Re-verificación T-07 | Reviewer | `63d6f1b` | §5 de `docs/topics/review.md` |
| 12 | Publicación | Orquestador | `cad9b54` | `.env` en `.gitignore` antes de publicar el repositorio en GitHub |
| 13 | URL del repositorio | Worker | `6737dcd` | URL real de `git clone` en el README |
| 14 | Cambio del entorno | Orquestador | `ae88cf7` | `docs/challenge.md`: Bible API se mudó de host y no devuelve versículos; decisión del usuario: el host nuevo por defecto y bolls.life como respaldo |
| 15 | Plan del respaldo | Planner | `8113b54` | Contrato y §10 de `docs/topics/plan.md`. El Planner encontró que bolls.life retiró la NVI; el usuario decidió que el respaldo cubra sólo `rv1960` |
| 16 | Implementación del respaldo | Worker | `6191635`…`4269384` (9) | Host nuevo, cliente de bolls.life, respaldo con el campo `provider`, proveedor falso, tests en vivo opcionales, README y `worker-notes.md` |
| 17 | Revisión del respaldo | Reviewer | `c14d91f` | §6 de `docs/topics/review.md`: *Aprobado con observaciones*, sin bloqueantes; hallazgos T-08…T-10 |
| 18 | Ajuste del plan | Planner | `20f0fc9` | Decisiones para T-08, T-09 y T-10 en el contrato y en el §11 del plan de topics |
| 19 | Correcciones | Worker | `116e1dd`…`0120d5b` (9) | 7 commits `fix:` y 1 `docs(readme)`, cada uno citando su hallazgo (T-08, T-09, T-10), más `worker-notes.md` |
| 20 | Evidencia | Orquestador | `84b4f33`, `20216f0` | Nota en `docs/challenge.md` de que bolls.life retiró la NVI y limita la tasa; filas 12–21 y hashes de las filas 10 y 11 |
| 21 | Re-verificación | Reviewer | `a02f6f2` | §7 de `docs/topics/review.md`: T-08, T-09 y T-10 corregidos y evidencia verificada; nueva sugerencia T-11 |
| 22 | Ajuste del plan T-11 | Planner | `3c0049f` | Regla L7 ampliada (§11.7 del plan de topics): cualquier `&` seguido de letra o `#` → `invalid_payload` |
| 23 | Corrección T-11 | Worker | `d3e8844` | Commit `fix:` que cita T-11; casos nuevos en U-BOL-11 e I-T-29 |
| 24 | Evidencia T-11 | Orquestador | `edb97c1` | Hashes de las filas 20 y 21 y filas 22–25 |
| 25 | Re-verificación T-11 | Reviewer | `e3b0376` | §8 de `docs/topics/review.md` |
| 26 | NVI con YouVersion | Orquestador | `461c114` | `docs/challenge.md`: decisión del usuario de servir la NVI con la API de YouVersion y una clave propia, que nunca entra en el repositorio |
| 27 | Plan de YouVersion | Planner | `2ff62e4` | Contrato y §12 del plan de topics (D18–D31) |
| 28 | Implementación de YouVersion | Worker | `bb8ca40`…`a2508e4` (13) | Cliente de YouVersion, tipo `secret.Secret` para la clave, caché según `Cache-Control`, respaldos por versión con `attribution` y `retryAfter`, proveedor falso, pruebas en vivo opcionales, README y `worker-notes.md` |
| 29 | Revisión de YouVersion | Reviewer | `62670d8`, `4759cc0`, `50c4624` | §9 de `docs/topics/review.md`: *Aprobado con observaciones*, sin bloqueantes; hallazgos T-12…T-14 |
| 30 | NVI sin clave | Orquestador | `e9b2abb` | `docs/challenge.md`: YouVersion sólo sirve la NVI tras aceptar otra licencia, y el usuario prefirió una fuente que no la pida. API Biblia en español, elegida tras comprobar en vivo los 33 versículos del catálogo |
| 31 | Ajuste del plan | Planner | `bc2a4db` | Decisiones para T-12, T-13 y T-14 en el contrato y en el §13 del plan de topics |
| 32 | Correcciones | Worker | `96f7a02`…`4ee7729` (4) | 3 commits `fix:`, cada uno citando su hallazgo (T-12, T-13, T-14), más `worker-notes.md` |
| 33 | Plan de API Biblia en español | Planner | `d8a8d1e` | Contrato y §14 del plan de topics (D32–D42) |
| 34 | Implementación de API Biblia en español | Worker | `15e491b`…`7b0a3a5` (14, más `1c5d4d0` de la fila 35 en medio) | Cliente nuevo que valida cada versículo, todos los respaldos de una versión en orden, crédito de la NVI, `fake.env` para las demos, pruebas en vivo sin clave, README y `worker-notes.md` |
| 35 | Revisión, primera fase | Reviewer | `1c5d4d0` | §10 de `docs/topics/review.md`, hasta `3ca2112`: *Aprobado con observaciones*, sin bloqueantes; T-12…T-14 corregidos; hallazgos T-15…T-17 |
| 36 | Ajuste del plan | Planner | `9d81d1f` | Decisiones para T-15, T-16 y T-17 y plazo de 10 s, en el contrato y en el §15 del plan de topics |
| 37 | Correcciones | Worker | `c307a7f`…`4ad6281` (9) | 5 commits `fix:`, que citan su hallazgo (T-15, T-16, T-17 y T-18) o el plazo de 10 s; 1 `test:` y 1 `docs(readme)` con tres detalles menores de la revisión; los resultados en vivo en el README, y `worker-notes.md`. T-18 y esos detalles los señaló el Reviewer en la segunda fase, antes de escribir el §11 |
| 38 | Prueba en vivo y evidencia | Orquestador | `2c9115f` | Hashes de las filas 24 y 25 y filas 26–39. La API completa, en una copia limpia con la clave del usuario y sin la licencia de la NVI (M-T-22 y M-T-23, 2026-12-21): los 5 temas en `nvi` → `200` de `spanish-bible-api`, con el crédito y 5, 6, 5, 11 y 6 versículos; el `403` de YouVersion, sólo en el log; `rv1960` → `200` de bolls.life, sin crédito; un favorito de la NVI se guarda, sigue tras reiniciar y se borra; la clave no aparece en el log ni en las respuestas |
| 39 | Revisión final | Reviewer | `73dd9cd` | §11 de `docs/topics/review.md` |
| 40 | Retirada de YouVersion | Orquestador | `5d35a07` | `docs/challenge.md`: el usuario pidió borrar lo que no funcionó. YouVersion sale del proyecto, porque sin la licencia de Biblica nunca sirvió la NVI; la clave del usuario ya no está en ningún `.env` |
| 41 | Plan de la retirada | Planner | `36cc305` | Contrato y §16 del plan de topics (D46–D57): qué sale, qué se queda y las tareas 61–69 |
| 42 | Retirada | Worker | `3cc37af`…`9dba9ce` (9) | Sin los paquetes `youversion` y `secret`, las `YOUVERSION_*`, las rutas de YouVersion del proveedor falso, `.env.example` ni su sección del README; U-CFG-10 nuevo. En vivo pasan LT-6 y la parte `nvi` de LT-4; en `rv1960`, bolls.life limitó la tasa en el último tema, que no se reintentó. Y `worker-notes.md` |
| 43 | Prueba en vivo y evidencia | Orquestador | `6a27179` | Hashes de las filas 38 y 39 y filas 40–44. M-T-7 y M-T-29, en una copia limpia sin clave ni `.env` (2026-12-22): los 5 temas en `nvi` → `200` de `spanish-bible-api`, con el crédito y 5, 6, 5, 11 y 6 versículos; en `rv1960` → `200` de bolls.life, sin crédito, y la repetición sale de su caché; un favorito de la NVI se guarda, sigue tras reiniciar y se borra; la línea de arranque lleva las claves de `TestStartupAttrs`; con `FALLBACK_ENABLED=false` y con `SPANISH_BIBLE_ENABLED=false`, `nvi` → `502` como pide M-T-29, sin llegar a API Biblia en español; YouVersion no aparece en el log ni en las respuestas |
| 44 | Revisión de la retirada | Reviewer | `9e7f375` | §12 de `docs/topics/review.md`: *Aprobado con observaciones*, sin bloqueantes; sugerencia T-19 sobre el texto de esta sección |
| 45 | Corrección T-19 | Orquestador | commit `docs: fix agent-cycle evidence wording (T-19)` | Texto de esta sección: de las pruebas que salieron del README, la fila 38 sólo cita M-T-22 y M-T-23. Hashes de las filas 43 y 44 y filas 45 y 46 |
| 46 | Re-verificación T-19 | Reviewer | commit `review: re-verify T-19` | §13 de `docs/topics/review.md` |

El enunciado exige el ciclo de corrección sólo ante incumplimientos bloqueantes. No hubo ninguno en ninguna revisión ni re-verificación; aun así, todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron (revisión → corrección → re-verificación), para que contrato, implementación y revisión coincidan. Cuando la corrección cambiaba una decisión de diseño o del contrato (T-01, T-02, T-03, F-01, F-02; luego T-08 a T-11 y T-12 a T-17), el Planner ajustó antes el contrato y los planes (`7118bd2`, `20f0fc9`, `3c0049f`, `bc2a4db`, `9d81d1f`); las correcciones sólo de documentación (T-04 a T-07, T-18 y T-19) fueron directo al commit de corrección.

Las filas 14–25 son un segundo ciclo completo, abierto por un cambio del entorno y no por un hallazgo: Bible API se mudó de host y dejó de devolver versículos (ver «Actualización del entorno» en `docs/challenge.md`).

Las filas 26–39 son un tercer ciclo, para que `version=nvi` devuelva la NVI real. Primero con YouVersion, que necesita una clave del operador y, para la NVI, una licencia que el usuario prefirió no aceptar. Después con API Biblia en español, que no pide clave (ver «Actualización del entorno (2026-12-15)» y «(2026-12-18)» en `docs/challenge.md`).

Las filas 40–46 son un cuarto ciclo, abierto por el usuario: pidió borrar lo que no funcionó, y YouVersion salió del proyecto. La NVI sigue llegando de API Biblia en español, sin clave (ver «Actualización del entorno (2026-12-22)» en `docs/challenge.md`). Con YouVersion salieron del README las pruebas que usaban la clave, M-T-19 a M-T-23 y M-T-26. La fila 38 cita dos de ellas, M-T-22 y M-T-23. Todas siguen en el historial de Git.

Para inspeccionarlo:

```sh
git log --reverse --format='%h %an: %s'
git shortlog -sn
git log --author="Reviewer Agent" -p -- 'docs/*/review.md'
```
