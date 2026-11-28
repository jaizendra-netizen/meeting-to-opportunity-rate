package mtor

import (
	"math"
	"strings"
	"testing"
)

const sample = `source,meetings_held,opportunities
outbound email,40,10
referral,10,6
outbound email,10,0
events,0,0
`

func TestRates(t *testing.T) {
	s, err := FromCSV(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	if len(s) != 3 || s[0].Name != "referral" || s[1].Name != "outbound email" || s[2].Name != "events" {
		t.Fatalf("order %+v", s)
	}
	if s[1].Meetings != 50 || s[1].Opportunities != 10 || math.Abs(s[1].Rate-0.2) > 1e-9 {
		t.Fatalf("outbound %+v", s[1])
	}
	if s[2].Rate != 0 || s[2].High != 0 {
		t.Fatalf("zero meetings %+v", s[2])
	}
}

func TestWilson(t *testing.T) {
	lo, hi := Wilson(10, 50)
	if math.Abs(lo-0.1124) > 0.002 || math.Abs(hi-0.3304) > 0.002 {
		t.Fatalf("wilson %v %v", lo, hi)
	}
	lo, hi = Wilson(0, 10)
	if lo != 0 || hi <= 0 || hi > 0.4 {
		t.Fatalf("zero successes %v %v", lo, hi)
	}
}

func TestErrors(t *testing.T) {
	for _, bad := range []string{
		"source,meetings_held\nA,1\n",
		"source,meetings_held,opportunities\nA,3,4\n",
		"source,meetings_held,opportunities\nA,x,1\n",
	} {
		if _, err := FromCSV(strings.NewReader(bad)); err == nil {
			t.Fatalf("not caught: %q", bad)
		}
	}
}
