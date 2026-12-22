# Innovasis Challenge · API Bíblica (especificación de origen)

Resumen fiel del enunciado. Es la fuente de verdad contra la que el Planner planea y el Reviewer revisa.

## Objetivo

API REST en Go con **Gin** que consulta versículos en español por tema y permite guardar temas y versículos favoritos. Flujo **Organic Driven Development (ODD)** + **Vertical Slices**, con tres agentes: Planner, Worker y Reviewer.

## Alcance funcional

### Consulta de versículos por tema

| Tema       | Identificador |
|------------|---------------|
| Alma       | `soul`        |
| Elección   | `election`    |
| Bautismo   | `baptism`     |
| Santa Cena | `holy-supper` |
| Vestimenta | `clothing`    |

- El repositorio define un **catálogo de referencias** para los cinco temas; el texto de cada referencia se recupera de **Bible API** (docs: https://docs-bible-api.netlify.app/api/verses).
  Un tema puede incluir pasajes relacionados aunque el texto no contenga la palabra del tema.
- Cada resultado incluye: **libro, capítulo, número de versículo, texto y versión**.
- Sin `version` → **Reina Valera 1960** (`rv1960`). Con `version=nvi` → texto de **Nueva Versión Internacional** para **las mismas referencias**.

### Favoritos

- Guardar un **tema del catálogo** o un **versículo devuelto por la API**; **listar** todos; **eliminar** cualquiera por su **ID**.
- Un versículo guardado conserva su referencia, texto y versión. La misma referencia en dos versiones = dos favoritos distintos.
- Una sola lista local persistida en archivo (p. ej. JSON). Inicia vacía si el archivo no existe; se conserva al reiniciar.
- El listado funciona aunque Bible API esté indisponible. Sin base de datos ni autenticación.

## Contrato HTTP mínimo

Documentar el esquema JSON para crear cada tipo de favorito y el formato común de errores.

## Flujo de agentes

| Agente   | Responsabilidad | Entregable |
|----------|-----------------|------------|
| Planner  | Plan de implementación, contrato del API y respuestas esperadas, pruebas de la funcionalidad. | `docs/<feature>/plan.md` |
| Worker   | Implementa el servicio siguiendo el plan. | Código fuente con tests |
| Reviewer | 1) Revisa que el plan cumpla la especificación. 2) Revisa el código contra la especificación y ejecuta sus propias verificaciones. Cada hallazgo indica criterio afectado, cómo reproducir y resultado esperado. | `docs/<feature>/review.md` |

El Planner entrega el plan antes del primer cambio de implementación. El Reviewer revisa al terminar el Worker. Si hay un incumplimiento bloqueante, el Worker corrige y el Reviewer re-verifica el criterio afectado. El historial de Git conserva evidencia del ciclo.

## Criterios de aceptación

1. **AC1** — Los cinco temas devuelven al menos un versículo. Sin `version` usa `rv1960`; con `version=nvi` devuelve las mismas referencias con texto NVI.
2. **AC2** — Se puede crear, listar y eliminar un favorito de cada tipo. Los favoritos sobreviven a un reinicio y un duplicado no crea un segundo registro.
3. **AC3** — Códigos documentados ante entradas inválidas, temas o favoritos inexistentes, fallos del proveedor y tiempos de espera agotados.
4. **AC4** — Un error de escritura local se informa al cliente y conserva los favoritos previamente guardados.
5. **AC5** — Contrato, implementación y revisión coinciden. El README permite ejecutar el proyecto desde un clon limpio.

## Entrega

Repositorio con código, estructura ODD con entregables, `README.md` con instrucciones. Proyecto dockerizado; idealmente documentación de pruebas manuales y tests unitarios y de integración.

## Nota de entorno (2026-12-07)

El host documentado del proveedor, `https://bible-api.deno.dev`, **no resuelve en DNS** al momento de construir este proyecto (verificado también contra 8.8.8.8). Por eso la URL base debe ser configurable y la verificación automática no puede depender del proveedor real.

## Actualización del entorno (2026-12-09)

