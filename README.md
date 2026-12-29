<p align="center">
  <img src="assets/logo.svg" alt="trama" width="300">
</p>

<p align="center">
  <a href="https://github.com/jmeiracorbal/trama/releases"><img alt="Release" src="https://img.shields.io/github/v/release/jmeiracorbal/trama?label=release&amp;labelColor=e2eaf2&amp;color=0f1f38"></a>
  <img alt="Go" src="https://img.shields.io/github/go-mod/go-version/jmeiracorbal/trama?labelColor=e2eaf2&amp;color=0f1f38">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-0f1f38?labelColor=e2eaf2">
  <a href="LICENSE"><img alt="License" src="https://img.shields.io/badge/license-Apache%202.0-0f1f38?labelColor=e2eaf2"></a>
</p>

`trama` keeps a WireGuard network between servers, described in a single
inventory file. It runs on your own computer and works over SSH, with no agents
on the servers.

## Requirements

- Your computer: macOS or Linux (amd64 or arm64), with `curl` and an `ssh`
  client that logs in to the servers with a key.
- Servers: Linux with systemd, and `root` or passwordless `sudo`. WireGuard is
  installed with `apt-get` when missing.
- Firewall: `51820/udp` open on the servers that others connect to.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

The binary goes to `~/.trama/bin`. Add it to your `PATH`, for instance in your
shell profile:

```bash
export PATH="$HOME/.trama/bin:$PATH"
```

Running the install command again updates to the latest release.

## Quick start

Describe the network in `~/.trama/trama.yml`:

```yaml
root: hub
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

Then:

```bash
trama trust            # accept each node's SSH fingerprint
trama apply -dry-run   # show the changes
trama apply            # configure the network
trama status           # state of every link
trama ui               # graph at http://127.0.0.1:8787
```

## Uninstall

`rm -rf ~/.trama` removes the program and the inventory. The servers keep their
WireGuard configuration.

## Documentation

**[Wiki](https://github.com/jmeiracorbal/trama/wiki)** (in Spanish)

## License

[Apache 2.0](LICENSE)
