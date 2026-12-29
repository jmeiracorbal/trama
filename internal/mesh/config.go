// Package mesh plans and applies a WireGuard network over SSH.
package mesh

import (
	"bytes"
	"errors"
	"fmt"
	"net/netip"
	"os"
	"regexp"
	"slices"

	"gopkg.in/yaml.v3"
)

type Config struct {
	// Root is the entry node. It only affects how the graph is drawn.
	Root    string          `yaml:"root"`
	Network Network         `yaml:"network"`
	Nodes   map[string]Node `yaml:"nodes"`
	Links   [][]string      `yaml:"links"`
}

type Network struct {
	Subnet    string `yaml:"subnet"`
	Port      int    `yaml:"port"`
	Interface string `yaml:"interface"`
}

type Node struct {
	SSH             string `yaml:"ssh"`
	IP              string `yaml:"ip"`
	Endpoint        string `yaml:"endpoint"`
	PrivateEndpoint string `yaml:"private_endpoint"`
}

// Values end up in ssh arguments, shell scripts and WireGuard files.
var (
	nameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)
	ifaceRe = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,14}$`)
	hostRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.-]*$`)
	sshRe   = regexp.MustCompile(`^([A-Za-z0-9_][A-Za-z0-9._-]*@)?[A-Za-z0-9][A-Za-z0-9._-]*$`)
)

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseConfig(data)
}

func ParseConfig(data []byte) (*Config, error) {
	c := &Config{Network: Network{Port: 51820, Interface: "trama0"}}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}
	return c, c.validate()
}

func (c *Config) Names() []string {
	names := make([]string, 0, len(c.Nodes))
	for n := range c.Nodes {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

// Peers returns the sorted names of the nodes linked to name.
func (c *Config) Peers(name string) []string {
	var peers []string
	for _, l := range c.Links {
		if l[0] == name {
			peers = append(peers, l[1])
		} else if l[1] == name {
			peers = append(peers, l[0])
		}
	}
	slices.Sort(peers)
	return peers
}

// Endpoint is the address from uses to reach to; empty if from cannot dial it.
func (c *Config) Endpoint(from, to string) string {
	a, b := c.Nodes[from], c.Nodes[to]
	if a.PrivateEndpoint != "" && b.PrivateEndpoint != "" {
		return b.PrivateEndpoint
	}
	return b.Endpoint
}

func (c *Config) validate() error {
	subnet, err := netip.ParsePrefix(c.Network.Subnet)
	if err != nil || !subnet.Addr().Is4() || subnet.Bits() > 30 {
		return fmt.Errorf("network.subnet %q: an IPv4 range of /30 or larger is required", c.Network.Subnet)
	}
	if c.Network.Port < 1 || c.Network.Port > 65535 {
		return fmt.Errorf("network.port %d is out of range", c.Network.Port)
	}
	if !ifaceRe.MatchString(c.Network.Interface) {
		return fmt.Errorf("network.interface %q is not a valid name", c.Network.Interface)
	}
	if len(c.Nodes) == 0 {
		return errors.New("no nodes declared")
	}
	if _, ok := c.Nodes[c.Root]; c.Root != "" && !ok {
		return fmt.Errorf("root %q is not a declared node", c.Root)
	}
	used := map[netip.Addr]string{}
	for _, name := range c.Names() {
		n := c.Nodes[name]
		if !nameRe.MatchString(name) {
			return fmt.Errorf("node %q: invalid name", name)
		}
		if !sshRe.MatchString(n.SSH) {
			return fmt.Errorf("node %s: ssh %q must be [user@]host", name, n.SSH)
		}
		for _, e := range []string{n.Endpoint, n.PrivateEndpoint} {
			if e != "" && !hostRe.MatchString(e) {
				return fmt.Errorf("node %s: endpoint %q must be a host name or IPv4 address, without port", name, e)
			}
		}
		if n.IP == "" {
			continue
		}
		ip, err := netip.ParseAddr(n.IP)
		if err != nil || !usable(subnet, ip) {
			return fmt.Errorf("node %s: ip %q is not a host address in %s", name, n.IP, subnet)
		}
		if other, ok := used[ip]; ok {
			return fmt.Errorf("nodes %s and %s share the ip %s", other, name, ip)
		}
		used[ip] = name
	}
	seen := map[[2]string]bool{}
	for _, l := range c.Links {
		if len(l) != 2 || l[0] == l[1] {
			return fmt.Errorf("link %v: two different nodes are required", l)
		}
		for _, n := range l {
			if _, ok := c.Nodes[n]; !ok {
				return fmt.Errorf("link %v: unknown node %q", l, n)
			}
		}
		key := [2]string{min(l[0], l[1]), max(l[0], l[1])}
		if seen[key] {
			return fmt.Errorf("link %v is declared twice", l)
		}
		seen[key] = true
		if c.Endpoint(l[0], l[1]) == "" && c.Endpoint(l[1], l[0]) == "" {
			return fmt.Errorf("link %v: at least one side needs an endpoint", l)
		}
	}
	return nil
}

// usable reports whether ip is in subnet and is neither its network nor broadcast address.
func usable(subnet netip.Prefix, ip netip.Addr) bool {
	subnet = subnet.Masked()
	return subnet.Contains(ip) && ip != subnet.Addr() && subnet.Contains(ip.Next())
}
