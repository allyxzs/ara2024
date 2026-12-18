package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoShape(t *testing.T) {
	p := DemoPayload()
	if p.Summary.Count != 5 {
		t.Fatalf("count = %d", p.Summary.Count)
	}
	for _, r := range p.Items {
		if r.Score < 0 || r.Score > 100 {
			t.Fatalf("score out of range: %v", r)
		}
	}
}

func TestDemoDeterministic(t *testing.T) {
	if DemoText() != DemoText() || !strings.Contains(DemoText(), "ARA 2024") {
		t.Fatal("demo not deterministic")
	}
}

func TestEmptyInput(t *testing.T) {
	p := MakePayload(nil)
	if p.Summary.Count != 0 || p.Summary.Worst != "-" || len(p.Items) != 0 {
		t.Fatalf("empty payload: %+v", p)
	}
}

func TestBands(t *testing.T) {
	want := []string{"good", "watch", "alert", "critical"}
	for i, s := range []float64{90, 70, 50, 10} {
		if band(s) != want[i] {
			t.Fatalf("band(%v) = %s", s, band(s))
		}
	}
}

func TestLeakPerHour(t *testing.T) {
	r := Evaluate([]Item{{Name: "x", DiameterMM: 800, DistanceM: 180, LeakLPM: 2}})[0]
	if r.Primary != 120 || r.Secondary != 10 {
		t.Fatalf("primary/secondary = %v/%v", r.Primary, r.Secondary)
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG(nil) != GraficoSVG(nil) || !strings.Contains(GraficoSVG(nil), "#facc15") {
		t.Fatal("grafico not deterministic")
	}
}

func TestI18nDictionariesSameKeys(t *testing.T) {
	m := regexp.MustCompile(`const I18N=(\{.*?\});`).FindStringSubmatch(Page)
	if m == nil {
		t.Fatal("I18N not found in page")
	}
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(m[1]), &d); err != nil {
		t.Fatal(err)
	}
	if len(d) != 3 || len(d["en"]) != len(d["pt"]) || len(d["en"]) != len(d["es"]) {
		t.Fatalf("dictionary sizes: %d/%d/%d", len(d["en"]), len(d["pt"]), len(d["es"]))
	}
	for k := range d["en"] {
		if _, ok := d["pt"][k]; !ok {
			t.Fatalf("pt missing %s", k)
		}
		if _, ok := d["es"][k]; !ok {
			t.Fatalf("es missing %s", k)
		}
	}
	if !strings.Contains(Page, "localStorage") || !strings.Contains(Page, `||"en"`) {
		t.Fatal("selector/localStorage missing")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, name := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if !strings.Contains(string(data), other) {
				t.Fatalf("%s does not link %s", name, other)
			}
		}
	}
}
