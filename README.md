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
| `docs/adr/` | `0000-template.md`, ADR 0001 (decisiones de la plantilla) y ADR 0002 (linealizabilidad, mutación en Go, lock) |
| `CONTRIBUTING.md` | flujo, reglas de historia y formato de commit |
| `.githooks/` | `commit-msg` (formato) y `pre-commit` (gitleaks + grep de datos personales) |
| `scripts/` | `check-commit-msg.sh`, `guard-pii.sh`, `test-guards.sh`, `retry.sh`, `install-hooks.sh`, `mutation-go.sh`, `mutation-go-stability.sh` |
| `go/` | módulo Go: dominio, puertos, servicio, adapters, contrato, `sim/` (harness) |
| `java/` | proyecto Maven (Java 21): mismo ejemplo, ArchUnit, Error Prone + NullAway, jqwik, PIT |
| `.github/workflows/ci.yml` | jobs `guards`, `go` y `java` |
| `Makefile` | `check`, `test`, `mutation` y los pasos sueltos (`make help`) |

## Qué funciona (medido en la caja el 2026-11-28, ronda 2)

Todos los números salen de correr los comandos de abajo; no hay estimaciones.

- **Go:** 109 resultados de test en verde (78 de primer nivel y 31 subtests), 0 fallos y
  1 omisión por diseño (`TestLockHelperProcess`, el proceso auxiliar de las pruebas de lock,
  que solo corre cuando lo relanza otro test), con `-race`. Cobertura de sentencias: 87,3 %
  total; dominio 100,0 %, app 100,0 %, memory 100,0 %, sim 99,0 %, filestore 85,8 %,
  system 80,0 % (`internal/contract` es soporte de tests y no se mide).
  `golangci-lint` estricto: 0 hallazgos; `staticcheck`: limpio.
- **Fuzz Go:** 4 objetivos (`FuzzParseTicketID`, `FuzzDecode`, `FuzzParseTrace`,
  `FuzzParseFaultPlan`), 10 s cada uno en CI.
- **Mutación en Go (gate activo):** gremlins v0.5.1 sobre `internal/domain`, `internal/app`,
  `internal/adapters/filestore` y los archivos propios de `sim`. Umbral declarado en el
  `Makefile`: eficacia >= 85 % por paquete (`GO_MUTATION_MIN`). Medido:

  | Paquete | Eficacia | Detectados | Vivos | No cubiertos |
  |---------|----------|-----------|-------|--------------|
  | `internal/domain` | 100,00 % | 25 | 0 | 2 |
  | `internal/app` | 100,00 % | 10 | 0 | 0 |
  | `internal/adapters/filestore` | 97,14 % | 34 | 1 | 0 |
  | `sim` (checker, modelo KV, recorder, explorador) | 95,83 % | 69 | 3 | 10 |

  **Evidencia de estabilidad:** 5 corridas seguidas del gate completo (más de 4 minutos)
  dieron la misma firma (sha256 de la lista ordenada de mutante y estado) en los cuatro
  paquetes: `08973b87…`, `0011b92d…`, `883f1610…`, `1f457ac1…`
  (`make mutation-go-stability RUNS=5`). El gate también falla cuando debe: con
  `GO_MUTATION_MIN=99` salió con código 1 y nombró a `filestore` y `sim`.
  La causa de la inestabilidad de la ronda 1 era el caché de tests de Go (ver ADR 0002).
  Una tanda anterior de 5 corridas (con timeouts contados aparte) tuvo una corrida distinta,
  que coincidió con un aviso de memoria agotada de la caja; por eso los timeouts se cuentan
  como detecciones.
- **Linealizabilidad (`go/sim`):** búsqueda tipo Wing & Gong / Lowe contra un modelo
  secuencial (`Model`), con modelo KV de referencia. Acepta historias correctas, rechaza
  las plantadas (lectura vieja tras un put completo, valor nuevo y luego viejo, lectura de
  un valor sobrescrito o nunca escrito, lectura previa a la escritura) y nombra la clave
  culpable. Coincide con una búsqueda por fuerza bruta en 3000 historias aleatorias
  (1004 linealizables y 1996 no) y acepta todas las generadas desde una ejecución secuencial.
  Integrado con la simulación: un KV de un servidor con reintentos de clientes y con
  deduplicación durable es linealizable en 300 semillas con pérdida, duplicados, reorden y
  caídas; la variante sin deduplicación es rechazada en 44 de esas 300 (la primera, la
  semilla 5) y la misma semilla reproduce la misma traza.
  **Cota de tamaño:** como mucho 256 operaciones por partición (`ErrTooLarge`) y 2.000.000
  de configuraciones (`Unknown`, nunca un veredicto adivinado). Medido: 256 operaciones
  secuenciales en ~0,1 ms; 16 escrituras totalmente concurrentes más una lectura en ~0,4 s;
  20 agotan el presupuesto (~6 s) y dan `Unknown`.
- **`filestore` con lock y fsync:** `New` toma un `flock` exclusivo sobre `<dir>/.lock`; un
  segundo repositorio, en este u otro proceso, recibe `ErrLocked`. Se prueba con un segundo
  proceso real (el binario de test relanzado con `os/exec`): ve `ErrLocked` mientras el
  primero lo sostiene, abre después de `Close`, y el lock se libera cuando el dueño muere
  sin cerrar (se le hace `kill`). `Create` y `Update` piden `fsync` del directorio y
  devuelven su error si falla. `New` borra los `.tmp-*` de un escritor caído. La suite
  de contrato suma un caso de durabilidad (reabrir y releer) para adapters persistentes.