- **Bible API se mudó** al nuevo Deno Deploy: `https://bibleapi.atticus64.deno.net`. Es el mismo servicio (`/api/versions` responde idéntico a la documentación), pero la documentación no se actualizó.
- **El host nuevo no tiene datos de versículos.** Los endpoints de metadatos responden (`/api/books`, `/api/book/{libro}`, `/api/versions`), pero toda lectura de versículos devuelve `200` vacío (`[]` en `/api/read/{v}/{libro}/{cap}/{vers}`, `"vers":[]` en el capítulo) para `rv1960`, `nvi`, `rv1995` y `kjv`, y la búsqueda responde `500`. Coincide con el issue abierto del repositorio upstream «When deploying, verses from books are not received» (desde 2025-07-08). El repositorio upstream no incluye los textos, así que tampoco se puede alojar localmente con datos.
- **Consecuencia:** hoy ningún cliente puede obtener texto de versículos de Bible API. Apuntado al host nuevo, este servicio responde `502 PROVIDER_ERROR` con `reason:"invalid_payload"`, como documenta el contrato.
- **Decisión del usuario (2026-12-09):**
  1. La URL por defecto del proveedor pasa a ser el host nuevo, para que el servicio funcione sin cambios el día que Bible API recargue sus datos.
  2. Se agrega **bolls.life** (`https://bolls.life`, sin clave) como **proveedor de respaldo automático** cuando Bible API falla o no devuelve los versículos pedidos. Bible API sigue siendo la fuente principal; el respaldo es una desviación consciente del enunciado («recupera el texto … desde Bible API»), justificada por la caída del proveedor, y debe quedar documentada y visible en las respuestas.
  3. El repositorio no debe contener texto bíblico real (RV1960 y NVI tienen derechos de autor): los fixtures y la documentación usan texto de marcador.
- **Hallazgos posteriores:**
  - **bolls.life retiró la NVI** (2026-12-09). La lista en su catálogo, pero para cualquier versículo NVI devuelve el mismo aviso del sitio en lugar del texto. Por eso el usuario decidió que el respaldo cubra **sólo `rv1960`**: con `version=nvi` el servicio mantiene el error documentado hasta que Bible API recargue sus datos, y nunca entrega otra traducción como si fuera NVI.
  - **bolls.life limita la tasa de peticiones** (2026-12-10): ante muchas peticiones seguidas responde `429` (hallazgo T-10 de `docs/topics/review.md`).

## Actualización del entorno (2026-12-15)

- **Bible API sigue sin datos.** El 2026-12-15 el host nuevo seguía respondiendo `200` con `[]` a toda lectura de versículos.
- **Proveedores con NVI.** La NVI es de Biblica y tiene derechos de autor.
  - **API.Bible** la lista con «Unique License»: exige un acuerdo de licencia directo con Biblica. No es viable para este proyecto.
  - **YouVersion Platform** (`https://api.youversion.com/v1`, cabecera `X-YVP-App-Key`) la tiene en su catálogo, publicada por Biblica: id `128` («Nueva Versión Internacional 2025», `NVI-S`), id `2664` («Nueva Versión Internacional (Spanish New International Version) 2015», `NVI-S`) e id `1637` («Spanish NVI», `NVIC`, `es-ES`). La App Key es gratuita y se obtiene en el Platform Portal, pero sólo lee una versión después de que el desarrollador acepta en el Portal la licencia de su editorial; si no, la API responde `403`.
- **Decisión del usuario (2026-12-15):** llegar al 100 % del AC1 sirviendo la NVI real desde YouVersion.
  1. Se agrega **YouVersion Platform como proveedor de `nvi`** cuando Bible API falla. Bible API sigue siendo la fuente principal de las dos versiones y bolls.life sigue siendo el respaldo de `rv1960`. Nunca se entrega otra traducción como si fuera NVI.
  2. **La App Key es personal y secreta.** Se lee del entorno (`YOUVERSION_APP_KEY`, por ejemplo desde un `.env` que Git ignora) y nunca aparece en el repositorio, en los logs ni en las respuestas. Sin clave, `nvi` mantiene el error documentado; quien evalúe el proyecto necesita su propia clave gratuita para ver la NVI.
  3. Se respetan las condiciones de YouVersion: la respuesta muestra la atribución (copyright) de la versión y la caché sigue sus reglas.
  4. El repositorio sigue sin contener texto bíblico real.
- **Pendiente al escribir esto:** la clave del usuario ya lista las tres ediciones de la NVI, pero aún no puede leerlas: falta aceptar la licencia de Biblica en el Portal.

## Actualización del entorno (2026-12-18)

