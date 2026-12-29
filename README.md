<p align="center">
  <img src="assets/logo.svg" alt="trama" width="300">
</p>

<p align="center">
  <a href="https://github.com/jmeiracorbal/trama/releases"><img alt="Release" src="https://img.shields.io/github/v/release/jmeiracorbal/trama?label=release&amp;labelColor=e2eaf2&amp;color=0f1f38"></a>
  <img alt="Go" src="https://img.shields.io/github/go-mod/go-version/jmeiracorbal/trama?labelColor=e2eaf2&amp;color=0f1f38">
  <img alt="Platforms" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-0f1f38?labelColor=e2eaf2">
</p>

`trama` keeps a WireGuard network between servers, described in a single
inventory file. It runs on your own computer and works over SSH, with no agents
on the servers.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

## Usage

```bash
trama trust            # accept each node's SSH fingerprint
trama apply -dry-run   # show the changes
trama apply            # configure the network
trama status           # state of every link
trama ui               # graph at http://127.0.0.1:8787
```

The inventory lives in `~/.trama/trama.yml`.

## Documentation

**[Wiki](https://github.com/jmeiracorbal/trama/wiki)** (in Spanish)
