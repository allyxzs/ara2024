package main

import (
	"fmt"
	"math"
	"strings"
)

// Item is one in-pipe inspection robot run.
type Item struct {
	Name        string  `json:"name"`
	DiameterMM  float64 `json:"diameter_mm"`
	DistanceM   float64 `json:"distance_m"`
	LeakLPM     float64 `json:"leak_lpm"`
	BlockagePct float64 `json:"blockage_pct"`
	PressureBar float64 `json:"pressure_bar"`
}

// Result is the evaluated run: condition score, leak per hour, travel minutes.
type Result struct {
	Name      string  `json:"name"`
	Score     float64 `json:"score"`
	Band      string  `json:"band"`
	Primary   float64 `json:"primary"`
	Secondary float64 `json:"secondary"`
	Note      string  `json:"note"`
}

type Summary struct {
	Count    int     `json:"count"`
	AvgScore float64 `json:"avg_score"`
	Alerts   int     `json:"alerts"`
	Worst    string  `json:"worst"`
}

type Payload struct {
	Items   []Result `json:"items"`
	Summary Summary  `json:"summary"`
}

var demoItems = []Item{
	{Name: "Water Main A", DiameterMM: 800, DistanceM: 1240, LeakLPM: 2.5, BlockagePct: 12, PressureBar: 6.2},
	{Name: "Gas Feeder 7", DiameterMM: 400, DistanceM: 860, LeakLPM: 0.8, BlockagePct: 4, PressureBar: 11.5},
	{Name: "Sewer Trunk 3", DiameterMM: 1200, DistanceM: 2100, LeakLPM: 6.0, BlockagePct: 38, PressureBar: 2.1},
	{Name: "Oil Lateral 2", DiameterMM: 300, DistanceM: 540, LeakLPM: 4.2, BlockagePct: 18, PressureBar: 14.0},
	{Name: "Cooling Loop", DiameterMM: 600, DistanceM: 980, LeakLPM: 0.3, BlockagePct: 7, PressureBar: 5.4},
}

func clamp(v float64) float64 { return math.Max(0, math.Min(100, v)) }

func band(score float64) string {
	switch {
	case score >= 80:
		return "good"
	case score >= 60:
		return "watch"
	case score >= 40:
		return "alert"
	default:
		return "critical"
	}
}

// Evaluate scores each run: leaks, blockage and over-pressure hurt the score;
// bigger pipes let the crawler travel faster.
func Evaluate(items []Item) []Result {
	out := make([]Result, 0, len(items))
	for _, it := range items {
		severity := it.LeakLPM*6 + it.BlockagePct*0.7 + math.Max(0, it.PressureBar-8)*4
		score := clamp(100 - severity)
		speed := 12.0 // m/min in small pipes
		if it.DiameterMM >= 600 {
			speed = 18
		}
		travel := 0.0
		if speed > 0 {
			travel = it.DistanceM / speed
		}
		note := "monitor"
		switch {
		case it.LeakLPM >= 4:
			note = "repair leak first"
		case it.BlockagePct >= 30:
			note = "jetting / cleaning pass"
		case it.PressureBar > 10:
			note = "check pressure rating"
		}
		score = math.Round(score*100) / 100
		out = append(out, Result{Name: it.Name, Score: score, Band: band(score),
			Primary: math.Round(it.LeakLPM*60*100) / 100,
			Secondary: math.Round(travel*100) / 100, Note: note})
	}
	return out
}

func Summarize(results []Result) Summary {
	s := Summary{Count: len(results), Worst: "-"}
	if len(results) == 0 {
		return s
	}
	total, worst := 0.0, math.Inf(1)
	for _, r := range results {
		total += r.Score
		if r.Band == "alert" || r.Band == "critical" {
			s.Alerts++
		}
		if r.Score < worst {
			worst, s.Worst = r.Score, r.Name
		}
	}
	s.AvgScore = math.Round(total/float64(len(results))*100) / 100
	return s
}

func MakePayload(items []Item) Payload {
	results := Evaluate(items)
	if results == nil {
		results = []Result{}
	}
	return Payload{Items: results, Summary: Summarize(results)}
}

func DemoPayload() Payload { return MakePayload(demoItems) }

func DemoText() string {
	p := DemoPayload()
	var b strings.Builder
	fmt.Fprintf(&b, "ARA 2024 — Pipeline Robot Notebook (demo, 2026-12-18)\n")
	for _, r := range p.Items {
		fmt.Fprintf(&b, "- %-18s score %6.1f  %-8s leak (l/h) %7.1f  travel (min) %7.1f  %s\n",
			r.Name, r.Score, r.Band, r.Primary, r.Secondary, r.Note)
	}
	fmt.Fprintf(&b, "%d items · avg score %.1f · %d alerts · worst %s",
		p.Summary.Count, p.Summary.AvgScore, p.Summary.Alerts, p.Summary.Worst)
	return b.String()
}
