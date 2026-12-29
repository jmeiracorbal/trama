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
  add_to_path
}

# Adds ~/.trama/bin to the PATH in the profile of the user's shell, once.
add_to_path() {
  line='export PATH="$HOME/.trama/bin:$PATH"'
  case "${SHELL##*/}" in
    zsh) profile="${ZDOTDIR:-$HOME}/.zshrc" ;;
    bash)
      if [ "$os" = linux ]; then
        profile="$HOME/.bashrc"
      elif [ -f "$HOME/.bash_profile" ]; then
        profile="$HOME/.bash_profile"
      else
        profile="$HOME/.profile"
      fi
      ;;
    fish)
      profile="$HOME/.config/fish/conf.d/trama.fish"
      line='fish_add_path "$HOME/.trama/bin"'
      mkdir -p "$HOME/.config/fish/conf.d"
      ;;
    *)
      echo "Add $dir to your PATH."
      return
      ;;
  esac

  if ! grep -qsF "$line" "$profile"; then
    printf '\n# trama\n%s\n' "$line" >>"$profile"
    echo "PATH updated in $profile"
  fi
  case ":$PATH:" in
    *":$dir:"*) ;;
    *) echo "Open a new terminal to use trama." ;;
  esac
}

fail() {
  echo "trama: $1" >&2
  exit 1
}

# Called last, so a truncated download runs nothing.
main
