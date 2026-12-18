package main

import (
	"math"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestDemoScores(t *testing.T) {
	res := DemoResult()
	if res.Stops != 6 || res.Accessible != 3 || res.Critical != 2 || res.Barriers != 19 {
		t.Fatalf("totals: %+v", res)
	}
	if math.Abs(res.Average-61.833333) > 0.001 {
		t.Fatalf("average %v", res.Average)
	}
	if res.Worst != "Old Town" || res.Rows[0].Value != 0 || res.Rows[5].Value != 100 {
		t.Fatalf("worst-first order: %+v", res.Rows)
	}
}

func TestScoreStopTable(t *testing.T) {
	score, barriers := ScoreStop(Stop{Name: "X", GapCM: 9, StepCM: 6, Tactile: true, Lighting: 3})
	if score != 35 || len(barriers) != 6 {
		t.Fatalf("score %d barriers %v", score, barriers)
	}
	perfect, none := ScoreStop(Stop{GapCM: 2, Ramp: true, Tactile: true, Audio: true, Elevator: true, Lighting: 5})
	if perfect != 100 || len(none) != 0 {
		t.Fatalf("perfect %d %v", perfect, none)
	}
}

func TestAnalyzeRejectsEmpty(t *testing.T) {
	if _, err := Analyze([]byte(`{"stops":[]}`)); err == nil {
		t.Fatal("expected error")
	}
}

func TestTrilingualPageAndReadmes(t *testing.T) {
	sets := map[string]map[string]bool{}
	for _, lang := range []string{"en", "pt", "es"} {
		re := regexp.MustCompile(lang + `: \{([^}]*)\}`)
		m := re.FindStringSubmatch(pageHTML)
		if m == nil {
			t.Fatalf("missing dictionary %s", lang)
		}
		keys := map[string]bool{}
		for _, km := range regexp.MustCompile(`(\w+):`).FindAllStringSubmatch(m[1], -1) {
			keys[km[1]] = true
		}
		sets[lang] = keys
	}
	for k := range sets["en"] {
		if !sets["pt"][k] || !sets["es"][k] {
			t.Fatalf("key %s missing in pt/es", k)
		}
	}
	if len(sets["en"]) != len(sets["pt"]) || len(sets["en"]) != len(sets["es"]) {
		t.Fatal("dictionary sizes differ")
	}
	for _, s := range []string{"localStorage", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, s) {
			t.Fatalf("page missing %s", s)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing link %s", f, link)
			}
		}
	}
}
