package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type Row struct {
	Label  string  `json:"label"`
	Value  float64 `json:"value"`
	Status string  `json:"status"`
	Detail string  `json:"detail"`
}

type Result struct {
	Agent   string `json:"agent"`
	Rows    []Row  `json:"rows"`
	Summary string `json:"summary"`
	// domain totals
	Stops      int     `json:"stops"`
	Average    float64 `json:"average"`
	Accessible int     `json:"accessible"`
	Critical   int     `json:"critical"`
	Barriers   int     `json:"barriers"`
	Worst      string  `json:"worst"`
}

type Stop struct {
	Name     string  `json:"name"`
	GapCM    float64 `json:"gap_cm"`
	StepCM   float64 `json:"step_cm"`
	Ramp     bool    `json:"ramp"`
	Tactile  bool    `json:"tactile"`
	Audio    bool    `json:"audio"`
	Elevator bool    `json:"elevator"`
	Lighting int     `json:"lighting"`
}

type auditInput struct {
	Stops []Stop `json:"stops"`
}

// ScoreStop applies the explicit deduction table; returns score and barrier names.
func ScoreStop(s Stop) (int, []string) {
	score := 100
	var barriers []string
	deduct := func(points int, name string) {
		score -= points
		barriers = append(barriers, fmt.Sprintf("%s (-%d)", name, points))
	}
	switch {
	case s.GapCM > 10:
		deduct(30, "platform gap over 10 cm")
	case s.GapCM > 6:
		deduct(18, "platform gap over 6 cm")
	case s.GapCM > 4:
		deduct(8, "platform gap over 4 cm")
	}
	switch {
	case s.StepCM > 8:
		deduct(25, "step over 8 cm")
	case s.StepCM > 3:
		deduct(15, "step over 3 cm")
	case s.StepCM > 1:
		deduct(6, "step over 1 cm")
	}
	if !s.Ramp {
		deduct(15, "no ramp")
	}
	if !s.Tactile {
		deduct(10, "no tactile paving")
	}
	if !s.Audio {
		deduct(8, "no audio announcements")
	}
	if !s.Elevator {
		deduct(7, "no elevator")
	}
	if s.Lighting < 3 {
		deduct(5, "poor lighting")
	} else if s.Lighting == 3 {
		deduct(2, "dim lighting")
	}
	if score < 0 {
		score = 0
	}
	return score, barriers
}

func statusFor(score int) string {
	if score >= 80 {
		return "good"
	}
	if score >= 40 {
		return "warn"
	}
	return "bad"
}

func Analyze(data []byte) (Result, error) {
	var in auditInput
	if err := json.Unmarshal(data, &in); err != nil {
		return Result{}, err
	}
	if len(in.Stops) == 0 {
		return Result{}, fmt.Errorf("no stops provided")
	}
	res := Result{Agent: "ara1880", Stops: len(in.Stops)}
	total := 0
	type scored struct {
		stop     Stop
		score    int
		barriers []string
	}
	var all []scored
	for _, s := range in.Stops {
		score, barriers := ScoreStop(s)
		all = append(all, scored{s, score, barriers})
		total += score
		res.Barriers += len(barriers)
		if score >= 80 {
			res.Accessible++
		}
		if score < 40 {
			res.Critical++
		}
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score < all[j].score })
	res.Worst = all[0].stop.Name
	res.Average = float64(total) / float64(len(in.Stops))
	for _, sc := range all {
		detail := "no barriers found"
		if len(sc.barriers) > 0 {
			detail = strings.Join(sc.barriers, "; ")
		}
		res.Rows = append(res.Rows, Row{
			Label:  sc.stop.Name,
			Value:  float64(sc.score),
			Status: statusFor(sc.score),
			Detail: fmt.Sprintf("gap %.0f cm, step %.0f cm — %s", sc.stop.GapCM, sc.stop.StepCM, detail),
		})
	}
	res.Summary = fmt.Sprintf("%d stops · average score %.2f · %d accessible (>=80) · %d critical (<40) · %d barriers · repair first: %s",
		res.Stops, res.Average, res.Accessible, res.Critical, res.Barriers, res.Worst)
	return res, nil
}

const demoJSON = `{"stops": [{"name": "Central Platform", "gap_cm": 3, "step_cm": 1, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 5}, {"name": "Riverside", "gap_cm": 9, "step_cm": 6, "ramp": false, "tactile": true, "audio": false, "elevator": false, "lighting": 3}, {"name": "Old Town", "gap_cm": 14, "step_cm": 12, "ramp": false, "tactile": false, "audio": false, "elevator": false, "lighting": 2}, {"name": "University", "gap_cm": 5, "step_cm": 2, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 4}, {"name": "Market Square", "gap_cm": 7, "step_cm": 4, "ramp": true, "tactile": false, "audio": true, "elevator": false, "lighting": 4}, {"name": "Airport Link", "gap_cm": 2, "step_cm": 0, "ramp": true, "tactile": true, "audio": true, "elevator": true, "lighting": 5}]}`

func DemoResult() Result {
	res, err := Analyze([]byte(demoJSON))
	if err != nil {
		panic(err)
	}
	return res
}

func DemoText() string {
	res := DemoResult()
	var b strings.Builder
	b.WriteString("ARA 1880 — Public Transit Accessibility Audit (demo, 2026-12-18)\n")
	for _, r := range res.Rows {
		fmt.Fprintf(&b, "- %-18s score %5.0f  %-5s %s\n", r.Label, r.Value, r.Status, r.Detail)
	}
	b.WriteString(res.Summary + "\n")
	return b.String()
}
