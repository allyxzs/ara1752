package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoJumpMath(t *testing.T) {
	r := build(demoInput())
	if math.Abs(r.Flight-7.63) > 0.02 || math.Abs(r.Margin-3.13) > 0.02 {
		t.Fatalf("flight/margin: %v %v", r.Flight, r.Margin)
	}
	if math.Abs(r.Airtime-1.16) > 0.02 || math.Abs(r.Peak-2.67) > 0.02 {
		t.Fatalf("airtime/peak: %v %v", r.Airtime, r.Peak)
	}
	if r.Verdict != "comfortable" || len(r.Features) != 6 {
		t.Fatalf("verdict/features: %v %v", r.Verdict, len(r.Features))
	}
	// Required speed must actually clear the gap.
	if f, _, _ := flightAt(r.RequiredSpeed/3.6, 1.8); math.Abs(f-4.5) > 0.01 {
		t.Fatalf("required speed flight: %v", f)
	}
}

func TestVerdictsAndParse(t *testing.T) {
	slow := build(Input{SpeedKmh: 12, LipM: 1.8, GapM: 4.5, SlopeDeg: 30, Jumps: 4})
	if slow.Verdict != "short" {
		t.Fatalf("slow verdict: %v", slow.Verdict)
	}
	inp := parseInput([]byte(`{"speed_kmh":28,"lip_m":1.8,"gap_m":4.5,"slope_deg":30,"jumps":4}`))
	if build(inp).Verdict != "comfortable" {
		t.Fatal("parse example")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "#fbbf24") {
		t.Fatal("grafico")
	}
}

func TestTrilingual(t *testing.T) {
	for _, needle := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `"en":`, `"pt":`, `"es":`} {
		if !strings.Contains(paginaHTML, needle) {
			t.Fatalf("page missing %s", needle)
		}
	}
	// Same i18n key set in the three dictionaries.
	seg := paginaHTML[strings.Index(paginaHTML, "const I18N = "):]
	keys := map[string]map[string]bool{}
	for _, lang := range []string{"en", "pt", "es"} {
		start := strings.Index(seg, `"`+lang+`":`)
		rest := seg[start:]
		end := len(rest)
		for _, sep := range []string{"},", "};"} {
			if i := strings.Index(rest, sep); i >= 0 && i < end {
				end = i
			}
		}
		toks := strings.Split(rest[:end], `"`)
		keys[lang] = map[string]bool{}
		for i := 0; i+1 < len(toks); i++ {
			if strings.HasPrefix(toks[i+1], ":") {
				keys[lang][toks[i]] = true
			}
		}
		delete(keys[lang], lang)
	}
	if len(keys["en"]) < 30 || len(keys["en"]) != len(keys["pt"]) || len(keys["en"]) != len(keys["es"]) {
		t.Fatalf("i18n keys: %d %d %d", len(keys["en"]), len(keys["pt"]), len(keys["es"]))
	}
	for k := range keys["en"] {
		if !keys["pt"][k] || !keys["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("readme %s: %v", f, err)
		}
	}
}
