# Uso

| Comando | Función |
|---------|---------|
| `trama trust` | Muestra la huella SSH de cada nodo nuevo para aceptarla |
| `trama apply -dry-run` | Muestra los cambios sin aplicarlos |
| `trama apply` | Instala WireGuard si falta y configura los nodos |
| `trama status` | Último handshake de cada enlace |
| `trama ui` | Grafo de la red en `http://127.0.0.1:8787` |

## Comportamiento

- Las claves privadas se generan en cada nodo y no salen de él.
- Todos los nodos se leen antes de cambiar ninguno.
- Solo se reinicia la interfaz de los nodos cuya configuración cambia.

## Interfaz web

Es de solo lectura, consulta los nodos por SSH y solo escucha en direcciones
locales.

| Línea | Significado |
|-------|-------------|
| Verde | Handshake reciente |
| Ámbar | Sin handshake en los últimos 3 minutos |
| Roja | Nunca establecido |
| Gris | Sin datos |
| Discontinua | Va por red privada |

Un nodo con borde rojo no ha respondido por SSH.

## Límites

- No gestiona el firewall: `51820/udp` debe abrirse en los nodos alcanzables.
- Un nodo eliminado del inventario desaparece de los demás, pero conserva su
  propia configuración.
- Todos los nodos usan el mismo puerto, así que no admite varios tras una misma
  IP pública.
- Si un nodo ya tiene otra interfaz WireGuard en ese puerto, hay que elegir
  otro en `network.port`.
