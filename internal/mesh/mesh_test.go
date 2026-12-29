package mesh

import (
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

const sample = `
network: {subnet: 10.0.0.0/24}
nodes:
  hub:   {ssh: hub, ip: 10.0.0.254}
  edge1: {ssh: edge1, endpoint: edge1.example.com, private_endpoint: 192.168.1.1}
  edge2: {ssh: edge2, endpoint: edge2.example.com, private_endpoint: 192.168.1.2}
links: [[hub, edge1], [hub, edge2], [edge1, edge2]]
`

func TestExampleConfigIsValid(t *testing.T) {
	data, err := os.ReadFile("../../trama.example.yml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseConfig(data); err != nil {
		t.Fatal(err)
	}
}

func TestAssignAndRender(t *testing.T) {
	c, err := ParseConfig([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	ips, err := AssignIPs(c, map[string]string{"edge2": "10.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	if ips["edge2"].String() != "10.0.0.1" || ips["edge1"].String() != "10.0.0.2" {
		t.Fatalf("existing address not kept: %v", ips)
	}
	keys := map[string]string{"hub": "H", "edge1": "E1", "edge2": "E2"}
	edge1 := Render(c, "edge1", ips, keys)
	if !strings.Contains(edge1, "Endpoint = 192.168.1.2:51820") || strings.Count(edge1, "PersistentKeepalive") != 1 {
		t.Fatalf("edges must use the private network:\n%s", edge1)
	}
	hub := Render(c, "hub", ips, keys)
	if !strings.Contains(hub, "Endpoint = edge1.example.com:51820") || strings.Count(hub, "PersistentKeepalive") != 2 {
		t.Fatalf("hub must dial and keep alive:\n%s", hub)
	}
	if strings.Contains(hub, "PrivateKey") {
		t.Fatal("private key must not be rendered")
	}
}

func TestTrustVisitsEveryNode(t *testing.T) {
	c, err := ParseConfig([]byte(sample))
	if err != nil {
		t.Fatal(err)
	}
	var visited []string
	err = Trust(c, func(target string) error {
		visited = append(visited, target)
		if target == "edge1" {
			return errors.New("rejected")
		}
		return nil
	}, io.Discard)
	if strings.Join(visited, " ") != "edge1 edge2 hub" || err == nil {
		t.Fatalf("visited %v, err %v", visited, err)
	}
}

func TestInvalidConfigs(t *testing.T) {
	for name, change := range map[string][2]string{
		"ip outside subnet":  {"10.0.0.254", "10.0.1.1"},
		"broadcast ip":       {"10.0.0.254", "10.0.0.255"},
		"unknown node":       {"[edge1, edge2]", "[edge1, edge3]"},
		"duplicated link":    {"[edge1, edge2]", "[edge1, hub]"},
		"ssh option":         {"ssh: hub", "ssh: -oProxyCommand=x"},
		"unknown field":      {"ip: 10", "address: 10"},
		"endpoint with port": {"edge1.example.com", `"edge1.example.com:1"`},
	} {
		if _, err := ParseConfig([]byte(strings.Replace(sample, change[0], change[1], 1))); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
