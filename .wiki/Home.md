# trama

`trama` keeps a [WireGuard](https://www.wireguard.com) network between servers,
described in an inventory file. It runs on your own computer and works over
SSH, with no agents on the servers.

```mermaid
flowchart LR
    subgraph local[Your computer]
        I[(trama.yml)] --> T[trama]
    end
    T -->|SSH| H[hub]
    T -->|SSH| E1[edge1]
    T -->|SSH| E2[edge2]
    H <==>|WireGuard| E1
    H <==>|WireGuard| E2
```

- [Installation](Installation)
- [Inventory](Inventory)
- [Usage](Usage)

Edit these pages in the `.wiki/` folder of the repository. The next publish
overwrites changes made directly in the wiki.
