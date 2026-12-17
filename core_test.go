package main

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoSPC(t *testing.T) {
	r := demoSPC()
	if r.Count != 20 || math.Abs(r.Mean-10.0175) > 0.001 {
		t.Fatalf("unexpected demo mean/count: %+v", r)
	}
	if r.Cpk <= 0 || r.UCL <= r.Mean || r.LCL >= r.Mean {
		t.Fatalf("bad limits/cpk: %+v", r)
	}
}
func TestKnownStats(t *testing.T) {
	r, err := computeSPC(SPCInput{Measurements: []float64{1, 2, 3, 4, 5}, USL: 8, LSL: -2, Target: 3})
	if err != nil || r.Mean != 3 || math.Abs(r.StdDev-1.5811) > 0.001 {
		t.Fatalf("stats: %+v %v", r, err)
	}
}
func TestOutOfControlDetected(t *testing.T) {
	vals := make([]float64, 0, 31)
	for i := 0; i < 30; i++ {
		vals = append(vals, 10+float64(i%3-1)*0.01)
	}
	vals = append(vals, 13)
	r, _ := computeSPC(SPCInput{Measurements: vals, USL: 12, LSL: 8, Target: 10})
	if len(r.OutOfControl) == 0 || r.OutOfSpec != 1 {
		t.Fatalf("expected outlier flagged: %+v", r)
	}
}
func TestInvalidRejected(t *testing.T) {
	if _, err := computeSPC(SPCInput{Measurements: []float64{1, 2}, USL: 2, LSL: 1}); err == nil {
		t.Fatal("short sample accepted")
	}
	if _, err := computeSPC(SPCInput{Measurements: []float64{1, 2, 3}, USL: 1, LSL: 2}); err == nil {
		t.Fatal("inverted spec accepted")
	}
}
func TestGraficoDeterministic(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "<svg") {
		t.Fatal("grafico not deterministic svg")
	}
}
func i18nKeys(lang string) map[string]bool {
	re := regexp.MustCompile(`"` + lang + `": \{([^}]*)\}`)
	m := re.FindStringSubmatch(paginaHTML)
	keys := map[string]bool{}
	if m == nil {
		return keys
	}
	for _, km := range regexp.MustCompile(`"([A-Za-z0-9]+)":`).FindAllStringSubmatch(m[1], -1) {
		keys[km[1]] = true
	}
	return keys
}
func TestI18nParityAndSelector(t *testing.T) {
	en, pt, es := i18nKeys("en"), i18nKeys("pt"), i18nKeys("es")
	if len(en) < 15 || len(en) != len(pt) || len(en) != len(es) {
		t.Fatalf("key counts en=%d pt=%d es=%d", len(en), len(pt), len(es))
	}
	for k := range en {
		if !pt[k] || !es[k] {
			t.Fatalf("missing key %s", k)
		}
	}
	for _, s := range []string{`data-lang="pt"`, `data-lang="es"`, "localStorage.getItem", `||"en"`, "document.documentElement.lang"} {
		if !strings.Contains(paginaHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
}
func TestReadmes(t *testing.T) {
	en, err := os.ReadFile("README.md")
	if err != nil || !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README.md must link pt/es")
	}
	for _, f := range []string{"README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil || len(b) < 800 {
			t.Fatalf("%s missing/short", f)
		}
	}
}
