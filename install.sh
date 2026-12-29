#!/bin/sh
# Installs the latest trama release into ~/.trama/bin.
# Usage: curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
set -eu

main() {
  case "$(uname -s)" in
    Darwin) os=darwin checksum="shasum -a 256" ;;
    Linux) os=linux checksum="sha256sum" ;;
    *) fail "unsupported system: $(uname -s)" ;;
  esac
  case "$(uname -m)" in
    x86_64) arch=amd64 ;;
    arm64 | aarch64) arch=arm64 ;;
    *) fail "unsupported architecture: $(uname -m)" ;;
  esac

  url=https://github.com/jmeiracorbal/trama/releases/latest/download
  asset="trama_${os}_${arch}.tar.gz"
  dir="$HOME/.trama/bin"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT

  curl -fsSL "$url/$asset" -o "$tmp/$asset"
  curl -fsSL "$url/checksums.txt" -o "$tmp/checksums.txt"
  expected=$(awk -v f="$asset" '$2 == f {print $1}' "$tmp/checksums.txt")
  actual=$($checksum "$tmp/$asset" | awk '{print $1}')
  [ -n "$expected" ] && [ "$expected" = "$actual" ] || fail "checksum mismatch for $asset"

  tar -xzf "$tmp/$asset" -C "$tmp" trama
  mkdir -p "$dir"
  chmod 755 "$tmp/trama"
  mv "$tmp/trama" "$dir/trama"

  echo "trama installed in $dir/trama"
  case ":$PATH:" in
    *":$dir:"*) ;;
    *) echo "Add it to your PATH: export PATH=\"\$HOME/.trama/bin:\$PATH\"" ;;
  esac
}

fail() {
  echo "trama: $1" >&2
  exit 1
}

# Called last, so a truncated download runs nothing.
main
