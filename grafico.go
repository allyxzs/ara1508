
package main

import (
	"fmt"
	"html"
	"math"
	"strings"
)

type Serie struct {
	Label string
	Value float64
}

func buildGrafico(series []Serie, title, accent string) string {
	const w, h, base, top = 900.0, 420.0, 340.0, 90.0
	peak := 1.0
	for _, s := range series {
		peak = math.Max(peak, math.Abs(s.Value))
	}
	slot := (w - 120) / math.Max(1, float64(len(series)))
	bw := math.Min(90, slot*0.58)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%.0f\" height=\"%.0f\" viewBox=\"0 0 %.0f %.0f\">", w, h, w, h)
	fmt.Fprintf(&b, "<rect width=\"%.0f\" height=\"%.0f\" rx=\"18\" fill=\"#0a0f1c\"/>", w, h)
	fmt.Fprintf(&b, "<text x=\"48\" y=\"52\" fill=\"#eef2ff\" font-size=\"26\" font-weight=\"800\" font-family=\"sans-serif\">%s</text>", html.EscapeString(title))
	fmt.Fprintf(&b, "<line x1=\"60\" y1=\"%.0f\" x2=\"%.0f\" y2=\"%.0f\" stroke=\"#334155\" stroke-width=\"2\"/>", base, w-40, base)
	for i, s := range series {
		bh := math.Max(4, math.Abs(s.Value)/peak*(base-top))
		x := 70 + float64(i)*slot + (slot-bw)/2
		y := base - bh
		fmt.Fprintf(&b, "<rect x=\"%.1f\" y=\"%.1f\" width=\"%.1f\" height=\"%.1f\" rx=\"8\" fill=\"%s\"/>", x, y, bw, bh, accent)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.1f\" fill=\"#eef2ff\" font-size=\"16\" font-weight=\"700\" text-anchor=\"middle\">%.2f</text>", x+bw/2, y-10, s.Value)
		fmt.Fprintf(&b, "<text x=\"%.1f\" y=\"%.0f\" fill=\"#a5b4cf\" font-size=\"14\" text-anchor=\"middle\">%s</text>", x+bw/2, base+28, html.EscapeString(s.Label))
	}
	b.WriteString("</svg>\n")
	return b.String()
}
