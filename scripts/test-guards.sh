#!/usr/bin/env bash
# Autotest de los guards: comprueba que aceptan lo correcto y rechazan lo incorrecto.
# Los valores "sensibles" de prueba se arman en tiempo de ejecucion para que el
# repo no contenga nada que dispare gitleaks ni guard-pii.
set -uo pipefail
cd "$(git rev-parse --show-toplevel)"
tmp="$(mktemp -d)"; trap 'rm -rf "$tmp"' EXIT
pass=0; fail=0
ok()  { pass=$((pass + 1)); }
bad() { fail=$((fail + 1)); echo "FALLO: $1" >&2; }

msg() { # arma un mensaje valido; los argumentos reemplazan partes
  local title="${1:-feat(core): agrega algo}" cambios="${2:-- cambio uno}" prob="${3:-- problema uno}" \
        ref="${4:-Ref: CX9-6209}" lic="${5:-License: Apache-2.0}"
  printf '%s\n\nCuerpo libre.\n\nCambios:\n%s\n\nProblemas detectados:\n%s\n\n%s\n\n%s\n' \
    "$title" "$cambios" "$prob" "$ref" "$lic"
}
expect_commit() { # esperado(0|1) descripcion mensaje
  printf '%s' "$3" > "$tmp/m"
  scripts/check-commit-msg.sh "$tmp/m" >/dev/null 2>&1; local rc=$?
  { [ "$rc" -eq "$1" ] && ok; } || bad "commit-msg '$2' devolvio $rc, esperado $1"
}

expect_commit 0 "mensaje valido" "$(msg)"
expect_commit 0 "scope con punto y barra" "$(msg 'fix(go/sim): corrige el reloj')"
expect_commit 0 "ref con muchos digitos" "$(msg '' '' '' 'Ref: CX9-123456')"
expect_commit 1 "tipo invalido" "$(msg 'feature(core): algo')"
expect_commit 1 "sin scope" "$(msg 'feat: algo')"
expect_commit 1 "sin espacio tras dos puntos" "$(msg 'feat(core):algo')"
expect_commit 1 "scope en mayuscula" "$(msg 'feat(Core): algo')"
expect_commit 1 "Ref mal formada" "$(msg '' '' '' 'Ref: CX9-')"
expect_commit 1 "Ref con otro prefijo" "$(msg '' '' '' 'Ref: ABC-12')"
expect_commit 1 "licencia distinta" "$(msg '' '' '' '' 'License: MIT')"
expect_commit 1 "Cambios sin items" "$(msg '' 'sin guion')"
expect_commit 1 "Problemas sin items" "$(msg '' '' 'sin guion')"
expect_commit 1 "secciones invertidas" "$(printf 'feat(core): algo\n\nProblemas detectados:\n- a\n\nCambios:\n- b\n\nRef: CX9-1\n\nLicense: Apache-2.0\n')"
expect_commit 1 "falta Problemas detectados" "$(printf 'feat(core): algo\n\nCuerpo.\n\nCambios:\n- a\n- b\n- c\n\nRef: CX9-1\n\nLicense: Apache-2.0\n')"
expect_commit 1 "sin linea en blanco antes de License" "$(printf 'feat(core): algo\n\nCuerpo.\n\nCambios:\n- a\n\nProblemas detectados:\n- b\n\nRef: CX9-1\nLicense: Apache-2.0\n')"
expect_commit 1 "segunda linea sin blanco" "$(printf 'feat(core): algo\nCuerpo.\nCambios:\n- a\n\nProblemas detectados:\n- b\n\nRef: CX9-1\n\nLicense: Apache-2.0\n')"
expect_commit 1 "trailer Co-authored-by tras License" "$(msg)
Co-authored-by: Alguien <a@b.c>"
expect_commit 1 "trailer Signed-off-by en el cuerpo" "$(msg '' '- ok
Signed-off-by: X Y <x@y.z>')"
expect_commit 1 "mencion de IA (siglas)" "$(msg '' '- escrito con AI')"
expect_commit 1 "mencion de modelo" "$(msg '' '- generado por ChatGPT')"
expect_commit 1 "mencion en el titulo" "$(msg 'feat(core): integra Copilot')"
expect_commit 1 "mensaje vacio" ""
expect_commit 1 "titulo demasiado largo" "$(msg "feat(core): $(printf 'x%.0s' $(seq 1 100))")"
# El texto 'maintain' o 'said' no debe confundirse con una sigla de IA.
expect_commit 0 "palabras que contienen 'ai'" "$(msg '' '- maintain paid said')"

# --- guard-pii ---
pii_case() { # esperado descripcion contenido
  printf '%s\n' "$3" > "$tmp/f.txt"
  scripts/guard-pii.sh --paths "$tmp/f.txt" >/dev/null 2>&1; local rc=$?
  { [ "$rc" -eq "$1" ] && ok; } || bad "guard-pii '$2' devolvio $rc, esperado $1"
}
at='@'
pii_case 1 "email personal" "contacto: persona${at}empresa.com.ar"
pii_case 0 "email noreply" "autor: 1234+user${at}users.noreply.github.com"
pii_case 0 "email de ejemplo" "contacto: nombre${at}example.com"
pii_case 1 "telefono con prefijo pais" "tel: +54 9 11 5555 1234"
pii_case 1 "telefono con 00 de pais" "tel: 0054 9 11 5555 1234"
pii_case 1 "telefono local de Buenos Aires" "llamar al 011 5555 1234"
pii_case 0 "id largo de ceros no es telefono" "id 00000000000000aa y 0000000000000000"
pii_case 1 "CUIT" "cuit 20-12345678-9"
pii_case 1 "CBU" "cbu $(printf '1%.0s' $(seq 1 22))"
pii_case 1 "tarjeta" "tarjeta 4111 1111 1111 1111"
pii_case 1 "ruta home" "ruta /home/usuario/proyecto/x"
pii_case 0 "texto inocuo" "Ref: CX9-6209, version 1.2.3, sha 0123456789abcdef0123456789abcdef01234567"

# --- gitleaks con la config del repo ---
if command -v gitleaks >/dev/null 2>&1; then
  mkdir "$tmp/leak"
  printf 'password = "%s"\n' "$(printf 'aZ9%.0s' $(seq 1 6))" > "$tmp/leak/cfg.txt"
  gitleaks dir "$tmp/leak" --no-banner -c .gitleaks.toml >/dev/null 2>&1; rc=$?
  { [ "$rc" -ne 0 ] && ok; } || bad "gitleaks no detecto un secreto literal"
  mkdir "$tmp/clean"; echo 'password = os.Getenv("DB_PASSWORD")' > "$tmp/clean/cfg.txt"
  gitleaks dir "$tmp/clean" --no-banner -c .gitleaks.toml >/dev/null 2>&1; rc=$?
  { [ "$rc" -eq 0 ] && ok; } || bad "gitleaks dio falso positivo en lectura de entorno"
else
  bad "gitleaks no esta instalado"
fi

echo "guards: $pass casos ok, $fail fallos"
[ "$fail" -eq 0 ]
