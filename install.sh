#!/usr/bin/env bash
# One-line installer for agent-init on Linux and macOS.
#
#   curl -fsSL https://raw.githubusercontent.com/moods445/agent-init/main/install.sh | bash
#
# Environment variables:
#   AGENT_INIT_VERSION      release tag to install (default: latest)
#   AGENT_INIT_INSTALL_DIR  install directory (default: ~/.local/bin)

set -euo pipefail

REPO="moods445/agent-init"
BIN="agent-init"
VERSION="${AGENT_INIT_VERSION:-latest}"
INSTALL_DIR="${AGENT_INIT_INSTALL_DIR:-$HOME/.local/bin}"

case "$INSTALL_DIR" in
/*) ;;
*) INSTALL_DIR="$PWD/$INSTALL_DIR" ;;
esac

# When run from a checkout, fall back to a local source build.
SCRIPT_DIR=""
if [ -n "${BASH_SOURCE[0]:-}" ] && [ -f "${BASH_SOURCE[0]}" ]; then
	SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
fi

info() { printf '%s\n' "$*"; }
err() {
	printf 'agent-init: %s\n' "$*" >&2
	exit 1
}
have() { command -v "$1" >/dev/null 2>&1; }

detect_os() {
	case "$(uname -s)" in
	Linux) printf 'linux\n' ;;
	Darwin) printf 'darwin\n' ;;
	*) err "unsupported OS: $(uname -s) (Linux and macOS only; on Windows run install.ps1 in PowerShell)" ;;
	esac
}

detect_arch() {
	case "$(uname -m)" in
	x86_64 | amd64) printf 'amd64\n' ;;
	arm64 | aarch64) printf 'arm64\n' ;;
	*) err "unsupported architecture: $(uname -m)" ;;
	esac
}

download() {
	if have curl; then
		curl -fsSL "$1" -o "$2"
	elif have wget; then
		wget -q "$1" -O "$2"
	else
		err "curl or wget is required to download the binary"
	fi
}

install_binary() {
	mkdir -p "$INSTALL_DIR"
	if have install; then
		install -m 0755 "$1" "$INSTALL_DIR/$BIN"
	else
		cp "$1" "$INSTALL_DIR/$BIN"
		chmod 0755 "$INSTALL_DIR/$BIN"
	fi
}

install_from_release() {
	os="$(detect_os)"
	arch="$(detect_arch)"
	if [ "$VERSION" = "latest" ]; then
		url="https://github.com/$REPO/releases/latest/download/${BIN}_${os}_${arch}.tar.gz"
	else
		url="https://github.com/$REPO/releases/download/$VERSION/${BIN}_${os}_${arch}.tar.gz"
	fi

	tmp="$(mktemp -d)"
	info "Downloading $url"
	if ! download "$url" "$tmp/$BIN.tar.gz" 2>/dev/null; then
		rm -rf "$tmp"
		return 1
	fi
	tar -xzf "$tmp/$BIN.tar.gz" -C "$tmp"
	install_binary "$tmp/$BIN"
	rm -rf "$tmp"
}

install_from_source() {
	if [ -n "$SCRIPT_DIR" ] && [ -f "$SCRIPT_DIR/go.mod" ]; then
		have go || return 1
		info "Building from local checkout: $SCRIPT_DIR"
		(cd "$SCRIPT_DIR" && GOBIN="$INSTALL_DIR" go install "./cmd/$BIN")
		return
	fi

	have go || return 1
	if [ "$VERSION" = "latest" ]; then
		ref="latest"
	else
		ref="$VERSION"
	fi
	info "Building $BIN@$ref from source"
	GOBIN="$INSTALL_DIR" go install "github.com/$REPO/cmd/$BIN@$ref"
}

main() {
	info "agent-init installer ($(uname -s)/$(uname -m))"
	if ! install_from_release; then
		info "No prebuilt release found; falling back to source build."
		if ! install_from_source; then
			err "installation failed. Install Go from https://go.dev/dl/ and rerun, or download a release manually."
		fi
	fi

	info ""
	info "Installed: $INSTALL_DIR/$BIN"
	case ":$PATH:" in
	*":$INSTALL_DIR:"*) ;;
	*)
		info "Add it to your PATH:"
		info "  export PATH=\"$INSTALL_DIR:\$PATH\""
		;;
	esac
	"$INSTALL_DIR/$BIN" --version 2>/dev/null || true
}

main "$@"
