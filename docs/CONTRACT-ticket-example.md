# CONTRACT — tickets (ejemplo de la plantilla)

Ref: CX9-6209 · Licencia: Apache-2.0 · Go 1.24+ y Java 21

Ejemplo trabajado de [CONTRACT.md](../CONTRACT.md). Los dos módulos (`go/` y
`java/`) implementan este mismo contrato.

## 1. Propósito

Emitir tickets con vencimiento y canjearlos exactamente una vez. Es un ejemplo
mínimo para mostrar la arquitectura hexagonal y los gates, no un producto.

## 2. Alcance

- Emitir un ticket para un titular con un TTL entre 1 segundo y 30 días.
- Canjear un ticket por su id.
- Leer un ticket por su id.
- Persistir en memoria (fake) y en archivos (adapter real, un archivo por ticket).

## 3. No-objetivos

- Sin concurrencia entre procesos: el adapter de archivos admite un solo proceso a la vez y lo hace cumplir con un lock (ver I8), no lo coordina.
- Sin borrado ni listado de tickets.
- Sin autenticación ni autorización del titular.
- Sin zonas horarias: el tiempo son segundos desde la época Unix.

## 4. Invariantes

- **I1 Un solo canje:** un ticket canjeado no se puede canjear de nuevo, ni siquiera si venció después.
- **I2 Vencimiento exclusivo:** un ticket es canjeable solo mientras `ahora < expira`; en `ahora == expira` ya venció.
- **I3 Inmutabilidad:** canjear devuelve un valor nuevo; el original no cambia.
- **I4 Ids seguros:** un id son exactamente 16 dígitos hexadecimales en minúscula; nada más llega a un path.
- **I5 Dominio puro:** el dominio no lee reloj, azar ni disco; todo entra por puertos.
- **I6 Adapters equivalentes:** fake y adapter real devuelven los mismos resultados y los mismos errores para la misma secuencia.
- **I7 Sin confiar en disco:** un archivo corrupto o editado a mano se informa como corrupto; nunca produce un ticket inválido.
- **I8 Un solo dueño del directorio:** mientras un repositorio de archivos está abierto, ningún otro (en este proceso u otro) puede abrir el mismo directorio: recibe `ErrLocked`. El lock lo libera `Close` o, si el proceso muere, el kernel. Es un lock consultivo: no protege contra procesos ajenos que escriban en el directorio.
- **I9 Durabilidad de lo confirmado:** un `Create` o `Update` que devuelve nil ya hizo `fsync` del archivo y del directorio. Si el `fsync` del directorio falla, el error se devuelve aunque el archivo ya esté en su lugar: el llamador no puede asumir durabilidad.

## 5. Errores

| Error (Go / Java) | Cuándo ocurre | Qué hace quien llama |
|-------------------|---------------|----------------------|
| `ErrInvalidOwner` / `INVALID_OWNER` | titular vacío, de más de 64 caracteres, con espacios en los bordes o con caracteres de control | corregir la entrada |
| `ErrInvalidTTL` / `INVALID_TTL` | TTL fuera de 1..2.592.000 | corregir la entrada |
| `ErrInvalidID` / `INVALID_ID` | id mal formado | corregir la entrada |
| `ErrNotFound` / `NOT_FOUND` | el id no existe | tratar como inexistente |
| `ErrDuplicateID` / `DUPLICATE_ID` | colisión de id tras 3 intentos al emitir | reintentar más tarde; indica un RNG defectuoso |
| `ErrExpired` / `EXPIRED` | canje en o después de `expira` | emitir uno nuevo |
| `ErrAlreadyRedeemed` / `ALREADY_REDEEMED` | segundo canje | no reintentar |
| `ErrLocked` (solo Go) | el directorio ya lo tiene abierto otro repositorio de archivos | cerrar al otro dueño o esperar; no es reintentable en bucle cerrado |
| `ErrClosed` (solo Go) | operación sobre un repositorio de archivos ya cerrado | abrir de nuevo |
| `ErrCorrupt` / `CorruptTicketException` | archivo ilegible como ticket (solo adapter de archivos) | intervención humana |

Errores de E/S del disco se propagan sin reinterpretar (`error` envuelto en Go,
`UncheckedIOException` en Java) y no se reintentan.

## 6. Puertos

| Puerto | Firma | Garantías | Adapters |
|--------|-------|-----------|----------|
| `Clock` | `Now() Instant` / `nowEpochSecond()` | segundos desde la época | `ManualClock` (fake), `system.Clock` / `SystemClock` |
| `Rand` | `Uint64()` / `nextLong()` | cualquier valor de 64 bits | `SeqRand`, `SplitMix` (fakes), `crypto/rand` / `SecureRandom` |
| `TicketRepository` | `Create`, `Get`, `Update` | `Create` falla con duplicado sin pisar el original; `Update` falla si no existe; ids inválidos se rechazan antes de tocar el almacenamiento | memoria (fake), archivos (real) |

La suite compartida está en `go/internal/contract` y en
`java/src/test/.../adapter/TicketRepositoryContract.java`.

## 7. Criterios de aceptación

- [x] **A1** I1 e I2 — `TestRedeemRules`, `TestRedeemExactlyOnceProperty` (Go); `TicketTest`, `TicketPropertyTest` (Java)
- [x] **A2** I4 — `TestParseTicketID`, `FuzzParseTicketID` (Go); `TicketIdTest` (Java)
- [x] **A3** I5 — depguard `domain-pure` (Go, `golangci-lint run`); `ArchitectureTest` (Java)
- [x] **A4** I6 — suites de contrato contra fake y real; `TestServiceBehavesTheSameOnFakeAndFileStore` (Go); `ServiceEquivalencePropertyTest` (Java)
- [x] **A5** I7 — `TestCorruptFilesAreReportedNotTrusted`, `FuzzDecode` (Go); `FileTicketRepositoryTest` (Java)
- [x] **A6** I8 — `TestSecondRepoInTheSameProcessIsLocked`, `TestAnotherProcessSeesErrLockedWhileHeldAndOpensAfterRelease`, `TestLockHeldByAnotherProcessBlocksUsAndDiesWithIt` (Go; el segundo proceso es el binario de test relanzado con `os/exec`). El adapter Java no tiene lock todavía.
- [x] **A7** I9 — `TestDirectoryIsSyncedAfterCreateAndUpdateButNotAfterFailures`, `TestDirectorySyncFailureIsReported` (Go). Que el `fsync` llegue al disco no se puede probar desde un test; se prueba que se pide y que su fallo se informa.
- [x] **A8** el dominio Java mantiene un puntaje de mutación PIT >= 85 % — `make mutation`

## 8. Límites conocidos y riesgos

- El lock es consultivo (`flock`) y solo existe en Linux, macOS y BSD; en otras plataformas `New` no bloquea. Un sistema de archivos de red puede no respetar `flock`.
- Si el `fsync` de directorio devuelve `EINVAL` (algunos sistemas de archivos) se tolera en silencio.
- El adapter Java no tiene lock ni `fsync` de directorio.
- PIT mide solo el dominio de Java; la mutación de Go la mide gremlins sobre cuatro paquetes (ver README).
