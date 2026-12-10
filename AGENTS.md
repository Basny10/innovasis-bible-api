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
| 10 | Corrección T-07 | Orquestador | commit `docs: … (T-07)` | Texto de esta sección |
| 11 | Re-verificación T-07 | Reviewer | último commit `review:` | §5 de `docs/topics/review.md` |

El enunciado exige el ciclo de corrección sólo ante incumplimientos bloqueantes. No hubo ninguno; aun así, todos los hallazgos no bloqueantes y las sugerencias se corrigieron y se re-verificaron (revisión → corrección → re-verificación), para que contrato, implementación y revisión coincidan. Cuando la corrección cambiaba una decisión de diseño o del contrato (T-01, T-02, T-03, F-01, F-02), el Planner ajustó antes el contrato y los planes (`7118bd2`); las correcciones sólo de documentación (T-04, T-05, T-06, T-07) fueron directo al commit de corrección.

Para inspeccionarlo:

```sh
git log --reverse --format='%h %an: %s'
git shortlog -sn
git log --author="Reviewer Agent" -p -- 'docs/*/review.md'
```
