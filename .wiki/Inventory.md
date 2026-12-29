# Inventory

The default file is `~/.trama/trama.yml`. Use `-config` to read another one.

| Field | Meaning |
|-------|---------|
| `root` | Entry node. Optional, only affects the graph |
| `network.subnet` | IPv4 range of the tunnel |
| `network.port` | UDP port, `51820` by default |
| `network.interface` | Interface name, `trama0` by default |
| `nodes.*.ssh` | `[user@]host` or an alias from `~/.ssh/config` |
| `nodes.*.ip` | Tunnel IP. Optional: a free one is assigned and kept |
| `nodes.*.endpoint` | Public address of the node, without port |
| `nodes.*.private_endpoint` | Address in an existing private network |
| `links` | Pairs of nodes that connect, in both directions |

A link uses `private_endpoint` when both nodes declare it, and `endpoint`
otherwise. If there are several separate private networks, declare it only on
nodes that share one.

## Which address a link uses

```mermaid
flowchart TD
    A[Link between two nodes] --> B{Do both have private_endpoint?}
    B -->|Yes| C[Private network]
    B -->|No| D[Public endpoint]
```

## Public network only

```yaml
root: hub
network:
  subnet: 10.0.0.0/24
nodes:
  hub:
    ssh: deploy@hub.example.com
    ip: 10.0.0.254
    endpoint: hub.example.com
  edge1:
    ssh: deploy@edge1.example.com
    ip: 10.0.0.1
    endpoint: edge1.example.com
  edge2:
    ssh: deploy@edge2.example.com
    ip: 10.0.0.2
    endpoint: edge2.example.com
links:
  - [hub, edge1]
  - [hub, edge2]
```

```mermaid
flowchart LR
    H[hub] <-->|hub.example.com / edge1.example.com| E1[edge1]
    H <-->|hub.example.com / edge2.example.com| E2[edge2]
```

## Private network only

```yaml
root: hub
network:
  subnet: 10.0.0.0/24
nodes:
  hub:
    ssh: deploy@hub.example.com
    private_endpoint: 192.168.1.10
  edge1:
    ssh: deploy@edge1.example.com
    private_endpoint: 192.168.1.11
links:
  - [hub, edge1]
```

```mermaid
flowchart LR
    H[hub] <-->|192.168.1.10 / 192.168.1.11| E1[edge1]
```

## One node outside the private network

`hub` needs both addresses: the private one for `edge1`, and the public one so
that `edge2` can reach it.

```yaml
root: hub
network:
  subnet: 10.0.0.0/24
nodes:
  hub:
    ssh: deploy@hub.example.com
    endpoint: hub.example.com
    private_endpoint: 192.168.1.10
  edge1:
    ssh: deploy@edge1.example.com
    private_endpoint: 192.168.1.11
  edge2:
    ssh: deploy@edge2.example.com
    endpoint: edge2.example.com
links:
  - [hub, edge1]
  - [hub, edge2]
```

```mermaid
flowchart LR
    H[hub] <-->|private network| E1[edge1]
    H <-->|internet| E2[edge2]
```
