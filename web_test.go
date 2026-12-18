package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndRoutes(t *testing.T) {
	if healthJSON() != "{\"ok\":true,\"agente\":\"ara1752\",\"porta\":17520}" {
		t.Fatal(healthJSON())
	}
	for _, tc := range []struct{ method, path, body string; code int }{
		{"GET", "/", "", 200},
		{"GET", "/api/health", "", 200},
		{"GET", "/api/demo", "", 200},
		{"POST", "/api/plan", `{"speed_kmh": 28, "lip_m": 1.8, "gap_m": 4.5, "slope_deg": 30, "jumps": 4}`, 200},
		{"GET", "/nope", "", 404},
	} {
		rec := httptest.NewRecorder()
		handler(rec, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
		if rec.Code != tc.code {
			t.Fatalf("%s %s: %d", tc.method, tc.path, rec.Code)
		}
		if tc.path == "/api/demo" && !strings.Contains(rec.Body.String(), `"items"`) {
			t.Fatal("demo body")
		}
	}
	_ = http.MethodGet
}
