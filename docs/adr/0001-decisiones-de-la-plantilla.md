# ADR 0001 — Decisiones de la plantilla

- Estado: aceptado
- Fecha: 2026-11-28
- Ref: CX9-6209

## Contexto

Federico y su asistente trabajan juntos sobre muchos repos pequeños. Cada repo
repetía a mano las mismas reglas (formato de commit, escaneo de secretos,
arquitectura hexagonal, flujo de PR) y cada vez quedaban un poco distintas. Hace
falta un punto de partida que traiga las reglas ya ejecutables, no solo escritas.

## Decisión

1. **Un repo con dos módulos independientes** (`go/` y `java/`) que implementan el
   mismo contrato pequeño. No hay build compartido: cada stack se copia solo.
2. **Contrato antes que código** (`CONTRACT.md`): alcance, no-objetivos, invariantes,
   errores, puertos y criterios de aceptación, cada criterio con su test.
3. **Hexagonal con puertos explícitos para reloj y azar.** El dominio es puro; lo
   hace cumplir una herramienta, no una convención: depguard en Go, ArchUnit en Java.
4. **Fake y adapter real pasan la misma suite de contrato.** El fake nunca se
   valida contra sí mismo. Sin Mockito: los fakes se escriben a mano.
5. **Guards ejecutables y versionados** (`.githooks/`, `scripts/`): el formato del
   commit, gitleaks y el grep de datos personales corren en local y se repiten
   en CI, porque un hook local se puede saltar con `--no-verify`.
6. **Gates estrictos sin escape.** golangci-lint con reglas de dependencia,
   staticcheck, Error Prone con NullAway como error, `-Werror`, umbral PIT >= 85 %
   en el dominio Java. Si un gate falla se corrige el código; no se baja el gate sin un ADR.
7. **Harness de simulación determinista en `go/sim`**, adaptado de
   cortex9-simtest-harness: scheduler con semilla, inyección de fallos y exploración
   de semillas con invariantes. Se dejó afuera el checker de linealizabilidad, el
   SUT de referencia y la CLI para no sobreconstruir.
8. **Flujo rama → PR → CI verde → fast-forward**, sin force-push (ver `CONTRIBUTING.md`).

## Alternativas descartadas

- **Go y Java en un solo build:** acopla versiones y herramientas sin ganar nada.
- **Mockito / testify mocks:** los mocks verifican llamadas, no comportamiento; un fake
  con contrato sí detecta divergencias.
- **pre-commit framework:** una dependencia más; bash alcanza y se lee entero.
- **Mutación en Go como gate:** se probó gremlins sobre `internal/domain` y el mismo
  comando dio 27 mutantes en una corrida y 3 en las siguientes. Sin un resultado
  repetible no se declara un gate; queda pendiente (ver README).

## Consecuencias

- (+) Un repo nuevo arranca con las reglas ya activas y probadas por autotests.
- (+) Un cambio de arquitectura que rompe la regla de dependencias falla el build.
- (−) Dos copias del mismo ejemplo hay que mantenerlas alineadas a mano.
- (−) `guard-pii` es heurístico y puede dar falsos positivos.
- (−) El formato de commit es rígido a propósito; los mensajes cortos no pasan.

## Cómo se verifica

`make check` en local y el workflow `ci` en cada PR. Los guards tienen su propio
autotest (`scripts/test-guards.sh`) y los gates de arquitectura se probaron
introduciendo imports prohibidos a propósito (ver README).
