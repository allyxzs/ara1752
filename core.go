package main

import (
	"encoding/json"
	"fmt"
	"math"
)

// BMX dirt-jump core: projectile flight from a 32-degree lip, clearance
// margin over the gap and the speed the gap actually needs. Stdlib only.
type Input struct {
	SpeedKmh float64 `json:"speed_kmh"`
	LipM     float64 `json:"lip_m"`
	GapM     float64 `json:"gap_m"`
	SlopeDeg float64 `json:"slope_deg"`
	Jumps    float64 `json:"jumps"`
}

type Feature struct {
	K      string
	Detail string
}

type Report struct {
	Flight, Margin, Airtime, Peak float64
	RequiredSpeed, LineTotal      float64
	Slope, Gap                    float64
	Verdict                       string
	Features                      []Feature
}

const lipAngle = 32.0 * math.Pi / 180.0
const gravity = 9.81

func clamp(v, lo, hi float64) float64 { return math.Min(hi, math.Max(lo, v)) }

// flightAt returns horizontal flight distance (m) for a speed in m/s.
func flightAt(speedMS, lipM float64) (flight, airtime, peak float64) {
	vx := speedMS * math.Cos(lipAngle)
	vy := speedMS * math.Sin(lipAngle)
	airtime = (vy + math.Sqrt(vy*vy+2*gravity*lipM)) / gravity
	flight = vx * airtime
	peak = lipM + vy*vy/(2*gravity)
	return
}

func requiredSpeedMS(gapM, lipM float64) float64 {
	lo, hi := 0.0, 40.0
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if f, _, _ := flightAt(mid, lipM); f < gapM {
			lo = mid
		} else {
			hi = mid
		}
	}
	return (lo + hi) / 2
}

func build(inp Input) Report {
	speed := clamp(inp.SpeedKmh, 0, 80) / 3.6
	lip := clamp(inp.LipM, 0, 6)
	gap := clamp(inp.GapM, 0, 30)
	slope := clamp(inp.SlopeDeg, 0, 60)
	jumps := clamp(inp.Jumps, 1, 20)
	flight, airtime, peak := flightAt(speed, lip)
	margin := flight - gap
	verdict := "comfortable"
	if margin <= 0 {
		verdict = "short"
	} else if margin < 1.5 {
		verdict = "tight"
	}
	names := []string{"tabletop", "double", "step_up", "step_down", "hip", "spine"}
	scale := []float64{0.7, 1.0, 0.85, 1.15, 0.9, 0.6}
	features := make([]Feature, len(names))
	for i, k := range names {
		features[i] = Feature{k, fmt.Sprintf("%.2f m", flight*scale[i])}
	}
	return Report{
		Flight: flight, Margin: margin, Airtime: airtime, Peak: peak,
		RequiredSpeed: requiredSpeedMS(gap, lip) * 3.6,
		LineTotal:     flight * jumps, Slope: slope, Gap: gap,
		Verdict: verdict, Features: features,
	}
}

func demoInput() Input { return Input{SpeedKmh: 28, LipM: 1.8, GapM: 4.5, SlopeDeg: 30, Jumps: 4} }

func parseInput(data []byte) Input {
	inp := demoInput()
	_ = json.Unmarshal(data, &inp)
	return inp
}

func (r Report) JSON() string {
	items := ""
	for i, f := range r.Features {
		if i > 0 {
			items += ","
		}
		items += fmt.Sprintf(`{"k":%q,"detail":%q}`, f.K, f.Detail)
	}
	return fmt.Sprintf(`{"metrics":[{"k":"flight","v":"%.2f m"},{"k":"margin","v":"%+.2f m"},{"k":"airtime","v":"%.2f s"},{"k":"peak","v":"%.2f m"}],"rows":[{"k":"required_speed","v":"%.1f km/h"},{"k":"line_total","v":"%.2f m"},{"k":"slope","v":"%.0f°"},{"k":"verdict","v":"@rec_%s"}],"hero":{"values":[%.3f,%.3f]},"items":[%s]}`,
		r.Flight, r.Margin, r.Airtime, r.Peak, r.RequiredSpeed, r.LineTotal, r.Slope, r.Verdict, r.Flight, r.Gap, items)
}

func printReport(r Report) {
	for _, f := range r.Features {
		fmt.Printf("%-10s flight %s\n", f.K, f.Detail)
	}
	fmt.Printf("flight %.2f m | margin %+.2f m | airtime %.2f s | peak %.2f m\n", r.Flight, r.Margin, r.Airtime, r.Peak)
	fmt.Printf("speed needed %.1f km/h | line air total %.2f m | slope %.0f deg | verdict: %s\n",
		r.RequiredSpeed, r.LineTotal, r.Slope, r.Verdict)
}
