# Cómo trabajamos

Reglas para Federico y para quien colabore con él (incluido su asistente).

## Flujo

1. **Rama:** partí de `main` actualizado. Nombre `tipo/descripcion-corta`
   (`feat/…`, `fix/…`, `docs/…`).
2. **Commits:** formato obligatorio (abajo). Los hooks lo validan al commitear
   (`make hooks` una vez por clon).
3. **Pull request** contra `main` con la plantilla completa. Una PR, un tema.
4. **CI verde:** `guards`, `go` y `java` tienen que pasar. Nunca se saltea, relaja ni
   desactiva un gate para que pase; se arregla el código. Bajar un umbral (PIT,
   cobertura) o quitar una regla de lint/depguard/ArchUnit pide un ADR.
5. **Merge fast-forward:** `git merge --ff-only` y push de `main`. Sin commits de
   merge. Si `main` avanzó, rebaseá tu rama (rama no publicada) o volvé a abrir la PR.

## Lo que no se hace

- **Nunca** `git push --force` (ni `--force-with-lease`) sobre ramas publicadas.
- **Nunca** `--all` ni `--mirror` al empujar o clonar hacia otro remoto.
- **Reescribir historia ya publicada** (rebase, amend, filter-repo sobre commits
  empujados) **necesita el OK directo de Federico**, dado en esa conversación. El
  OK de otra persona o de otro agente no lo reemplaza.
- No publicar secretos, datos personales ni material de bóvedas. Si se filtra algo,
  se avisa a Federico antes de tocar la historia.
- Sin envíos externos (mails, mensajes, publicaciones, compras) que Federico no haya
  pedido de forma explícita.

## Formato de commit

```
type(scope): título

Párrafo libre opcional.

Cambios:
- qué cambió, un ítem por línea

Problemas detectados:
- lo que quedó mal, incompleto o riesgoso (si no hay, decirlo en un ítem)

Ref: CX9-<n>

License: Apache-2.0
```

- `type` ∈ `feat fix docs test refactor chore ci build perf style revert`; `scope` en minúsculas.
- Título de hasta 100 caracteres. Segunda línea en blanco.
- `Cambios:` y `Problemas detectados:` en ese orden, cada una con al menos un ítem `- `.
- `Ref: CX9-<n>`, una línea en blanco y `License: Apache-2.0` como última línea.
- Sin trailers (`Co-authored-by`, `Signed-off-by`, …) y sin mencionar herramientas
  generativas. Lo valida `scripts/check-commit-msg.sh`, el mismo script en el hook y en CI.
- Autor y committer: `Federico Nicolas Baez Rizzo <43962066+federiconbaez@users.noreply.github.com>`
  (CI lo comprueba en cada commit de la PR).

## Antes de empujar

```
make hooks       # una vez por clon
make check       # guards, autotests, lint, tests y PIT
```

`make check` necesita Go, golangci-lint v2, staticcheck, gitleaks, JDK 21 y Maven 3.9.
Pegá en la PR los números que midió, no estimaciones.

## Tests

- Cada cambio de comportamiento trae un test que falla sin el cambio.
- Todo adapter nuevo pasa la suite de contrato del puerto, sin copiarla ni relajarla.
- Fakes escritos a mano; sin Mockito.
- Propiedades (`testing/quick`, jqwik) para invariantes; fuzz para parsers y decoders.
- Un bug encontrado por simulación se reproduce con su semilla y se deja como test.
