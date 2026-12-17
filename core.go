package main

import (
	"errors"
	"math"
	"sort"
)

// ARA 1232 core: statistical process control (SPC) for factory quality.
type SPCInput struct {
	Measurements []float64 `json:"measurements"`
	USL          float64   `json:"usl"`
	LSL          float64   `json:"lsl"`
	Target       float64   `json:"target"`
}

type SPCResult struct {
	Agent         string    `json:"agent"`
	ReferenceDate string    `json:"referenceDate"`
	Count         int       `json:"count"`
	Mean          float64   `json:"mean"`
	StdDev        float64   `json:"stdDev"`
	Min           float64   `json:"min"`
	Max           float64   `json:"max"`
	UCL           float64   `json:"ucl"`
	LCL           float64   `json:"lcl"`
	USL           float64   `json:"usl"`
	LSL           float64   `json:"lsl"`
	Target        float64   `json:"target"`
	Cp            float64   `json:"cp"`
	Cpk           float64   `json:"cpk"`
	OutOfControl  []int     `json:"outOfControl"`
	OutOfSpec     int       `json:"outOfSpec"`
	Verdict       string    `json:"verdict"`
	Metrics       []float64 `json:"metrics"`
}

func r4(v float64) float64 { return math.Round(v*10000) / 10000 }

func computeSPC(in SPCInput) (SPCResult, error) {
	n := len(in.Measurements)
	if n < 3 || n > 10000 {
		return SPCResult{}, errors.New("expected 3..10000 measurements")
	}
	if in.USL <= in.LSL {
		return SPCResult{}, errors.New("usl must be greater than lsl")
	}
	sum := 0.0
	mn, mx := in.Measurements[0], in.Measurements[0]
	for _, v := range in.Measurements {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return SPCResult{}, errors.New("measurements must be finite")
		}
		sum += v
		mn = math.Min(mn, v)
		mx = math.Max(mx, v)
	}
	mean := sum / float64(n)
	ss := 0.0
	for _, v := range in.Measurements {
		ss += (v - mean) * (v - mean)
	}
	sd := math.Sqrt(ss / float64(n-1)) // sample standard deviation
	ucl, lcl := mean+3*sd, mean-3*sd
	out := []int{}
	outSpec := 0
	for i, v := range in.Measurements {
		if v > ucl || v < lcl {
			out = append(out, i)
		}
		if v > in.USL || v < in.LSL {
			outSpec++
		}
	}
	cp, cpk := 0.0, 0.0
	if sd > 0 {
		cp = (in.USL - in.LSL) / (6 * sd)
		cpk = math.Min(in.USL-mean, mean-in.LSL) / (3 * sd)
	}
	verdict := "capable"
	if len(out) > 0 || outSpec > 0 {
		verdict = "investigate: points out of control/spec"
	} else if cpk < 1.0 {
		verdict = "not capable (Cpk < 1.0)"
	} else if cpk < 1.33 {
		verdict = "marginal (Cpk < 1.33)"
	}
	sort.Ints(out)
	return SPCResult{Agent: "ara1232", ReferenceDate: "2026-12-17", Count: n, Mean: r4(mean), StdDev: r4(sd),
		Min: mn, Max: mx, UCL: r4(ucl), LCL: r4(lcl), USL: in.USL, LSL: in.LSL, Target: in.Target,
		Cp: r4(cp), Cpk: r4(cpk), OutOfControl: out, OutOfSpec: outSpec, Verdict: verdict,
		Metrics: []float64{r4(mean), r4(sd), r4(cpk), float64(len(out))}}, nil
}

var demoInput = SPCInput{
	Measurements: []float64{10.02, 9.98, 10.05, 10.01, 9.97, 10.03, 10.08, 9.99, 10.04, 10.0, 9.96, 10.06, 10.02, 10.11, 9.95, 10.03, 10.01, 9.99, 10.05, 10.0},
	USL:          10.15, LSL: 9.85, Target: 10.0,
}

func demoSPC() SPCResult { r, _ := computeSPC(demoInput); return r }
