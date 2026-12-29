package mesh

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

// Runner executes a shell script as root on the host behind target.
type Runner func(target, script string) (string, error)

const asRoot = `if [ "$(id -u)" = 0 ]; then exec sh -s; else exec sudo -n sh -s; fi`

func SSH(target, script string) (string, error) {
	cmd := exec.Command("ssh", "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", target, asRoot)
	cmd.Stdin = strings.NewReader("set -eu\numask 077\n" + script)
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(errOut.String()))
	}
	return out.String(), nil
}

// Trust opens an interactive session so that ssh shows each unknown host key and
// the user decides. It also proves that key authentication works.
func Trust(c *Config, connect func(target string) error, out io.Writer) error {
	var failed []error
	for _, name := range c.Names() {
		target := c.Nodes[name].SSH
		fmt.Fprintf(out, "%s (%s)\n", name, target)
		if err := connect(target); err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", name, err))
		}
	}
	return errors.Join(failed...)
}

// InteractiveSSH connects using the terminal, so ssh can ask about new hosts.
func InteractiveSSH(target string) error {
	cmd := exec.Command("ssh", "-o", "StrictHostKeyChecking=ask", "-o", "PasswordAuthentication=no",
		"-o", "KbdInteractiveAuthentication=no", "-o", "ConnectTimeout=10", target, "exit")
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	return cmd.Run()
}

type State struct {
	PublicKey string
	Config    string
	Active    bool
}

// Address returns the tunnel IP written in the current config, if any.
func (s State) Address() string {
	for _, line := range strings.Split(s.Config, "\n") {
		if v, ok := strings.CutPrefix(line, "Address = "); ok {
			ip, _, _ := strings.Cut(v, "/")
			return ip
		}
	}
	return ""
}

// probeScript only reads; it changes nothing on the node.
func probeScript(iface string) string {
	return fmt.Sprintf(`
i=%s
if command -v wg >/dev/null 2>&1; then
  if [ -s /etc/wireguard/$i.key ]; then echo "pubkey=$(wg pubkey </etc/wireguard/$i.key)"; fi
fi
if [ -f /etc/wireguard/$i.conf ]; then echo "config=$(base64 </etc/wireguard/$i.conf | tr -d '\n')"; fi
if wg show $i >/dev/null 2>&1; then echo active=1; fi
`, iface)
}

func Probe(run Runner, target, iface string) (State, error) {
	out, err := run(target, probeScript(iface))
	if err != nil {
		return State{}, err
	}
	var s State
	for _, line := range strings.Split(out, "\n") {
		k, v, _ := strings.Cut(line, "=")
		switch k {
		case "pubkey":
			s.PublicKey = v
		case "active":
			s.Active = true
		case "config":
			data, err := base64.StdEncoding.DecodeString(v)
			if err != nil {
				return State{}, fmt.Errorf("read remote config: %w", err)
			}
			s.Config = string(data)
		}
	}
	return s, nil
}

// prepareScript installs WireGuard and creates the key pair when missing.
func prepareScript(iface string) string {
	return fmt.Sprintf(`
i=%s
if ! command -v wg >/dev/null 2>&1; then
  command -v apt-get >/dev/null 2>&1 || { echo "install wireguard by hand: apt-get not found" >&2; exit 1; }
  apt-get update -qq >&2
  DEBIAN_FRONTEND=noninteractive apt-get install -y -qq wireguard >&2
fi
mkdir -p /etc/wireguard
[ -s /etc/wireguard/$i.key ] || wg genkey >/etc/wireguard/$i.key
wg pubkey </etc/wireguard/$i.key
`, iface)
}

func applyScript(iface, config string) string {
	return fmt.Sprintf(`
i=%s
echo %s | base64 -d >/etc/wireguard/$i.conf.new
mv /etc/wireguard/$i.conf.new /etc/wireguard/$i.conf
systemctl enable wg-quick@$i >&2
systemctl restart wg-quick@$i >&2
`, iface, base64.StdEncoding.EncodeToString([]byte(config)))
}