- **Java:** 92 tests en verde, 0 fallos, 0 omitidos (JUnit 5, jqwik, ArchUnit), sin cambios
  en esta ronda. Error Prone con NullAway como error y `-Werror` compilan sin avisos.
- **PIT (dominio Java):** 31/31 mutantes muertos con el grupo `STRONGER`, 100 %. Umbral
  declarado 85 % (`pit.threshold` en `java/pom.xml`); quitando los tests del dominio el
  puntaje bajó a 74 % y el build falló.
- **Guards:** `scripts/test-guards.sh` ejecuta 38 casos, todos en verde. gitleaks 8.30.1 sobre
  el historial y `guard-pii` sobre los archivos versionados: sin hallazgos.
- **Reglas de arquitectura probadas a propósito (ronda 1):** imports prohibidos en el dominio,
  la app y `sim` de Go los rechazó depguard; en Java los rechazó ArchUnit.

## Qué no funciona o no está

- **El gate de mutación de Go no cubre todo `sim`:** excluye los archivos adaptados de
  cortex9-simtest-harness (scheduler, faults, network, trace, rng, time). Todo `sim` junto
  (con los archivos nuevos) dio, en una corrida de 169 s: 166 muertos, 38 vivos, 30 sin cubrir
  y 9 timeouts, 81,37 % de eficacia sin contar timeouts. La mayoría de los vivos parecen
  equivalentes (contadores de estadísticas, límites) pero no se revisaron uno por uno; no se
  gatearon para no fijar un umbral arbitrario.
- **gremlins tiene límites:** reporta NOT COVERED los mutantes de las expresiones de `case`
  (9 de los 10 de `sim`) y de constantes (`iota + 1` en `sim`, `MaxTTL` en `domain`), y solo muta operadores aritméticos,
  condicionales, incremento y negación. No reemplaza revisar los tests.
- **Mutantes vivos conocidos:** `filestore`: 1, la negación de `err != nil` al abrir el
  directorio en `syncDirectory` (equivalente: no se observa sin interceptar syscalls). `sim`: 3,
  la capacidad de un `make`, y dos comparaciones de orden de eventos sobre entradas idénticas.
- **El lock es consultivo** y solo existe en Linux, macOS y BSD; en otras plataformas `New` no
  bloquea. Un sistema de archivos de red puede no respetar `flock`. Que el `fsync` llegue al
  disco no se puede probar desde un test: se prueba que se pide y que su fallo se informa.
  `EINVAL` en el `fsync` de directorio se tolera. Cobertura de `filestore`: 85,8 %.
- **El adapter Java no tiene lock ni `fsync` de directorio.**
- **La linealizabilidad es exponencial en el peor caso:** historias con decenas de escrituras
  mutuamente concurrentes a una misma clave no se soportan (ver la cota arriba). El modelo
  usa estados `string`, no tipos paramétricos, y no hay parser de historias de texto.
- **PIT excluye `*PropertyTest` y `*ArchitectureTest`** (jqwik y ArchUnit no corren bajo
  PIT), así que el 100 % se mide solo con los tests de ejemplo.
- **El dominio de ejemplo es chico** (31 mutantes Java, 27 Go en `domain`). Un 100 % acá no
  dice nada sobre tu proyecto.
- **`go/sim` no trae el KV de referencia de cortex9-simtest-harness como sistema bajo prueba
  ni la CLI;** el servidor KV de `kvsystem_test.go` es nuevo y vive solo en los tests.
- **Cobertura de Java:** no hay gate de JaCoCo; el control es PIT.
- **`guard-pii` es heurístico:** puede dar falsos positivos y se le escapan datos que no
  sigan sus patrones. No reemplaza una revisión.
- **Los hooks locales se pueden saltar** con `--no-verify`; por eso CI repite el formato de
  commit, la identidad de autor/committer, gitleaks y el grep.
- **El guard de commits y su autotest listan los nombres que prohíben**, así que esas dos
  líneas existen en el repo por necesidad.
- `.gitleaksignore` tiene una entrada: un falso positivo verificado (la cadena
  `ABCDEF0123456789` en una lista de semillas de fuzz, commit `8e35bb0`). Se reescribió la línea
  en el árbol; la entrada cubre solo el historial, que no se reescribe sin el OK de Federico.
- Los hooks exigen `gitleaks` instalado; si falta, el commit falla a propósito. La versión
  8.21 no detecta lo que la 8.30.1 (la de CI) sí.
- El estado del CI en `main` no está garantizado por este README: mirá el badge.

## Cómo reproducirlo

Requisitos: Go 1.24+, golangci-lint v2.15, staticcheck 2026.2, gitleaks 8.30.1 (la versión que fija CI),
gremlins v0.5.1 (`go install github.com/go-gremlins/gremlins/cmd/gremlins@v0.5.1`), JDK 21, Maven 3.9, python3 y make. Los reintentos de descarga de Maven están en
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
make java-verify mutation-java         # Maven verify y PIT (falla debajo de 85 %)
make mutation-go                       # gremlins, falla debajo de GO_MUTATION_MIN (85)
make mutation-go-stability RUNS=3      # repite el gate y exige firmas idénticas
```

Chequear una historia: `sim.Check(sim.KVModel(), history, sim.Options{})` devuelve
`Linearizable`, `NotLinearizable` (con la clave culpable) o `Unknown`; `sim.Recorder` arma la
historia desde una simulación (ver `go/sim/kvsystem_test.go`).

Reproducir un fallo de simulación: `sim.Explore(scenario, desde, cantidad)` devuelve cada
violación con su semilla; `Explore(scenario, semilla, 1)` la repite con la misma traza
(ver `go/sim/explore_test.go`).
