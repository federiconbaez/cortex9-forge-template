#!/usr/bin/env bash
# Valida el formato de mensaje de commit del contrato de trabajo.
# Uso: check-commit-msg.sh <archivo-con-el-mensaje>
# Sale con 0 si cumple y con 1 (explicando por que) si no.
#
# Formato exigido:
#   type(scope): titulo
#   <linea en blanco>
#   [parrafo libre opcional]
#   Cambios:
#   - item (al menos uno)
#   Problemas detectados:
#   - item (al menos uno)
#   Ref: CX9-<n>
#   <linea en blanco>
#   License: Apache-2.0        <- ultima linea no vacia
set -euo pipefail

file="${1:?uso: check-commit-msg.sh <archivo>}"
types='feat|fix|docs|test|refactor|chore|ci|build|perf|style|revert'
fail() { echo "commit-msg: $*" >&2; exit 1; }

# Se ignoran las lineas de comentario que agrega git (# ...).
mapfile -t lines < <(grep -v '^#' "$file" | sed -e 's/[[:space:]]*$//')
# Se quitan lineas en blanco finales.
while [ "${#lines[@]}" -gt 0 ] && [ -z "${lines[${#lines[@]}-1]}" ]; do
  unset 'lines[${#lines[@]}-1]'
done
n="${#lines[@]}"
[ "$n" -ge 8 ] || fail "mensaje demasiado corto: faltan secciones"

# 1) Titulo.
[[ "${lines[0]}" =~ ^($types)\([a-z0-9._/-]+\):\ [^[:space:]].*$ ]] \
  || fail "la primera linea debe ser 'type(scope): titulo' con type en {$types}"
[ "${#lines[0]}" -le 100 ] || fail "el titulo supera 100 caracteres"
[ -z "${lines[1]}" ] || fail "la segunda linea debe estar en blanco"

# 2) Pie: ultima linea License, antes una en blanco, antes Ref.
[ "${lines[n-1]}" = "License: Apache-2.0" ] || fail "la ultima linea debe ser exactamente 'License: Apache-2.0'"
[ -z "${lines[n-2]}" ] || fail "debe haber una linea en blanco antes de 'License: Apache-2.0'"
[[ "${lines[n-3]}" =~ ^Ref:\ CX9-[0-9]+$ ]] || fail "la linea previa al blanco debe ser 'Ref: CX9-<n>'"

# 3) Secciones en orden: Cambios: < Problemas detectados: < Ref.
idx_c=-1; idx_p=-1
for i in "${!lines[@]}"; do
  [ "$i" -ge 2 ] || continue
  if [ "${lines[i]}" = "Cambios:" ] && [ "$idx_c" -lt 0 ]; then idx_c=$i; fi
  if [ "${lines[i]}" = "Problemas detectados:" ] && [ "$idx_p" -lt 0 ]; then idx_p=$i; fi
done
[ "$idx_c" -ge 0 ] || fail "falta la seccion 'Cambios:'"
[ "$idx_p" -ge 0 ] || fail "falta la seccion 'Problemas detectados:'"
[ "$idx_c" -lt "$idx_p" ] || fail "'Cambios:' debe ir antes que 'Problemas detectados:'"
[ "$idx_p" -lt $((n-3)) ] || fail "'Problemas detectados:' debe ir antes de 'Ref:'"

has_bullet() { # desde, hasta (exclusivo)
  local k
  for ((k = $1 + 1; k < $2; k++)); do
    [[ "${lines[k]}" =~ ^-\ [^[:space:]] ]] && return 0
  done
  return 1
}
has_bullet "$idx_c" "$idx_p" || fail "'Cambios:' necesita al menos un item '- ...'"
has_bullet "$idx_p" $((n-3)) || fail "'Problemas detectados:' necesita al menos un item '- ...'"

# 4) Mencion de IA y trailers (todo el mensaje).
body="$(printf '%s\n' "${lines[@]}")"
if grep -Eiq '(claude|anthropic|chatgpt|openai|gpt-?[0-9]|copilot|gemini|grok|cursor agent|language model|llm|ai[- ]generated|ai[- ]assisted|generated (by|with)|made with)' <<<"$body" \
   || grep -Eq '(^|[^[:alnum:]])(AI|IA)([^[:alnum:]]|$)' <<<"$body"; then
  fail "el mensaje menciona IA/herramientas generativas, no esta permitido"
fi
if grep -Eiq '^(co-authored-by|signed-off-by|generated-by|reviewed-by|acked-by|tested-by|reported-by|suggested-by|helped-by|change-id|made-with)[[:space:]]*:' <<<"$body"; then
  fail "no se permiten trailers (Co-authored-by, Signed-off-by, ...)"
fi
exit 0
