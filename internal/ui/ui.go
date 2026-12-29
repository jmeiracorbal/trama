// Package ui serves a read-only web view of the network.
package ui

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/jmeiracorbal/trama/internal/mesh"
)

//go:embed web
var webFiles embed.FS

// With keepalive on, a working link renews its handshake about every two minutes.
const handshakeTTL = 3 * time.Minute

type graphNode struct {
	Name  string `json:"name"`
	IP    string `json:"ip"`
	Root  bool   `json:"root"`
	Error string `json:"error,omitempty"`
}

type graphLink struct {
	From     string `json:"from"`
	To       string `json:"to"`
	Directed bool   `json:"directed"` // true when From is the root
	Private  bool   `json:"private"`
	State    string `json:"state"` // up, stale, never or unknown
}

type graph struct {
	Nodes []graphNode `json:"nodes"`
	Links []graphLink `json:"links"`
}

// buildGraph draws the inventory; a nil report leaves every link unknown.
func buildGraph(c *mesh.Config, report *mesh.Report, now time.Time) graph {
	g := graph{Nodes: []graphNode{}, Links: []graphLink{}}
	for _, name := range c.Names() {
		n := graphNode{Name: name, IP: c.Nodes[name].IP, Root: name == c.Root}
		if report != nil {
			if addr := report.Addresses[name]; addr != "" {
				n.IP = addr
			}
			if err := report.Errors[name]; err != nil {
				n.Error = err.Error()
			}
		}
		g.Nodes = append(g.Nodes, n)
	}
	for _, l := range c.Links {
		from, to := l[0], l[1]
		if to == c.Root {
			from, to = to, from
		}
		g.Links = append(g.Links, graphLink{
			From:     from,
			To:       to,
			Directed: from == c.Root,
			Private:  c.Nodes[from].PrivateEndpoint != "" && c.Nodes[to].PrivateEndpoint != "",
			State:    linkState(report, from, to, now),
		})
	}
	return g
}

func linkState(report *mesh.Report, a, b string, now time.Time) string {
	state := "unknown"
	if report == nil {
		return state
	}
	for _, o := range report.Observations {
		if !(o.From == a && o.To == b) && !(o.From == b && o.To == a) {
			continue
		}
		switch {
		case !o.Handshake.IsZero() && now.Sub(o.Handshake) < handshakeTTL:
			return "up"
		case !o.Handshake.IsZero():
			state = "stale"
		case state == "unknown":
			state = "never"
		}
	}
	return state
}

// uiHandler is read only. The inventory is read again on every request.
func uiHandler(path string, run mesh.Runner) (http.Handler, error) {
	static, err := fs.Sub(webFiles, "web")
	if err != nil {
		return nil, err
	}
	serveGraph := func(live bool) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			c, err := mesh.LoadConfig(path)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}
			var report *mesh.Report
			if live {
				r := mesh.Collect(c, run)
				report = &r
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(buildGraph(c, report, time.Now()))
		}
	}
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("GET /api/graph", serveGraph(false))
	mux.HandleFunc("GET /api/status", serveGraph(true))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Rejects other host names, so a web page cannot reach this through DNS rebinding.
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || !isLoopback(host) {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Security-Policy", "default-src 'self'")
		mux.ServeHTTP(w, r)
	}), nil
}

func isLoopback(host string) bool {
	ip := net.ParseIP(host)
	return host == "localhost" || (ip != nil && ip.IsLoopback())
}

// Serve serves the web view on a loopback address; it shows the whole network.
func Serve(path, listen string, run mesh.Runner, out io.Writer) error {
	host, _, err := net.SplitHostPort(listen)
	if err != nil || !isLoopback(host) {
		return fmt.Errorf("-listen %q must be a loopback address with a port", listen)
	}
	if _, err := mesh.LoadConfig(path); err != nil {
		return err
	}
	handler, err := uiHandler(path, run)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "trama ui: http://%s\n", listener.Addr())
	server := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(listener)
}
