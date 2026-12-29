package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Apply brings every node to the declared configuration. All nodes are read
// before any is changed, so an unreachable one leaves the network untouched.
func Apply(c *Config, run Runner, dryRun bool, out io.Writer) error {
	iface := c.Network.Interface
	states, current, pubkeys := map[string]State{}, map[string]string{}, map[string]string{}
	for _, name := range c.Names() {
		s, err := Probe(run, c.Nodes[name].SSH, iface)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		states[name], current[name], pubkeys[name] = s, s.Address(), s.PublicKey
	}
	ips, err := AssignIPs(c, current)
	if err != nil {
		return err
	}
	for _, name := range c.Names() {
		if pubkeys[name] != "" {
			continue
		}
		if dryRun {
			pubkeys[name] = "<generated on apply>"
			continue
		}
		key, err := run(c.Nodes[name].SSH, prepareScript(iface))
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		pubkeys[name] = strings.TrimSpace(key)
	}
	for _, name := range c.Names() {
		config := Render(c, name, ips, pubkeys)
		if states[name].Config == config && states[name].Active {
			fmt.Fprintf(out, "%s (%s): unchanged\n", name, ips[name])
			continue
		}
		if dryRun {
			fmt.Fprintf(out, "%s (%s): would write\n\n%s\n", name, ips[name], config)
			continue
		}
		if _, err := run(c.Nodes[name].SSH, applyScript(iface, config)); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(out, "%s (%s): applied\n", name, ips[name])
	}
	return nil
}

// Observation is what one node reports about one of its peers.
type Observation struct {
	From, To  string
	Handshake time.Time // zero when there has never been one
}

type Report struct {
	Observations []Observation
	Addresses    map[string]string
	Errors       map[string]error
}

// Collect asks every node, in parallel, for its address and latest handshakes.
func Collect(c *Config, run Runner) Report {
	iface := c.Network.Interface
	script := fmt.Sprintf(`i=%s
echo "self=$(wg show $i public-key)"
echo "addr=$(ip -4 -o addr show dev $i | awk '{print $4}')"
wg show $i latest-handshakes
`, iface)
	names := c.Names()
	outputs, errs := make([]string, len(names)), make([]error, len(names))
	var wg sync.WaitGroup
	for i, name := range names {
		wg.Go(func() { outputs[i], errs[i] = run(c.Nodes[name].SSH, script) })
	}
	wg.Wait()

	report := Report{Addresses: map[string]string{}, Errors: map[string]error{}}
	byKey := map[string]string{}
	for i, name := range names {
		if errs[i] != nil {
			report.Errors[name] = errs[i]
			continue
		}
		for _, line := range strings.Split(outputs[i], "\n") {
			if key, ok := strings.CutPrefix(line, "self="); ok {
				byKey[key] = name
			} else if addr, ok := strings.CutPrefix(line, "addr="); ok {
				report.Addresses[name], _, _ = strings.Cut(addr, "/")
			}
		}
	}
	for i, name := range names {
		for _, line := range strings.Split(outputs[i], "\n") {
			fields := strings.Fields(line)
			if len(fields) != 2 {
				continue
			}
			o := Observation{From: name, To: byKey[fields[0]]}
			if o.To == "" {
				o.To = fields[0]
			}
			if ts, err := strconv.ParseInt(fields[1], 10, 64); err == nil && ts > 0 {
				o.Handshake = time.Unix(ts, 0)
			}
			report.Observations = append(report.Observations, o)
		}
	}
	return report
}

// Status prints the last handshake of every link, as seen by each node.
func Status(c *Config, run Runner, now time.Time, out io.Writer) error {
	report := Collect(c, run)
	for _, o := range report.Observations {
		seen := "never"
		if !o.Handshake.IsZero() {
			seen = now.Sub(o.Handshake).Truncate(time.Second).String() + " ago"
		}
		fmt.Fprintf(out, "%s -> %s: %s\n", o.From, o.To, seen)
	}
	var failed []error
	for _, name := range c.Names() {
		if err := report.Errors[name]; err != nil {
			failed = append(failed, fmt.Errorf("%s: %w", name, err))
		}
	}
	return errors.Join(failed...)
}
