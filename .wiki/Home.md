# trama

Mantiene una red [WireGuard](https://www.wireguard.com) entre servidores a
partir de un inventario. Se ejecuta en el equipo local y actúa por SSH: en los
nodos no queda ningún agente.

```mermaid
flowchart LR
    subgraph local[Equipo local]
        I[(trama.yml)] --> T[trama]
    end
    T -->|SSH| H[hub]
    T -->|SSH| E1[edge1]
    T -->|SSH| E2[edge2]
    H <==>|WireGuard| E1
    H <==>|WireGuard| E2
```

- [Instalación](Instalacion)
- [Inventario](Inventario)
- [Uso](Uso)

Las páginas se editan en la carpeta `.wiki/` del repositorio. Los cambios
hechos directamente en la wiki se sobrescriben en la siguiente publicación.
