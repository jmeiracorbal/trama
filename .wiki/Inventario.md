# Inventario

Por defecto `~/.trama/trama.yml`; otro fichero se indica con `-config`.

| Campo | Significado |
|-------|-------------|
| `root` | Nodo de entrada. Opcional, solo afecta al grafo |
| `network.subnet` | Rango IPv4 del túnel |
| `network.port` | Puerto UDP, por defecto `51820` |
| `network.interface` | Nombre de la interfaz, por defecto `trama0` |
| `nodes.*.ssh` | `[usuario@]host` o alias de `~/.ssh/config` |
| `nodes.*.ip` | IP en el túnel. Opcional: se asigna una libre y se conserva |
| `nodes.*.endpoint` | Dirección pública del nodo, sin puerto |
| `nodes.*.private_endpoint` | Dirección en una red privada existente |
| `links` | Parejas de nodos que se conectan, en ambos sentidos |

Un enlace usa `private_endpoint` cuando los dos nodos lo declaran; en otro caso
usa `endpoint`. Con varias redes privadas distintas no se debe declarar en
nodos que no compartan red.

## Qué dirección usa un enlace

```mermaid
flowchart TD
    A[Enlace entre dos nodos] --> B{¿Ambos tienen private_endpoint?}
    B -->|Sí| C[Red privada]
    B -->|No| D[endpoint público]
```

## Solo red pública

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

## Solo red privada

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

## Un nodo fuera de la red privada

`hub` necesita las dos direcciones: la privada para `edge1` y la pública para
que `edge2` pueda llamarle.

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
    H[hub] <-->|red privada| E1[edge1]
    H <-->|internet| E2[edge2]
```
