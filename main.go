package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1364 — Regional Cuisine Atelier (demo, 2026-12-17)",
		"pt": "ARA 1364 — Ateliê de Culinária Regional (demo, 2026-12-17)",
		"es": "ARA 1364 — Atelier de Cocina Regional (demo, 2026-12-17)",
	}
	fmt.Println(titles[lang])
	fmt.Printf("project %q · %s · %d servings\n", s.Theme, s.Region, s.Servings)
	for _, d := range s.Dishes {
		fmt.Printf("- %-18s R$ %7.2f  (%d min, difficulty %d/5)\n",
			d.Name, d.TotalCost, d.Minutes, d.Difficulty)
	}
	fmt.Printf("total R$ %.2f of R$ %.2f budget (%.0f%%) · over budget: %v\n",
		s.TotalCost, s.Budget, s.BudgetRatio*100, s.OverBudget)
	fmt.Printf("shopping: %d items · schedule: %d days · recommendations: %v\n",
		len(s.Shopping), len(s.Schedule), s.Recommendations)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1364 1.0.0")
	case "demo":
		s, err := Plan(DemoRequest())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "plan", "planejar":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1364 plan exemplo/projeto.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var req Request
		if err := json.Unmarshal(raw, &req); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Plan(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		if err := os.WriteFile(out, []byte(ChartSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | plan <file.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
