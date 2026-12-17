package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEndpoints(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v", err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara1232" {
		t.Fatalf("health body %v", h)
	}
	body, _ := json.Marshal(demoInput)
	resp, err = http.Post(srv.URL+"/api/spc", "application/json", bytes.NewReader(body))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("spc: %v", err)
	}
	var r SPCResult
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Count != 20 || len(r.Metrics) != 4 {
		t.Fatalf("spc result %+v", r)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	if !strings.Contains(buf.String(), "Painel de Qualidade de Fábrica") {
		t.Fatal("page missing pt title")
	}
}
