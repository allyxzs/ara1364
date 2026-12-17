package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
)

// Dish is one catalog entry: planning estimates, not tested recipes.
type Dish struct {
	Name           string
	CostPerServing float64 // R$
	Minutes        int
	Difficulty     int // 1..5
	Grams          map[string]float64 // ingredient -> grams per serving
}

var catalog = map[string][]Dish{
	"Minas Gerais": {
		{"Pão de queijo", 2.40, 45, 2, map[string]float64{"cassava starch": 60, "cheese": 40, "milk": 30, "egg": 15}},
		{"Frango com quiabo", 7.80, 75, 3, map[string]float64{"chicken": 180, "okra": 80, "onion": 30, "tomato": 40}},
		{"Feijão tropeiro", 5.60, 60, 3, map[string]float64{"beans": 90, "cassava flour": 50, "egg": 25, "kale": 30}},
	},
	"Bahia": {
		{"Acarajé", 4.20, 70, 4, map[string]float64{"black-eyed peas": 80, "onion": 40, "palm oil": 25, "shrimp": 30}},
		{"Vatapá", 8.90, 65, 3, map[string]float64{"shrimp": 90, "coconut milk": 80, "peanut": 30, "bread": 40}},
		{"Moqueca", 12.50, 55, 3, map[string]float64{"fish": 200, "coconut milk": 70, "tomato": 60, "bell pepper": 50}},
	},
	"Pará": {
		{"Tacacá", 6.40, 50, 3, map[string]float64{"cassava": 120, "jambu": 30, "shrimp": 50, "tucupi": 150}},
		{"Pato no tucupi", 14.00, 110, 4, map[string]float64{"duck": 220, "tucupi": 160, "jambu": 40, "rice": 80}},
		{"Maniçoba", 9.60, 180, 5, map[string]float64{"cassava leaves": 150, "pork": 120, "rice": 80}},
	},
	"Sul": {
		{"Churrasco", 16.00, 120, 3, map[string]float64{"beef": 350, "coarse salt": 10, "cassava": 120}},
		{"Barreado", 11.20, 240, 3, map[string]float64{"beef": 240, "cassava flour": 60, "onion": 50, "banana": 60}},
		{"Arroz carreteiro", 6.80, 50, 2, map[string]float64{"rice": 100, "dried beef": 90, "onion": 30, "parsley": 10}},
	},
	"Nordeste": {
		{"Baião de dois", 6.20, 55, 2, map[string]float64{"rice": 90, "beans": 80, "cheese": 40, "cilantro": 10}},
		{"Bolo de rolo", 3.80, 80, 5, map[string]float64{"guava": 60, "wheat flour": 50, "egg": 30, "butter": 25}},
		{"Tapioca", 2.90, 15, 1, map[string]float64{"cassava starch": 70, "cheese": 35, "coconut": 25}},
	},
	"Centro-Oeste": {
		{"Arroz com pequi", 7.40, 60, 3, map[string]float64{"pequi": 60, "rice": 100, "chicken": 140, "garlic": 8}},
		{"Empadão goiano", 8.60, 95, 4, map[string]float64{"wheat flour": 90, "chicken": 120, "cheese": 40, "palm heart": 40}},
		{"Pamonha", 3.40, 70, 3, map[string]float64{"corn": 180, "milk": 40, "cheese": 30, "sugar": 20}},
	},
}

type Request struct {
	Theme    string  `json:"theme"`
	Region   string  `json:"region"`
	Servings int     `json:"servings"`
	Budget   float64 `json:"budget"`
	Skill    int     `json:"skill"`
	Days     int     `json:"days"`
}

type DishPlan struct {
	Name           string   `json:"name"`
	CostPerServing float64  `json:"cost_per_serving"`
	TotalCost      float64  `json:"total_cost"`
	Minutes        int      `json:"minutes"`
	Difficulty     int      `json:"difficulty"`
	Ingredients    []string `json:"ingredients"`
}

type ShopItem struct {
	Ingredient string  `json:"ingredient"`
	KG         float64 `json:"kg"`
}

type DayPlan struct {
	Day   int    `json:"day"`
	Phase string `json:"phase"`
}

