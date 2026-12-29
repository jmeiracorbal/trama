# Instalación

```bash
curl -fsSL https://raw.githubusercontent.com/jmeiracorbal/trama/main/install.sh | sh
```

Descarga la última release para macOS o Linux (amd64 y arm64), verifica su
checksum e instala el binario en `~/.trama/bin/trama`. El script no modifica la
configuración de la shell: hay que añadir la carpeta al `PATH`.

```bash
export PATH="$HOME/.trama/bin:$PATH"
```

Para desinstalar se borra `~/.trama`, después de guardar `trama.yml`.

## Requisitos

- Equipo local: cliente `ssh` con acceso por clave a los nodos.
- Nodos: Linux con systemd, usuario `root` o con `sudo` sin contraseña. Si
  falta WireGuard, se instala con `apt-get`.

## Desde el código

```bash
go build -o trama .
```
