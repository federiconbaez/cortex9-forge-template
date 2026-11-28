## Que cambia y por que

<!-- Una o dos frases. Enlazar el CONTRACT.md o el ADR si aplica. -->

Ref: CX9-

## Checklist

- [ ] Rama propia, PR contra `main`, sin force-push; el merge sera fast-forward
- [ ] Los commits siguen el formato `type(scope): titulo` / `Cambios:` / `Problemas detectados:` / `Ref: CX9-n` / `License: Apache-2.0`
- [ ] Sin menciones de herramientas generativas ni trailers en commits, codigo ni docs
- [ ] `gitleaks` y `scripts/guard-pii.sh` limpios en local
- [ ] `make check` verde en local (Go y Java)
- [ ] Tests nuevos o ajustados para cada cambio de comportamiento
- [ ] `CONTRACT.md` actualizado si cambian invariantes, errores, puertos o criterios de aceptacion
- [ ] ADR nuevo si la decision es dificil de revertir
- [ ] Ningun gate se salto, relajo ni se desactivo (lint, PIT, cobertura, ArchUnit, depguard)
- [ ] No se reescribio historia publicada (hacerlo exige el OK directo de Federico)

## Como se verifico

<!-- Comandos y numeros medidos. No inventar numeros. -->

## Riesgos y pendientes

<!-- Lo que no cubre este cambio. -->
