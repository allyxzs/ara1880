package main

import (
	"fmt"
	"math"
	"strings"
)

// GraficoSVG renders the demo rows as a deterministic bar chart.
func GraficoSVG() string {
	res := DemoResult()
	max := 1.0
	for _, r := range res.Rows {
		if math.Abs(r.Value) > max {
			max = math.Abs(r.Value)
		}
	}
	var b strings.Builder
	h := 90 + len(res.Rows)*44
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 %d\" font-family=\"sans-serif\">\n", h)
	fmt.Fprintf(&b, "<rect width=\"900\" height=\"%d\" fill=\"#0b1220\"/>\n", h)
	fmt.Fprintf(&b, "<text x=\"36\" y=\"42\" font-size=\"24\" font-weight=\"bold\" fill=\"#f8fafc\">ARA 1880 — Public Transit Accessibility Audit</text>\n")
	for i, r := range res.Rows {
		y := 70 + i*44
		w := int(math.Abs(r.Value) / max * 480)
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-size=\"16\" fill=\"#e2e8f0\">%s</text>\n", y+18, r.Label)
		fmt.Fprintf(&b, "<rect x=\"300\" y=\"%d\" width=\"%d\" height=\"24\" rx=\"8\" fill=\"#2dd4bf\"/>\n", y, w)
		fmt.Fprintf(&b, "<text x=\"%d\" y=\"%d\" font-size=\"16\" fill=\"#2dd4bf\">%s</text>\n", 312+w, y+18, formatValue(r.Value))
	}
	b.WriteString("</svg>\n")
	return b.String()
}

func formatValue(v float64) string {
	if v == math.Trunc(v) {
		return fmt.Sprintf("%.0f", v)
	}
	return fmt.Sprintf("%.2f", v)
}
