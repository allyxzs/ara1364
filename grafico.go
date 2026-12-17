package main

import "fmt"

// ChartSVG renders the demo dish costs as deterministic copper bars.
func ChartSVG() string {
	s, _ := Plan(DemoRequest())
	max := 0.0
	for _, d := range s.Dishes {
		if d.TotalCost > max {
			max = d.TotalCost
		}
	}
	h := 110 + len(s.Dishes)*52
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"860\" height=\"%d\" viewBox=\"0 0 860 %d\">\n<rect width=\"860\" height=\"%d\" fill=\"#160f08\"/>\n<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"26\" font-weight=\"bold\" fill=\"#fff4e8\">ARA 1364 — dish cost for %d servings (R$)</text>\n", h, h, h, s.Servings)
	for i, d := range s.Dishes {
		y := 84 + i*52
		bw := int(d.TotalCost / max * 400)
		out += fmt.Sprintf("<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#e6c9a8\">%s</text>\n<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"12\" fill=\"#d08a4e\"/>\n<text x=\"%d\" y=\"%d\" font-family=\"sans-serif\" font-size=\"16\" font-weight=\"bold\" fill=\"#fff4e8\">%.2f</text>\n",
			y+18, d.Name, y, bw, 312+bw, y+18, d.TotalCost)
	}
	out += "</svg>\n"
	return out
}
