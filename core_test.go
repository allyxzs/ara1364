package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoPlan(t *testing.T) {
	s, err := Plan(DemoRequest())
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Dishes) != 3 || s.Region != "Minas Gerais" {
		t.Fatalf("dishes/region: %+v", s)
	}
	// (2.40+7.80+5.60) * 24 = 379.20
	if s.TotalCost != 379.20 {
		t.Fatalf("total = %.2f, want 379.20", s.TotalCost)
	}
	if s.OverBudget {
		t.Fatal("demo must be within budget")
	}
}

func TestShoppingScalesAndAggregates(t *testing.T) {
	s, _ := Plan(DemoRequest())
	found := map[string]float64{}
	for _, it := range s.Shopping {
		found[it.Ingredient] = it.KG
	}
	// egg: (15+25)g * 24 = 0.96 kg; chicken 180g*24 = 4.32 kg
	if found["egg"] != 0.96 || found["chicken"] != 4.32 {
		t.Fatalf("shopping: %v", found)
	}
	if s.Shopping[0].KG < s.Shopping[len(s.Shopping)-1].KG {
		t.Fatal("shopping must be sorted by kg desc")
	}
}

func TestOverBudgetAndRecommendations(t *testing.T) {
	req := DemoRequest()
	req.Budget = 300
	s, _ := Plan(req)
	if !s.OverBudget || s.BudgetRatio <= 1 {
		t.Fatalf("expected over budget: %+v", s)
	}
	req = Request{Theme: "x", Region: "Nordeste", Servings: 10, Budget: 5000, Skill: 1, Days: 3}
	s, _ = Plan(req)
	joined := strings.Join(s.Recommendations, ",")
	if !strings.Contains(joined, "simplify") || !strings.Contains(joined, "surplus") {
		t.Fatalf("recommendations: %v", s.Recommendations)
	}
}

func TestScheduleCoversDays(t *testing.T) {
	for _, days := range []int{1, 3, 5, 10} {
		req := DemoRequest()
		req.Days = days
		s, err := Plan(req)
		if err != nil {
			t.Fatal(err)
		}
		if len(s.Schedule) != days || s.Schedule[days-1].Phase != "presentation" {
			t.Fatalf("days %d schedule %+v", days, s.Schedule)
		}
	}
}

func TestValidation(t *testing.T) {
	base := DemoRequest()
	for _, mutate := range []func(*Request){
		func(r *Request) { r.Region = "Atlântida" },
		func(r *Request) { r.Servings = 0 },
		func(r *Request) { r.Servings = 501 },
		func(r *Request) { r.Budget = 0 },
		func(r *Request) { r.Skill = 6 },
		func(r *Request) { r.Days = 0 },
	} {
		req := base
		mutate(&req)
		if _, err := Plan(req); err == nil {
			t.Fatalf("expected error for %+v", req)
		}
	}
	if len(Regions()) != 6 {
		t.Fatalf("regions: %v", Regions())
	}
}

func TestChartDeterministic(t *testing.T) {
	a := ChartSVG()
	if a != ChartSVG() || !strings.HasPrefix(a, "<svg") || !strings.Contains(a, "Frango com quiabo") {
		t.Fatal("chart not deterministic/complete")
	}
}

func TestPageTrilingual(t *testing.T) {
	start := strings.Index(pageHTML, `id="i18n-data"`)
	if start < 0 {
		t.Fatal("i18n data missing")
	}
	rest := pageHTML[start:]
	open := strings.Index(rest, ">") + 1
	close := strings.Index(rest, "</script>")
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(rest[open:close]), &dicts); err != nil {
		t.Fatal(err)
	}
	keys := []string{"local", "title", "subtitle", "bench", "shopping", "schedule", "form", "theme", "region", "servings", "budget", "skill", "days", "run", "per_serving", "minutes", "difficulty", "total_cost", "budget_use", "over", "within", "stat_cost", "stat_dishes", "stat_days", "research", "shopping_phase", "prep", "cooking", "presentation", "practice", "simplify", "surplus", "tight", "ok", "err", "limits"}
	for _, lang := range []string{"en", "pt", "es"} {
		if len(dicts[lang]) != len(keys) {
			t.Fatalf("%s has %d keys, want %d", lang, len(dicts[lang]), len(keys))
		}
		for _, k := range keys {
			if strings.TrimSpace(dicts[lang][k]) == "" {
				t.Fatalf("%s.%s empty", lang, k)
			}
		}
		if !strings.Contains(pageHTML, `data-lang="`+lang+`"`) {
			t.Fatalf("selector %s missing", lang)
		}
	}
	if !strings.Contains(pageHTML, `localStorage.getItem("ara1364-lang") || "en"`) {
		t.Fatal("EN default + saved preference missing")
	}
	if strings.Contains(pageHTML, "https://cdn") {
		t.Fatal("no CDN allowed")
	}
}

func TestReadmesLinkEachOther(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		head := string(raw)
		if len(head) > 1200 {
			head = head[:1200]
		}
		for _, other := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
			if other != f && !strings.Contains(head, other) {
				t.Fatalf("%s must link %s at top", f, other)
			}
		}
		if !strings.Contains(string(raw), "assets/demo.gif") ||
			!strings.Contains(string(raw), "127.0.0.1:13640") {
			t.Fatalf("%s incomplete", f)
		}
	}
}
