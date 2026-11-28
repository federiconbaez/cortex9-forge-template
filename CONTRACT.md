# CONTRACT — <nombre del proyecto>

> Plantilla. Copiala al repo nuevo, reemplazá cada `<...>` y borrá las notas en
> cursiva. Un contrato sin criterios de aceptación verificables no está
> terminado. Ejemplo completo: [docs/CONTRACT-ticket-example.md](docs/CONTRACT-ticket-example.md).

Ref: CX9-<n> · Licencia: Apache-2.0 · <stack y versión mínima>

## 1. Propósito

*Una o dos frases: qué problema resuelve y para quién.*

## 2. Alcance

*Lo que sí hace. Una viñeta por capacidad, cada una comprobable.*

- <capacidad 1>
- <capacidad 2>

## 3. No-objetivos

*Lo que no hace y no va a hacer en esta versión. Evita que alguien lo asuma y
sirve para rechazar scope creep con un enlace.*

- <límite 1>
- <límite 2>

## 4. Invariantes

*Propiedades que se cumplen siempre, en cualquier orden de operaciones.
Numeradas (`I1`, `I2`, ...) para citarlas desde los tests y los ADRs.*

- **I1 <nombre>:** <enunciado>
- **I2 <nombre>:** <enunciado>

## 5. Errores

*Cada fallo posible, con nombre estable. Quien llama tiene que poder distinguirlos
sin parsear texto.*

| Error | Cuándo ocurre | Qué debe hacer quien llama |
|-------|---------------|----------------------------|
| `<Error1>` | <condición> | <acción> |

## 6. Puertos

*Todo lo que el dominio necesita del mundo exterior (tiempo, azar, almacenamiento,
red) es un puerto. Para cada puerto: firma, garantías que da y que exige, y qué
adapters existen. Todo adapter pasa la misma suite de contrato.*

| Puerto | Firma | Garantías | Adapters |
|--------|-------|-----------|----------|
| `<Puerto>` | `<firma>` | <garantías> | <fake>, <real> |

## 7. Criterios de aceptación

*Lista verificable. Cada criterio apunta al test, comando o gate que lo prueba.
Si no se puede automatizar, decir quién lo revisa y cómo.*

- [ ] **A1** <criterio> — verificado por `<test o comando>`
- [ ] **A2** <criterio> — verificado por `<test o comando>`

## 8. Límites conocidos y riesgos

*Lo que está mal o incompleto hoy. Se actualiza con cada PR, con números medidos.*

- <límite o riesgo>
