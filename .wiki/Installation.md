# Installation

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

The script downloads the latest release for macOS or Linux (amd64 or arm64),
verifies its checksum and installs the binary in `~/.trama/bin/trama`. It also
adds that folder to the `PATH` in your zsh, bash or fish profile. Open a new
terminal afterwards.

To uninstall, save `trama.yml`, delete `~/.trama` and remove the `# trama`
lines from your shell profile.

## What the installer does

```mermaid
flowchart TD
    A[install.sh] --> B[Detect system and architecture]
    B --> C[Download the latest release and checksums.txt]
    C --> D{Does the checksum match?}
    D -->|Yes| E[Install in ~/.trama/bin]
    E --> G[Add it to the PATH]
    D -->|No| F[Stop without installing]
```

## Requirements

- Your computer: an `ssh` client with key access to the nodes.
- Nodes: Linux with systemd, and `root` or passwordless `sudo`. WireGuard is
  installed with `apt-get` when missing.

## From source

```bash
go build -o trama ./cmd/trama
```
