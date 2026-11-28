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

- Sin concurrencia entre procesos: el adapter de archivos admite un solo proceso escritor.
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
- [x] **A6** el dominio Java mantiene un puntaje de mutación PIT >= 85 % — `make mutation`

## 8. Límites conocidos y riesgos

- El adapter de archivos no hace `fsync` del directorio tras renombrar: ante un corte de energía puede perderse el último cambio, aunque no queda un archivo a medias.
- Sin pruebas de concurrencia entre procesos.
- PIT mide solo el dominio de Java; Go no tiene gate de mutación (ver README).
