# ADR 0002 — Checker de linealizabilidad, mutación determinista en Go y lock del adapter de archivos

- Estado: aceptado
- Fecha: 2026-11-28
- Ref: CX9-6209

## Contexto

La ronda 1 dejó tres deudas anotadas en el README: `go/sim` no podía decidir si
un sistema era correcto (solo contar fallos de invariantes ad hoc), Go no tenía
gate de mutación porque gremlins daba resultados distintos con el mismo comando,
y el adapter de archivos solo prometía "un proceso escritor" sin hacerlo cumplir
ni hacer `fsync` del directorio.

## Decisión

### 1. Checker de linealizabilidad en `go/sim`

- Búsqueda tipo Wing & Gong / Lowe (la que popularizó Porcupine): recorre los
  eventos call/return en orden de tiempo real, intenta linealizar cada llamada
  contra un `Model` secuencial, saca (lift) las operaciones linealizadas y retrocede
  al trabarse; un caché de (conjunto linealizado, estado) evita revisitar.
- El modelo es una interfaz de datos (`Init`, `Step`, `Partition`) con estados
  canónicos en `string`, no genéricos: alcanza para el ejemplo y mantiene el caché simple.
  La localidad de la linealizabilidad permite chequear cada partición (clave) por separado.
- Modelo de referencia `KVModel`: registros por clave, `get` devuelve el último `put`
  o `-`. Un `put` pendiente puede o no haber tenido efecto; un `get` pendiente no restringe.
- `Recorder` arma la historia desde la simulación; el primer reply fija el return.
- **Cota de tamaño documentada y aplicada:** como mucho 256 operaciones por partición
  (`ErrTooLarge` si se supera) y 2.000.000 de configuraciones exploradas (`Unknown` si
  se agota; nunca se adivina). Medido: 256 operaciones secuenciales ≈ 0,1 ms; 16
  escrituras totalmente concurrentes más una lectura ≈ 0,4 s (245.792 configuraciones);
  20 agotan el presupuesto (≈ 6 s) y dan `Unknown`.
- Se descartó portar el checker de cortex9-simtest-harness tal cual (modelo KV fijo)
  y se descartó un checker genérico con tipos paramétricos (más superficie sin necesidad).

### 2. Mutación en Go: gremlins pinneado y determinista

La causa de la inestabilidad de la ronda 1 era **el caché de tests de Go**: con
`go test` cacheado gremlins recibía un perfil de cobertura vacío o parcial y analizaba
3 mutantes en vez de 27 (y a veces 0). Con `GOFLAGS=-count=1` el mismo comando da
siempre el mismo resultado. La configuración queda en `scripts/mutation-go.sh`:

- gremlins fijado en v0.5.1 y verificado contra el binario;
- `GOFLAGS=-count=1`, `--workers 1`, `--timeout-coefficient 5`;
- lista fija: `internal/domain`, `internal/app`, `internal/adapters/filestore` y, en
  `sim`, solo los archivos escritos para esta plantilla (checker, modelo KV, recorder,
  explorador; el resto es código adaptado de otro repo);
- eficacia = detectados / (detectados + vivos), con detectados = muertos + timeouts.
  Un timeout (bucle infinito bajo el mutante) es una detección y contarlo así elimina el
  único estado que depende del tiempo: en una corrida que coincidió con un aviso de
  memoria agotada de la caja, un mutante por paquete (tres en total) pasó de KILLED a
  TIMED OUT y cambió el conteo de gremlins; las otras cuatro corridas de esa tanda dieron
  lo mismo entre sí;
- umbral declarado en el `Makefile` (`GO_MUTATION_MIN`, 85) y usado por el CI.

El gate solo se activó después de repetir la corrida y comparar firmas idénticas
(`scripts/mutation-go-stability.sh`); los números están en el README.

Limitaciones conocidas de gremlins v0.5.1: reporta como NOT COVERED los mutantes en
expresiones de `case` de un `switch` y en constantes (el perfil de cobertura de Go no
cuenta esas líneas como sentencias) y no muta nada de lo que no sean operadores aritméticos,
condicionales, incremento y negación.

### 3. Lock consultivo y `fsync` de directorio en `filestore`

- `New` toma `flock` exclusivo y no bloqueante sobre `<dir>/.lock` y lo mantiene hasta
  `Close`; un segundo repositorio en este u otro proceso recibe `ErrLocked`. El kernel
  lo libera si el proceso muere. En plataformas sin `flock` no bloquea (constante
  `lockSupported`).
- Con el lock tomado, `New` borra los `.tmp-*` que dejó un escritor caído: antes no
  se podía saber si eran de otro escritor vivo.
- `Create` y `Update` hacen `fsync` del directorio tras el hard link o el rename. Si
  falla, el error se devuelve aunque el archivo ya esté en su lugar. `EINVAL` (sistemas de
  archivos que no sincronizan directorios) se tolera.
- La suite de contrato compartida suma un caso de durabilidad (reabrir y releer)
  que corren los adapters persistentes.
- Prueba con dos procesos: el binario de test se relanza con `os/exec` (patrón de
  cortex9-double-entry-ledger), una vez para intentar abrir y otra para sostener el lock
  mientras el padre lo intenta y luego lo mata.

## Alternativas descartadas

- **go-mutesting:** no se probó; gremlins quedó estable con la configuración de arriba y
  cambiar de herramienta no resolvía nada que no estuviera ya resuelto.
- **Lock por archivo de PID:** se queda huérfano si el proceso muere; `flock` no.
- **Lock bloqueante con espera:** esconde errores de despliegue; falla rápido es más honesto.

## Consecuencias

- (+) `sim` puede decidir corrección y reproducir un bug de un sistema con su semilla.
- (+) Go tiene un gate de mutación que se midió repetible antes de activarse.
- (+) El adapter de archivos hace cumplir y prueba su regla de un solo dueño.
- (−) La búsqueda es exponencial en el peor caso; la cota evita colgarse pero limita el uso.
- (−) El gate de mutación suma alrededor de un minuto al CI de Go.
- (−) El lock es consultivo y no existe en todas las plataformas ni en todos los sistemas de archivos.
- (−) El adapter Java sigue sin lock ni `fsync` de directorio.

## Cómo se verifica

`make mutation-go` (gate), `make mutation-go-stability RUNS=3` (estabilidad),
`go test ./sim ./internal/adapters/filestore` y el workflow `ci`.