type Summary struct {
	Theme           string     `json:"theme"`
	Region          string     `json:"region"`
	Servings        int        `json:"servings"`
	Dishes          []DishPlan `json:"dishes"`
	Shopping        []ShopItem `json:"shopping"`
	Schedule        []DayPlan  `json:"schedule"`
	TotalCost       float64    `json:"total_cost"`
	Budget          float64    `json:"budget"`
	BudgetRatio     float64    `json:"budget_ratio"`
	OverBudget      bool       `json:"over_budget"`
	MaxDifficulty   int        `json:"max_difficulty"`
	Recommendations []string   `json:"recommendations"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func findRegion(name string) (string, []Dish, bool) {
	for region, dishes := range catalog {
		if strings.EqualFold(region, strings.TrimSpace(name)) {
			return region, dishes, true
		}
	}
	return "", nil, false
}

func Regions() []string {
	out := make([]string, 0, len(catalog))
	for r := range catalog {
		out = append(out, r)
	}
	sort.Strings(out)
	return out
}

var phases = []string{"research", "shopping_phase", "prep", "cooking", "presentation"}

func Plan(req Request) (Summary, error) {
	region, dishes, ok := findRegion(req.Region)
	if !ok {
		return Summary{}, fmt.Errorf("unknown region %q (known: %s)", req.Region, strings.Join(Regions(), ", "))
	}
	if req.Servings < 1 || req.Servings > 500 {
		return Summary{}, fmt.Errorf("servings must be 1..500")
	}
	if req.Budget <= 0 {
		return Summary{}, fmt.Errorf("budget must be positive")
	}
	if req.Skill < 1 || req.Skill > 5 {
		return Summary{}, fmt.Errorf("skill must be 1..5")
	}
	if req.Days < 1 || req.Days > 30 {
		return Summary{}, fmt.Errorf("days must be 1..30")
	}
	theme := strings.TrimSpace(req.Theme)
	if theme == "" {
		theme = region + " table"
	}
	s := Summary{Theme: theme, Region: region, Servings: req.Servings, Budget: req.Budget}
	grams := map[string]float64{}
	for _, d := range dishes {
		ings := make([]string, 0, len(d.Grams))
		for ing, g := range d.Grams {
			ings = append(ings, ing)
			grams[ing] += g * float64(req.Servings)
		}
		sort.Strings(ings)
		s.Dishes = append(s.Dishes, DishPlan{
			Name: d.Name, CostPerServing: d.CostPerServing,
			TotalCost: round2(d.CostPerServing * float64(req.Servings)),
			Minutes: d.Minutes, Difficulty: d.Difficulty, Ingredients: ings,
		})
		s.TotalCost += d.CostPerServing * float64(req.Servings)
		if d.Difficulty > s.MaxDifficulty {
			s.MaxDifficulty = d.Difficulty
		}
	}
	s.TotalCost = round2(s.TotalCost)
	s.BudgetRatio = round2(s.TotalCost / req.Budget)
	s.OverBudget = s.TotalCost > req.Budget
	for ing, g := range grams {
		s.Shopping = append(s.Shopping, ShopItem{ing, round2(g / 1000)})
	}
	sort.Slice(s.Shopping, func(i, j int) bool {
		if s.Shopping[i].KG != s.Shopping[j].KG {
			return s.Shopping[i].KG > s.Shopping[j].KG
		}
		return s.Shopping[i].Ingredient < s.Shopping[j].Ingredient
	})
	// Spread the five phases over the available days; cooking+presentation
	// always land on the last day(s).
	for day := 1; day <= req.Days; day++ {
		idx := (day - 1) * len(phases) / req.Days
		if day == req.Days {
			idx = len(phases) - 1
		}
		s.Schedule = append(s.Schedule, DayPlan{day, phases[idx]})
	}
	if s.MaxDifficulty > req.Skill+1 {
		s.Recommendations = append(s.Recommendations, "simplify")
	} else if s.MaxDifficulty > req.Skill {
		s.Recommendations = append(s.Recommendations, "practice")
	}
	if s.BudgetRatio < 0.6 {
		s.Recommendations = append(s.Recommendations, "surplus")
	} else if s.BudgetRatio > 0.9 {
		s.Recommendations = append(s.Recommendations, "tight")
	}
	if s.Recommendations == nil {
		s.Recommendations = []string{}
	}
	return s, nil
}

func DemoRequest() Request {
	return Request{Theme: "Harvest table", Region: "Minas Gerais",
		Servings: 24, Budget: 900, Skill: 3, Days: 5}
}
