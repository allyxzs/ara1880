package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara1880" || health["porta"] != float64(18800) {
		t.Fatalf("health %+v", health)
	}
	resp, err = http.Get(srv.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var res Result
	json.NewDecoder(resp.Body).Decode(&res)
	if len(res.Rows) == 0 || res.Summary == "" {
		t.Fatalf("demo %+v", res)
	}
	resp, err = http.Post(srv.URL+"/api/audit", "application/json", strings.NewReader(demoJSON))
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("post status %d", resp.StatusCode)
	}
}
