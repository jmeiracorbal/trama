<p align="center">
  <img src="assets/logo.svg" alt="trama" width="300">
</p>

<p align="center">
  <a href="https://github.com/jmeiracorbal/trama/releases"><img alt="Release" src="https://img.shields.io/github/v/release/jmeiracorbal/trama?label=release&amp;labelColor=e2eaf2&amp;color=0f1f38"></a>
  <img alt="Go" src="https://img.shields.io/github/go-mod/go-version/jmeiracorbal/trama?labelColor=e2eaf2&amp;color=0f1f38">
  <img alt="Plataformas" src="https://img.shields.io/badge/platform-macOS%20%7C%20Linux-0f1f38?labelColor=e2eaf2">
</p>

`trama` mantiene una red WireGuard entre servidores a partir de un inventario.
Se ejecuta en el equipo local y actúa por SSH, sin agentes en los nodos.

## Instalación

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

## Uso

```bash
trama trust            # acepta la huella SSH de cada nodo
trama apply -dry-run   # muestra los cambios
trama apply            # configura la red
trama status           # estado de cada enlace
trama ui               # grafo en http://127.0.0.1:8787
```

El inventario está en `~/.trama/trama.yml`.

## Documentación

**[Wiki](https://github.com/jmeiracorbal/trama/wiki)**