- **YouVersion no puede servir la NVI con la clave del usuario.** Para leerla hay que aceptar la licencia de Biblica, y el usuario prefirió buscar otra fuente. El cliente de YouVersion se queda en el código para quien sí tenga clave y licencia.
- **Otras fuentes revisadas (2026-12-18).**
  - **bolls.life** lista la NVI, pero sigue retirada: su catálogo la marca con `"ablated": true` y en lugar del versículo devuelve el aviso del operador.
  - **ApiBiblia** (`https://api.apibiblia.com/v1`) la anuncia en su documentación, pero no la sirve: con una clave válida, `GET /v1/versions` no la incluye y un versículo en `NVI` responde `404`.
  - **Biblia.com** no la tiene en su API, que además está cerrada a registros nuevos. **BibleServer** no ofrece el texto por API. **Bible Gateway** exige credenciales y no explica cómo obtenerlas. Los catálogos de getbible.net, bible.helloao.org, biblesupersearch.com y bible-api.com no incluyen la NVI.
  - **API Biblia en español** sí la sirve, sin cuenta ni clave. Especificación OpenAPI: `https://ajphchgh0i.execute-api.us-west-2.amazonaws.com/dev/openapi.json`; documentación: <https://samueldaviddelacruz.github.io/spanish-bible-api>. Versiones: `RVR1960`, `LBLA` y `NVI`.
- **Comprobado con API Biblia en español el 2026-12-18.**
  - `GET /api/books/spa-NVI:{OSIS}/verses/{capítulo}:{desde}-{hasta}?version=NVI` devolvió los 33 versículos del catálogo en 20 peticiones, una por referencia: todas `200`, con los números exactos, `id` con prefijo `spa-NVI:` y textos distintos de los de RVR1960.
  - Cada versículo trae `id`, `reference`, `chapterId`, `chapterNumber`, `verseNumber`, `text` y `cleanText`. En los 33, `cleanText` empieza con el número del versículo pegado al texto, sin separador (`16Texto…`), y no contiene marcado, notas ni títulos. `text` sí puede llevar títulos en HTML.
  - Sin `version=NVI`, o con el `id` de otra traducción, responde `404`. Un versículo inexistente, también al final de un rango, da `404`; un libro o una versión que no existen, `422`. Los errores son JSON con `title`, `status` y `detail`.
  - Responde con `Cache-Control: public, max-age=14400`. Con 4 peticiones a la vez, la más lenta tardó 1,6 s.
- **Límites conocidos.** Es un proyecto independiente: no indica con qué licencia sirve los textos ni garantiza el servicio. Puede desaparecer o retirar la NVI, como pasó con bolls.life.
- **Decisión del usuario (2026-12-18):** buscar y agregar otra API que entregue la NVI sin contrato.
  1. **API Biblia en español sirve `nvi`** cuando Bible API falla. No necesita clave, así que la NVI funciona al clonar el proyecto. Bible API sigue siendo la fuente principal de las dos versiones, y bolls.life, el respaldo de `rv1960`.
  2. YouVersion queda como opción para quien tenga clave y licencia.
  3. La respuesta en `nvi` muestra el crédito de la NVI. La página de derechos de la edición de la NVI en [Biblia.com](https://biblia.com/books/nvi/offset/147044) permite citar hasta 500 versículos sin permiso escrito, si no forman un libro completo ni el 25 % de la obra y se incluye el crédito. El catálogo usa 33.
  4. Se mantiene lo anterior: nunca se entrega otra traducción como si fuera NVI, y el repositorio no contiene texto bíblico real.

## Actualización del entorno (2026-12-22)

- **Decisión del usuario:** quitar del proyecto la conexión con YouVersion.
  - Sólo podía servir la NVI con la licencia de Biblica, que el usuario no aceptó.
  - Sin ella, cada petición `nvi` hacía antes una petición a YouVersion que siempre fallaba con `403`.
- **Qué queda:**
  - La NVI sigue llegando de API Biblia en español, sin clave, cuando falla Bible API.
  - La RVR1960 sigue llegando de bolls.life en el mismo caso.
  - Bible API sigue siendo la fuente principal, como pide este enunciado.
- **Sin claves:** el proyecto ya no necesita ninguna clave ni ningún archivo `.env`.
- **Historial:** la integración con YouVersion se conserva en Git (filas 26–32 de `AGENTS.md`).
