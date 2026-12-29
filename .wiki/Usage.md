# Usage

| Command | Action |
|---------|--------|
| `trama trust` | Shows the SSH fingerprint of each new node so you can accept it |
| `trama apply -dry-run` | Shows the changes without applying them |
| `trama apply` | Installs WireGuard if missing and configures the nodes |
| `trama status` | Latest handshake of each link |
| `trama ui` | Network graph at `http://127.0.0.1:8787` |

## What `apply` does

```mermaid
sequenceDiagram
    participant T as trama
    participant N as Nodes
    T->>N: Read the state of all of them
    N-->>T: Configuration and public key
    T->>T: Assign IPs
    T->>N: Install WireGuard and generate keys if missing
    N-->>T: Public keys
    T->>N: Write the configurations that changed
```

With `-dry-run` it only reads the state and shows the changes.

## Behavior

- Private keys are generated on each node and never leave it.
- All nodes are read before any of them is changed.
- The interface restarts only on nodes whose configuration changes.

## Web view

It is read-only, queries the nodes over SSH and listens only on local
addresses.

```mermaid
flowchart LR
    B[Browser] --> U["trama ui<br/>127.0.0.1:8787"]
    U -->|SSH| N[Nodes]
```

| Line | Meaning |
|------|---------|
| Green | Recent handshake |
| Amber | No handshake in the last 3 minutes |
| Red | Never established |
| Grey | No data |
| Dashed | Goes over the private network |

A node with a red border did not answer over SSH.

## Limits

- The firewall is not managed: open `51820/udp` on reachable nodes.
- A node removed from the inventory disappears from the others, but keeps its
  own configuration.
- All nodes use the same port, so several of them behind one public IP are not
  supported.
- If a node already has another WireGuard interface on that port, choose a
  different `network.port`.
