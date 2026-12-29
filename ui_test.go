package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestGraphStatesAndDirection(t *testing.T) {
	c, err := ParseConfig([]byte("root: hub\n" + sample))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	run := func(target, _ string) (string, error) {
		switch target {
		case "hub":
			return "self=H\naddr=10.0.0.254/24\nE1\t" + strconv.FormatInt(now.Unix(), 10) + "\nE2\t0\n", nil
		case "edge1":
			return "self=E1\naddr=10.0.0.1/24\n", nil
		}
		return "", errors.New("unreachable")
	}
	report := Collect(c, run)
	report.Observations = append(report.Observations, Observation{From: "edge2", To: "hub"})
	g := buildGraph(c, &report, now)
	got := map[string]graphLink{}
	for _, l := range g.Links {
		got[l.From+">"+l.To] = l
	}
	if l := got["hub>edge1"]; !l.Directed || l.State != "up" {
		t.Errorf("hub>edge1: %+v", l)
	}
	if l := got["edge1>edge2"]; l.Directed || !l.Private || l.State != "unknown" {
		t.Errorf("edge1>edge2: %+v", l)
	}
	if s := linkState(&report, "hub", "edge2", now); s != "never" {
		t.Errorf("hub-edge2: %s", s)
	}
}

func TestUIHandler(t *testing.T) {
	h, err := uiHandler("trama.example.yml", nil)
	if err != nil {
		t.Fatal(err)
	}
	get := func(host, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := get("127.0.0.1:8787", "/api/graph"); w.Code != 200 || !strings.Contains(w.Body.String(), `"name":"hub"`) {
		t.Errorf("graph: %d %s", w.Code, w.Body)
	}
	if w := get("localhost:8787", "/graph.js"); w.Code != 200 {
		t.Errorf("static: %d", w.Code)
	}
	if w := get("evil.example:8787", "/api/graph"); w.Code != 403 {
		t.Errorf("foreign host: %d", w.Code)
	}
	if err := ServeUI("trama.example.yml", "0.0.0.0:8787", nil, nil); err == nil {
		t.Error("public listen address accepted")
	}
}
