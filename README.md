# cortex9-forge-template

[![ci](https://github.com/federiconbaez/cortex9-forge-template/actions/workflows/ci.yml/badge.svg)](https://github.com/federiconbaez/cortex9-forge-template/actions/workflows/ci.yml)

Plantilla de cómo trabajamos Federico y su asistente sobre código: contrato por
escrito, arquitectura hexagonal, guards que se ejecutan solos, gates estrictos en
CI y un flujo de rama, PR, CI verde y fast-forward. Trae un ejemplo chico
(tickets con vencimiento) en Go y en Java, y un harness de simulación
determinista reutilizable en Go.

Para usarla: copiá la carpeta del stack que necesitás (`go/` o `java/`), más
`.githooks/`, `scripts/`, `.gitleaks.toml`, `Makefile`, `.github/` y los docs, y
reemplazá el ejemplo por tu dominio. Leé primero [CONTRIBUTING.md](CONTRIBUTING.md)
y [ADR 0001](docs/adr/0001-decisiones-de-la-plantilla.md).

## Contenido

| Ruta | Qué es |
|------|--------|
| `CONTRACT.md` | plantilla de contrato (alcance, no-objetivos, invariantes, errores, puertos, aceptación) |
| `docs/CONTRACT-ticket-example.md` | el contrato del ejemplo, con cada criterio apuntando a su test |
| `docs/adr/` | `0000-template.md` y ADR 0001 con las decisiones de la plantilla |
| `CONTRIBUTING.md` | flujo, reglas de historia y formato de commit |
| `.githooks/` | `commit-msg` (formato) y `pre-commit` (gitleaks + grep de datos personales) |
| `scripts/` | `check-commit-msg.sh`, `guard-pii.sh`, `test-guards.sh`, `retry.sh`, `install-hooks.sh` |
| `go/` | módulo Go: dominio, puertos, servicio, adapters, contrato, `sim/` (harness) |
| `java/` | proyecto Maven (Java 21): mismo ejemplo, ArchUnit, Error Prone + NullAway, jqwik, PIT |
| `.github/workflows/ci.yml` | jobs `guards`, `go` y `java` |
| `Makefile` | `check`, `test`, `mutation` y los pasos sueltos (`make help`) |

## Qué funciona (medido en la caja el 2026-11-28)

Todos los números salen de correr los comandos de abajo; no hay estimaciones.

- **Go:** 83 resultados de test en verde (53 de primer nivel y 30 subtests),
  con `-race`. Cobertura de sentencias: 86,9 % total; dominio 100,0 %,
  app 100,0 %, memory 100,0 %, sim 98,3 %, filestore 86,5 %, system 80,0 %
  (`internal/contract` es código de soporte de tests y no se mide).
  `golangci-lint` estricto: 0 hallazgos; `staticcheck`: limpio.
- **Fuzz Go:** 4 objetivos (`FuzzParseTicketID`, `FuzzDecode`, `FuzzParseTrace`,
  `FuzzParseFaultPlan`), 8 s cada uno sin hallazgos. En CI corren 10 s cada uno.
- **Java:** 92 tests en verde, 0 fallos, 0 omitidos (JUnit 5, jqwik, ArchUnit).
  Error Prone con NullAway como error y `-Werror` compilan sin avisos.
- **PIT (dominio Java):** 31/31 mutantes muertos con el grupo `STRONGER`, 100 %. El
  umbral declarado es 85 % (`pit.threshold` en `java/pom.xml`). Se comprobó que el
  gate se dispara: quitando los tests del dominio el puntaje bajó a 74 % y el
  build falló.
- **Guards:** `scripts/test-guards.sh` ejecuta 38 casos (formato de commit, datos
  personales y configuración de gitleaks), todos en verde. gitleaks sobre el
  historial y `guard-pii` sobre los archivos versionados: sin hallazgos.
- **Reglas de arquitectura probadas a propósito:** se agregaron imports prohibidos
  (`os`, `time`, `encoding/json`, un adapter) en el dominio y la app de Go, y
  `math/rand` en `sim`, y depguard los rechazó. En Java, un `Instant.now()` y un
  `System.currentTimeMillis()` en el dominio y un adapter importado desde la app
  hicieron fallar ArchUnit. Esos archivos de prueba no se commitearon.
- **Harness `go/sim`:** scheduler con semilla, red con fallos (drop, duplicado,
  reorden, demora, crash/restart, partición de un nodo) y `Explore`, que recorre
  semillas y verifica invariantes. Encuentra un bug plantado (receptor sin
  deduplicación) y reproduce su traza con la misma semilla.

## Qué no funciona o no está

- **Sin mutación en Go.** gremlins dio 27 mutantes en una corrida y 3 en las
  siguientes con el mismo comando sobre `internal/domain`; sin un resultado repetible
  no hay gate. Detalle en el ADR 0001.
- **PIT excluye `*PropertyTest` y `*ArchitectureTest`** (jqwik y ArchUnit no corren bajo
  PIT), así que el 100 % se mide solo con los tests de ejemplo.
- **El dominio de ejemplo es chico** (31 mutantes). Un 100 % acá no dice nada sobre
  tu proyecto: el umbral importa cuando el dominio crece.
- **`go/sim` no trae el checker de linealizabilidad, el KV de referencia ni la CLI** de
  cortex9-simtest-harness. Solo scheduler, fallos y exploración de invariantes.
- **Adapter de archivos:** un solo proceso escritor, sin `fsync` del directorio.
- **Cobertura de Java:** no hay gate de JaCoCo; el control es PIT.
- **`guard-pii` es heurístico:** puede dar falsos positivos y se le escapan datos que
  no sigan sus patrones. No reemplaza una revisión.
- **Los hooks locales se pueden saltar** con `--no-verify`; por eso CI repite el
  formato de commit, la identidad de autor/committer, gitleaks y el grep.
- **El guard de commits y su autotest listan los nombres que prohíben**, así que esas
  dos líneas existen en el repo por necesidad.
- `.gitleaksignore` tiene una entrada: un falso positivo verificado (la cadena `ABCDEF0123456789`
  en una lista de semillas de fuzz, commit `8e35bb0`). Se reescribió la línea en el árbol actual;
  la entrada cubre solo el historial, que no se reescribe sin el OK de Federico.
- Los hooks exigen `gitleaks` instalado; si falta, el commit falla a propósito.
- El estado del CI en `main` no está garantizado por este README: mirá el badge.

## Cómo reproducirlo

Requisitos: Go 1.24+, golangci-lint v2.15, staticcheck 2026.2, gitleaks 8.30.1 (la versión que fija CI; la 8.21 no detectó un falso positivo que la 8.30 sí),
JDK 21, Maven 3.9 y make. Los reintentos de descarga de Maven están en
`java/.mvn/maven.config`.

```bash
git clone https://github.com/federiconbaez/cortex9-forge-template && cd cortex9-forge-template
make hooks        # activa los hooks de este clon
make check        # guards, autotests, lint, tests Go, verify Java y PIT
```

Por partes:

```bash
make test-guards                       # 38 casos de commit-msg / pii / gitleaks
make go-lint go-test go-cover          # lint estricto, tests con -race, cobertura
make fuzz FUZZTIME=8s                  # los 4 fuzz targets
make java-verify mutation              # Maven verify y PIT (falla debajo de 85 %)
```

Reproducir un fallo de simulación: `sim.Explore(scenario, desde, cantidad)` devuelve cada
violación con su semilla; `Explore(scenario, semilla, 1)` la repite con la misma traza
(ver `go/sim/explore_test.go`).
