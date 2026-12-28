package blanket_test

import (
	"testing"
	"time"

	"github.com/starquake/temperatureblanket/internal/blanket"
)

func TestBand(t *testing.T) {
	t.Parallel()

	for temp, want := range map[float64]string{
		-7.3: "Emperor", -0.1: "Emperor", 0: "Plum", 3.9: "Plum", 4: "Magenta", 8: "Fondant",
		11.9: "Fondant", 12: "Shrimp", 16: "Clementine", 20: "Saffron", 23.9: "Saffron", 24: "Lemon", 41: "Lemon",
	} {
		if got := blanket.Yarns[blanket.Band(temp)].Name; got != want {
			t.Errorf("Band(%v) = %s, want %s", temp, got, want)
		}
	}
}

func TestLastReady(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		now  string
		want string // empty: nothing ready
	}{
		"before the year":          {"2026-12-28T12:00:00Z", ""},
		"new year's day":           {"2027-01-01T12:00:00Z", ""},
		"january 2nd, too early":   {"2027-01-02T03:59:00Z", ""},
		"january 2nd, 05:00 local": {"2027-01-02T04:00:00Z", "2027-01-01"},
		"summer time, 05:00 local": {"2027-07-10T03:00:00Z", "2027-07-09"},
		"summer time, 04:59 local": {"2027-07-10T02:59:00Z", "2027-07-08"},
		"after the year":           {"2028-03-01T12:00:00Z", "2027-12-31"},
	} {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}

		last, ok := blanket.LastReady(2027, now)
		if got := last.Format(blanket.DateFormat); ok != (tc.want != "") || ok && got != tc.want {
			t.Errorf("%s: got %s, %v; want %q", name, got, ok, tc.want)
		}
	}
}

func TestYearAt(t *testing.T) {
	t.Parallel()

	for at, want := range map[string]int{
		"2026-12-28T12:00:00Z": 2026,
		"2026-12-31T22:59:59Z": 2026, // 23:59:59 in the Netherlands
		"2026-12-31T23:00:00Z": 2027, // midnight there
		"2028-02-01T12:00:00Z": 2027, // the finished blanket stays
	} {
		now, err := time.Parse(time.RFC3339, at)
		if err != nil {
			t.Fatal(err)
		}

		if got := blanket.YearAt(2027, now); got != want {
			t.Errorf("YearAt(2027, %s) = %d, want %d", at, got, want)
		}
	}
}
