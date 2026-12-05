#!/usr/bin/env bash
set -euo pipefail

REPO="ynfialho/memsift"
TMP_DIR=""

erro() {
	printf 'memsift: %s\n' "$*" >&2
	exit 1
}

info() {
	printf 'memsift: %s\n' "$*"
}

precisa() {
	command -v "$1" >/dev/null 2>&1 || erro "comando necessário não encontrado: $1"
}

detectar_os() {
	case "$(uname -s)" in
	Darwin) echo darwin ;;
	Linux) echo linux ;;
	*) erro "sistema não suportado: $(uname -s) (no Windows, use install.ps1)" ;;
	esac
}

detectar_arch() {
	case "$(uname -m)" in
	x86_64 | amd64) echo amd64 ;;
	arm64 | aarch64) echo arm64 ;;
	*) erro "arquitetura não suportada: $(uname -m)" ;;
	esac
}

ultima_versao() {
	local tag
	tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
		sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)" ||
		erro "não consegui descobrir a última versão; defina MEMSIFT_VERSION"
	[ -n "$tag" ] || erro "não consegui descobrir a última versão; defina MEMSIFT_VERSION"
	echo "$tag"
}

sha256_de() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | awk '{print $1}'
	else
		shasum -a 256 "$1" | awk '{print $1}'
	fi
}

instalar_plugin() {
	local lista
	lista="$(claude plugin marketplace list 2>/dev/null || true)"
	grep -q 'memsift' <<<"$lista" ||
		claude plugin marketplace add "$REPO" || return 1
	claude plugin marketplace update memsift >/dev/null 2>&1 || true
	claude plugin install memsift@memsift --scope user -y
}

comandos_plugin() {
	printf '    claude plugin marketplace add %s\n' "$REPO"
	printf '    claude plugin install memsift@memsift --scope user -y\n'
}

no_path() {
	case ":${PATH}:" in
	*":$1:"*) return 0 ;;
	*) return 1 ;;
	esac
}

main() {
	precisa curl
	precisa tar
	precisa awk
	if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
		erro "comando necessário não encontrado: sha256sum ou shasum"
	fi

	local os arch tag versao base arquivo esperado obtido bin_dir
	os="$(detectar_os)"
	arch="$(detectar_arch)"

	tag="${MEMSIFT_VERSION:-}"
	if [ -z "$tag" ]; then
		tag="$(ultima_versao)"
	fi
	versao="${tag#v}"
	tag="v${versao}"

	base="${MEMSIFT_BASE_URL:-https://github.com/${REPO}/releases/download/${tag}}"
	base="${base%/}"
	arquivo="curador_${versao}_${os}_${arch}.tar.gz"

	TMP_DIR="$(mktemp -d)"
	trap 'rm -rf "$TMP_DIR"' EXIT
	local tmp="$TMP_DIR"

	info "baixando ${arquivo} (${tag})"
	curl -fsSL -o "${tmp}/${arquivo}" "${base}/${arquivo}" || erro "falha ao baixar ${base}/${arquivo}"
	curl -fsSL -o "${tmp}/checksums.txt" "${base}/checksums.txt" || erro "falha ao baixar ${base}/checksums.txt"

	esperado="$(awk -v f="$arquivo" '$2 == f || $2 == "*" f {print $1}' "${tmp}/checksums.txt" | head -n 1)"
	[ -n "$esperado" ] || erro "${arquivo} não aparece em checksums.txt; instalação abortada"
	obtido="$(sha256_de "${tmp}/${arquivo}")"
	if [ "$esperado" != "$obtido" ]; then
		erro "checksum não confere para ${arquivo} (esperado ${esperado}, obtido ${obtido}); instalação abortada"
	fi
	info "checksum conferido"

	tar -xzf "${tmp}/${arquivo}" -C "$tmp" curador || erro "falha ao extrair ${arquivo}"

	bin_dir="${MEMSIFT_BIN_DIR:-${HOME}/.local/bin}"
	[ "$bin_dir" = "/" ] || bin_dir="${bin_dir%/}"
	mkdir -p "$bin_dir"
	cp "${tmp}/curador" "${bin_dir}/curador.tmp"
	chmod 0755 "${bin_dir}/curador.tmp"
	mv -f "${bin_dir}/curador.tmp" "${bin_dir}/curador"
	info "curador instalado em ${bin_dir}/curador"

	if ! no_path "$bin_dir"; then
		info "atenção: ${bin_dir} não está no PATH; acrescente ao seu shell:"
		printf '    export PATH="%s:%sPATH"\n' "$bin_dir" "\$"
	fi

	if command -v claude >/dev/null 2>&1; then
		info "instalando o plugin no Claude Code"
		if ! instalar_plugin; then
			info "atenção: não consegui instalar o plugin; rode manualmente:"
			comandos_plugin
		fi
	else
		info "Claude Code não encontrado; depois de instalá-lo, rode:"
		comandos_plugin
	fi

	"${bin_dir}/curador" versao
	echo "Na próxima sessão do Claude Code, rode /memsift:curar-memoria"
}

main "$@"
