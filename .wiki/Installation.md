# Installation

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

The script downloads the latest release for macOS or Linux (amd64 or arm64),
verifies its checksum and installs the binary in `~/.trama/bin/trama`. It does
not change your shell configuration, so add the folder to your `PATH`:

```bash
export PATH="$HOME/.trama/bin:$PATH"
```

To uninstall, save `trama.yml` and delete `~/.trama`.

## What the installer does

```mermaid
flowchart TD
    A[install.sh] --> B[Detect system and architecture]
    B --> C[Download the latest release and checksums.txt]
    C --> D{Does the checksum match?}
    D -->|Yes| E[Install in ~/.trama/bin]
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
