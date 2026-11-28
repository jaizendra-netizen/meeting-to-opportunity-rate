// Package mtor reports the meeting-to-opportunity rate per lead source, with a 95% Wilson range.
package mtor

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Source is one row of the report.
type Source struct {
	Name          string
	Meetings      int
	Opportunities int
	Rate          float64
	Low, High     float64 // 95% Wilson score interval
}

// Wilson returns the 95% Wilson score interval for k successes in n trials.
func Wilson(k, n int) (float64, float64) {
	if n == 0 {
		return 0, 0
	}
	const z = 1.959964
	p := float64(k) / float64(n)
	nn := float64(n)
	den := 1 + z*z/nn
	centre := (p + z*z/(2*nn)) / den
	half := z * math.Sqrt(p*(1-p)/nn+z*z/(4*nn*nn)) / den
	return math.Max(0, centre-half), math.Min(1, centre+half)
}

func fill(s *Source) {
	if s.Meetings > 0 {
		s.Rate = float64(s.Opportunities) / float64(s.Meetings)
	}
	s.Low, s.High = Wilson(s.Opportunities, s.Meetings)
}

// FromCSV reads the columns source, meetings_held, opportunities. Rows of one source are added together.
func FromCSV(r io.Reader) ([]Source, error) {
	rec, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rec) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	col := map[string]int{}
	for i, h := range rec[0] {
		col[strings.TrimSpace(h)] = i
	}
	for _, need := range []string{"source", "meetings_held", "opportunities"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("missing column: %s", need)
		}
	}
	by := map[string]*Source{}
	for _, row := range rec[1:] {
		name := strings.TrimSpace(row[col["source"]])
		m, e1 := strconv.Atoi(strings.TrimSpace(row[col["meetings_held"]]))
		o, e2 := strconv.Atoi(strings.TrimSpace(row[col["opportunities"]]))
		if e1 != nil || e2 != nil || m < 0 || o < 0 || o > m {
			return nil, fmt.Errorf("bad counts for source %q (opportunities cannot exceed meetings)", name)
		}
		s := by[name]
		if s == nil {
			s = &Source{Name: name}
			by[name] = s
		}
		s.Meetings += m
		s.Opportunities += o
	}
	out := make([]Source, 0, len(by))
	for _, s := range by {
		fill(s)
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Rate != out[j].Rate {
			return out[i].Rate > out[j].Rate
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// Render prints the table with an overall row.
func Render(src []Source) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-18s %9s %6s %7s   %s\n", "source", "meetings", "opps", "rate", "95% range")
	t := Source{Name: "ALL"}
	for _, s := range src {
		fmt.Fprintf(&b, "%-18s %9d %6d %6.1f%%   %.1f%% to %.1f%%\n", s.Name, s.Meetings, s.Opportunities, s.Rate*100, s.Low*100, s.High*100)
		t.Meetings += s.Meetings
		t.Opportunities += s.Opportunities
	}
	fill(&t)
	fmt.Fprintf(&b, "%-18s %9d %6d %6.1f%%   %.1f%% to %.1f%%\n", t.Name, t.Meetings, t.Opportunities, t.Rate*100, t.Low*100, t.High*100)
	return b.String()
}
