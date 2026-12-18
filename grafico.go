package main

import (
	"fmt"
	"html"
	"strings"
)

// GraficoSVG renders the deterministic score chart (byte-for-byte stable).
func GraficoSVG(results []Result) string {
	if results == nil {
		results = DemoPayload().Items
	}
	height := 64 + len(results)*44
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 720 %d" font-family="sans-serif">\n`, height)
	fmt.Fprintf(&b, `<rect width="720" height="%d" fill="#0b1020"/>\n`, height)
	b.WriteString(`<text x="24" y="34" fill="#e8eefc" font-size="19" font-weight="bold">ARA 2024 — score by item</text>` + "\n")
	for i, r := range results {
		y := 56 + i*44
		width := clamp(r.Score) * 4.2
		fmt.Fprintf(&b, `<text x="24" y="%d" fill="#a8b6d4" font-size="14">%s</text>\n`, y+16, html.EscapeString(r.Name))
		fmt.Fprintf(&b, `<rect x="210" y="%d" width="%.1f" height="20" rx="6" fill="#facc15"/>\n`, y, width)
		fmt.Fprintf(&b, `<text x="%.1f" y="%d" fill="#e8eefc" font-size="14">%.1f</text>\n`, 218+width, y+16, r.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
