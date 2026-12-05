#!/usr/bin/env bash
set -Eeuo pipefail

RAIZ_REPO="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
TMP="$(mktemp -d)"
TMP="$(cd "$TMP" && pwd -P)"
trap 'echo "E2E FALHOU (linha $LINENO)" >&2' ERR
trap 'chmod -R u+w "$TMP" 2>/dev/null; rm -rf "$TMP"' EXIT

falhar() {
  echo "E2E FALHOU: $*" >&2
  exit 1
}

igual() {
  [ "$2" = "$3" ] || falhar "$1: esperado '$3', veio '$2'"
}

existe() {
  [ -e "$1" ] || falhar "não existe: $1"
}

nao_existe() {
  [ ! -e "$1" ] || falhar "não devia existir: $1"
}

for ferramenta in jq git go; do
  command -v "$ferramenta" >/dev/null 2>&1 || falhar "comando necessário não encontrado: $ferramenta"
done

mkdir -p "$TMP/bin"
(cd "$RAIZ_REPO" && go build -o "$TMP/bin/curador" ./cmd/curador)

export HOME="$TMP/home"
export CLAUDE_CONFIG_DIR="$HOME/.claude"
unset CURADOR_ATIVO CLAUDE_CODE_PROJECT_DIR_NAME CLAUDE_PLUGIN_DATA
mkdir -p "$HOME"

CURADOR="$TMP/bin/curador"
DATA="$TMP/data"
PROJ="$TMP/proj-a"

curador() {
  "$CURADOR" --data "$DATA" --cwd "$PROJ" "$@"
}

mkdir -p "$PROJ"
git -C "$PROJ" init -q
REPO="$(printf '%s' "$PROJ" | sed 's/[^A-Za-z0-9]/-/g')"
MEMORIA="$CLAUDE_CONFIG_DIR/projects/$REPO/memory"
mkdir -p "$MEMORIA"
cp "$RAIZ_REPO"/testdata/autoMemory/formatoA/memory/* "$MEMORIA/"
cp "$RAIZ_REPO/testdata/e2e/rascunho-descartavel.md" "$MEMORIA/"
printf -- '- [Rascunho](rascunho-descartavel.md) — anotação solta\n' >>"$MEMORIA/MEMORY.md"

INICIAL="$TMP/inicial"
mkdir -p "$INICIAL"
cp -R "$HOME" "$INICIAL/home"
cp -R "$PROJ" "$INICIAL/proj-a"

ENTRADA="{\"cwd\":\"$PROJ\",\"transcript_path\":\"$MEMORIA/../sessao.jsonl\"}"

printf '%s' "$ENTRADA" | curador hook session-end
igual "fila após session-end" "$(curador fila | jq -r '.itens | map(.repo) | join(",")')" "$REPO"

SAIDA="$(printf '%s' "$ENTRADA" | curador hook session-start)"
case "$SAIDA" in
  *"memórias novas"*) ;;
  *) falhar "session-start não avisou: $SAIDA" ;;
esac
igual "hookEventName" "$(printf '%s' "$SAIDA" | jq -r '.hookSpecificOutput.hookEventName')" "SessionStart"

igual "pendentes" "$(curador pendentes | jq '.memorias | length')" "4"

PLANO="$TMP/plano.json"
sed -e "s|@REPO@|$REPO|g" -e "s|@MEMORIA@|$MEMORIA|g" -e "s|@RAIZ@|$PROJ|g" \
  "$RAIZ_REPO/testdata/e2e/plano.json" >"$PLANO"
jq empty "$PLANO"

curador aplicar --plano "$PLANO" >"$TMP/aplicar.json"
igual "decisões aplicadas" "$(jq '.aplicadas | length' "$TMP/aplicar.json")" "4"
igual "erros do aplicar" "$(jq '.erros | length' "$TMP/aplicar.json")" "0"

REGRA_PARTE="$PROJ/.claude/rules/pessoal/sqlc-generate.md"
REGRA_GLOBAL="$CLAUDE_CONFIG_DIR/rules/memsift-global-perfil-respostas.md"
existe "$REGRA_PARTE"
existe "$REGRA_GLOBAL"
grep -q 'queries/\*\*/\*.sql' "$REGRA_PARTE" || falhar "paths ausentes em $REGRA_PARTE"
if grep -q '^paths:' "$REGRA_GLOBAL"; then falhar "regra global não pode ter paths"; fi
nao_existe "$MEMORIA/sqlc-generate.md"
nao_existe "$MEMORIA/perfil-usuario.md"
nao_existe "$MEMORIA/rascunho-descartavel.md"
existe "$MEMORIA/testes-integracao.md"
grep -q 'Postgres real' "$MEMORIA/testes-integracao.md" || falhar "corpo de testes-integracao não foi reescrito"
grep -q '^name: testes-integracao' "$MEMORIA/testes-integracao.md" || falhar "frontmatter de testes-integracao não foi preservado"

EXCLUDE="$(git -C "$PROJ" rev-parse --path-format=absolute --git-path info/exclude)"
grep -qxF '/.claude/rules/pessoal/' "$EXCLUDE" || falhar "info/exclude sem a regra pessoal"
igual "git status" "$(git -C "$PROJ" status --porcelain)" ""

INDICE="$MEMORIA/MEMORY.md"
igual "linhas do índice" "$(grep -c . "$INDICE")" "1"
grep -q 'testes-integracao.md' "$INDICE" || falhar "índice perdeu a linha de testes-integracao"

igual "pendentes após aplicar" "$(curador pendentes | jq '.memorias | length')" "0"
igual "fila após aplicar" "$(curador fila | jq '.itens | length')" "0"
igual "session-start silencioso" "$(printf '%s' "$ENTRADA" | curador hook session-start)" ""

curador escopos >"$TMP/escopos.json"
igual "escopos parte_repositorio" "$(jq '.parte_repositorio | length' "$TMP/escopos.json")" "1"
igual "escopos global" "$(jq '.global | length' "$TMP/escopos.json")" "1"
igual "escopos decisões recentes" "$(jq '.decisoes_recentes | length' "$TMP/escopos.json")" "4"

for id in $(jq -r '.aplicadas[].id' "$TMP/aplicar.json"); do
  curador desfazer "$id" >/dev/null
done

nao_existe "$REGRA_PARTE"
nao_existe "$REGRA_GLOBAL"
existe "$MEMORIA/sqlc-generate.md"
existe "$MEMORIA/perfil-usuario.md"
existe "$MEMORIA/rascunho-descartavel.md"

rm -rf "$HOME/.claude/rules" "$PROJ/.claude"
igual "índice após desfazer" "$(sort "$INDICE")" "$(sort "$INICIAL/home/.claude/projects/$REPO/memory/MEMORY.md")"
diff -r -x exclude -x MEMORY.md "$INICIAL/home" "$HOME" >/dev/null || {
  diff -r -x exclude -x MEMORY.md "$INICIAL/home" "$HOME" || true
  falhar "home diferente da inicial após desfazer"
}
diff -r -x exclude "$INICIAL/proj-a" "$PROJ" >/dev/null || {
  diff -r -x exclude "$INICIAL/proj-a" "$PROJ" || true
  falhar "repositório diferente do inicial após desfazer"
}

DATA_ATIVO="$TMP/data-ativo"
printf '%s' "$ENTRADA" | CURADOR_ATIVO=1 "$CURADOR" --data "$DATA_ATIVO" hook session-end
nao_existe "$DATA_ATIVO"

echo "E2E OK"
