package main

import (
	"fmt"
	"net/netip"
	"strings"
)

// AssignIPs keeps fixed addresses, then the ones nodes already have, then fills gaps.
func AssignIPs(c *Config, current map[string]string) (map[string]netip.Addr, error) {
	subnet := netip.MustParsePrefix(c.Network.Subnet).Masked()
	ips := map[string]netip.Addr{}
	used := map[netip.Addr]bool{}
	take := func(name string, ip netip.Addr) {
		ips[name], used[ip] = ip, true
	}
	for _, name := range c.Names() {
		if fixed := c.Nodes[name].IP; fixed != "" {
			take(name, netip.MustParseAddr(fixed))
		}
	}
	for _, name := range c.Names() {
		ip, err := netip.ParseAddr(current[name])
		if _, done := ips[name]; !done && err == nil && usable(subnet, ip) && !used[ip] {
			take(name, ip)
		}
	}
	next := subnet.Addr().Next()
	for _, name := range c.Names() {
		if _, done := ips[name]; done {
			continue
		}
		for used[next] {
			next = next.Next()
		}
		if !usable(subnet, next) {
			return nil, fmt.Errorf("no free address left in %s for %s", subnet, name)
		}
		take(name, next)
	}
	return ips, nil
}

// Render builds the wg-quick file of a node. The private key is never part of it:
// it is loaded from the node's own key file when the interface comes up.
func Render(c *Config, name string, ips map[string]netip.Addr, pubkeys map[string]string) string {
	var b strings.Builder
	subnet := netip.MustParsePrefix(c.Network.Subnet)
	fmt.Fprintf(&b, "# Managed by trama. Manual changes are overwritten.\n[Interface]\n")
	fmt.Fprintf(&b, "Address = %s/%d\n", ips[name], subnet.Bits())
	fmt.Fprintf(&b, "ListenPort = %d\n", c.Network.Port)
	fmt.Fprintf(&b, "PostUp = wg set %%i private-key /etc/wireguard/%s.key\n", c.Network.Interface)
	for _, peer := range c.Peers(name) {
		fmt.Fprintf(&b, "\n[Peer]\n# %s\nPublicKey = %s\nAllowedIPs = %s/32\n", peer, pubkeys[peer], ips[peer])
		endpoint := c.Endpoint(name, peer)
		if endpoint == "" {
			continue
		}
		fmt.Fprintf(&b, "Endpoint = %s:%d\n", endpoint, c.Network.Port)
		// Keeps NAT paths open and makes handshakes happen on idle links,
		// so that status reflects whether a link works.
		b.WriteString("PersistentKeepalive = 25\n")
	}
	return b.String()
}
