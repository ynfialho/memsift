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
	command -v "$1" >/dev/null 2>&1 || erro "required command not found: $1"
}

detectar_os() {
	case "$(uname -s)" in
	Darwin) echo darwin ;;
	Linux) echo linux ;;
	*) erro "unsupported system: $(uname -s) (on Windows, use install.ps1)" ;;
	esac
}

detectar_arch() {
	case "$(uname -m)" in
	x86_64 | amd64) echo amd64 ;;
	arm64 | aarch64) echo arm64 ;;
	*) erro "unsupported architecture: $(uname -m)" ;;
	esac
}

ultima_versao() {
	local tag
	tag="$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" |
		sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)" ||
		erro "could not find the latest version; set MEMSIFT_VERSION"
	[ -n "$tag" ] || erro "could not find the latest version; set MEMSIFT_VERSION"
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
		erro "required command not found: sha256sum or shasum"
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

	info "downloading ${arquivo} (${tag})"
	curl -fsSL -o "${tmp}/${arquivo}" "${base}/${arquivo}" || erro "download failed: ${base}/${arquivo}"
	curl -fsSL -o "${tmp}/checksums.txt" "${base}/checksums.txt" || erro "download failed: ${base}/checksums.txt"

	esperado="$(awk -v f="$arquivo" '$2 == f || $2 == "*" f {print $1}' "${tmp}/checksums.txt" | head -n 1)"
	[ -n "$esperado" ] || erro "${arquivo} is not listed in checksums.txt; installation aborted"
	obtido="$(sha256_de "${tmp}/${arquivo}")"
	if [ "$esperado" != "$obtido" ]; then
		erro "checksum mismatch for ${arquivo} (expected ${esperado}, got ${obtido}); installation aborted"
	fi
	info "checksum verified"

	tar -xzf "${tmp}/${arquivo}" -C "$tmp" curador || erro "failed to extract ${arquivo}"

	bin_dir="${MEMSIFT_BIN_DIR:-${HOME}/.local/bin}"
	[ "$bin_dir" = "/" ] || bin_dir="${bin_dir%/}"
	mkdir -p "$bin_dir"
	cp "${tmp}/curador" "${bin_dir}/curador.tmp"
	chmod 0755 "${bin_dir}/curador.tmp"
	mv -f "${bin_dir}/curador.tmp" "${bin_dir}/curador"
	info "curador installed in ${bin_dir}/curador"

	if ! no_path "$bin_dir"; then
		info "warning: ${bin_dir} is not on PATH; add it to your shell:"
		printf '    export PATH="%s:%sPATH"\n' "$bin_dir" "\$"
	fi

	if command -v claude >/dev/null 2>&1; then
		info "installing the plugin in Claude Code"
		if ! instalar_plugin; then
			info "warning: could not install the plugin; run manually:"
			comandos_plugin
		fi
	else
		info "Claude Code not found; after installing it, run:"
		comandos_plugin
	fi

	"${bin_dir}/curador" versao
	echo "In your next Claude Code session, run /memsift:curate"
}

main "$@"
