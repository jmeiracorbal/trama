<p align="center">
  <img src="assets/logo.svg" alt="trama" width="300">
</p>

<p align="center">
  <a href="https://github.com/jmeiracorbal/trama/releases"><img alt="Release" src="https://img.shields.io/github/v/release/jmeiracorbal/trama?label=release&amp;labelColor=e2eaf2&amp;color=0f1f38"></a>
  <img alt="Go" src="https://img.shields.io/github/go-mod/go-version/jmeiracorbal/trama?labelColor=e2eaf2&amp;color=0f1f38">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-0f1f38?labelColor=e2eaf2">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-0f1f38?labelColor=e2eaf2"></a>
</p>

`trama` keeps a WireGuard network between your servers. It runs on your
computer and works over SSH, with no agents on the servers.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
export PATH="$HOME/.trama/bin:$PATH"   # add to your shell profile
```

You need:

- macOS or Linux, with SSH key access to the servers.
- Linux servers with systemd, and `root` or passwordless `sudo`.
- `51820/udp` open on the servers that receive connections.

## Use

Describe the network in `~/.trama/trama.yml`:

```yaml
network:
  subnet: 10.0.0.0/24
nodes:
  hub:
    ssh: deploy@hub.example.com
    endpoint: hub.example.com
  edge1:
    ssh: deploy@edge1.example.com
    endpoint: edge1.example.com
links:
  - [hub, edge1]
```

```bash
trama trust            # accept each server's SSH fingerprint
trama apply -dry-run   # show the changes
trama apply            # configure the network
trama status           # state of every link
trama ui               # graph at http://127.0.0.1:8787
```

More in the [wiki](https://github.com/jmeiracorbal/trama/wiki).

## License

[Apache 2.0](LICENSE)
