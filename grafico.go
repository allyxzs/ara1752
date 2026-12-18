package main

import "fmt"

// Deterministic dirt-mounds chart of the demo jump.
func graficoSVG() string {
	r := build(demoInput())
	s := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 450"><rect width="760" height="450" rx="24" fill="#171006"/><text x="36" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#fffbeb">ARA 1752 — Dirt jump mounds</text>`
	s += fmt.Sprintf(`<text x="36" y="84" font-family="sans-serif" font-size="16" fill="#d9bc8a">flight %.2f m · margin %+.2f m · airtime %.2f s</text>`, r.Flight, r.Margin, r.Airtime)
	s += `<path d="M20 380 Q110 270 200 380 Q290 250 380 380 Q470 270 560 380 Q650 300 740 380" fill="#fbbf24" opacity="0.25"/><path d="M20 380 Q110 270 200 380 Q290 250 380 380 Q470 270 560 380 Q650 300 740 380" fill="none" stroke="#fbbf24" stroke-width="6"/>`
	x0, x1 := 200.0, 200.0+r.Flight*55
	s += fmt.Sprintf(`<path d="M%.0f 340 Q%.0f %.0f %.0f 368" fill="none" stroke="#fffbeb" stroke-width="4" stroke-dasharray="3 9" stroke-linecap="round"/><circle cx="%.0f" cy="340" r="11" fill="#fbbf24"/><circle cx="%.0f" cy="368" r="11" fill="#fffbeb"/>`,
		x0, (x0+x1)/2, 340-r.Peak*55, x1, x0, x1)
	s += fmt.Sprintf(`<line x1="%.0f" y1="406" x2="%.0f" y2="406" stroke="#d9bc8a" stroke-width="3"/><text x="%.0f" y="430" font-family="sans-serif" font-size="14" fill="#d9bc8a" text-anchor="middle">gap %.1f m</text>`,
		x0, x0+r.Gap*55, x0+r.Gap*27.5, r.Gap)
	s += fmt.Sprintf(`<text x="380" y="150" font-family="sans-serif" font-size="44" font-weight="800" fill="#fbbf24" text-anchor="middle">%.2f m</text></svg>`+"\n", r.Flight)
	return s
}
