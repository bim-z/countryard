#!/usr/bin/env bash
set -euo pipefail

repo="bim-z/countryard"
install_gui=0
for arg in "$@"; do
  case "$arg" in
    --gui) install_gui=1 ;;
    -h|--help) printf 'Usage: install.sh [--gui]\n'; exit 0 ;;
    *) printf 'Unknown option: %s\n' "$arg" >&2; exit 1 ;;
  esac
done

case "$(uname -s)" in
  Linux) target_os="linux" ;;
  Darwin) target_os="macos" ;;
  *) printf 'Unsupported OS\n' >&2; exit 1 ;;
esac
case "$(uname -m)" in
  x86_64|amd64) target_arch="amd64" ;;
  arm64|aarch64) target_arch="arm64" ;;
  *) printf 'Unsupported architecture\n' >&2; exit 1 ;;
esac

bin_dir="${HOME}/.local/bin"
mkdir -p "$bin_dir"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
base="https://github.com/${repo}/releases/latest/download"

install_asset() {
  name="$1"
  binary="$2"
  url="${base}/${name}-${target_os}-${target_arch}.tar.gz"
  printf 'Downloading %s\n' "$url"
  curl -fsSL "$url" -o "${tmp}/${name}.tar.gz"
  tar -xzf "${tmp}/${name}.tar.gz" -C "$tmp" "$binary"
  install -m 0755 "${tmp}/${binary}" "${bin_dir}/${binary}"
  printf 'Installed %s\n' "${bin_dir}/${binary}"
}

install_asset "countryard-cli" "countryard"
if [ "$install_gui" -eq 1 ]; then
  install_asset "countryard-gui" "countryard-gui"
fi

case ":$PATH:" in
  *":${bin_dir}:"*) ;;
  *) printf 'Add %s to your PATH\n' "$bin_dir" ;;
esac
