# Flujo de agentes (ODD + Vertical Slices)

Este repositorio se construye con tres agentes independientes. Cada uno firma sus commits con su propia identidad de Git, para que el historial muestre quién produjo qué.

| Agente   | Identidad de commit                          | Prefijo   | Escribe en |
|----------|----------------------------------------------|-----------|------------|
| Planner  | `Planner Agent <planner@agents.local>`       | `plan:`   | `docs/<feature>/plan.md`, `docs/contract.md` |
| Worker   | `Worker Agent <worker@agents.local>`         | `feat:` / `fix:` / `test:` / `chore:` | código, tests, Dockerfile, README |
| Reviewer | `Reviewer Agent <reviewer@agents.local>`     | `review:` | `docs/<feature>/review.md` |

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
