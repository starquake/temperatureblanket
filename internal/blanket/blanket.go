// Package blanket holds the rules of the blanket: which days it covers and
// which yarn belongs to which mean temperature.
package blanket

import (
	"math"
	"time"
	_ "time/tzdata" // the container image has no time zone database
)

const (
	// DateFormat is how days are written in the database and the API.
	DateFormat = "2006-01-02"

	// bandWidth is the size of one temperature step in degrees Celsius.
	bandWidth = 4
	// dayReadyHour is the local hour from which yesterday's mean is fetched.
	dayReadyHour = 5
)

// Yarn is one colour of the blanket, for temperatures from Min up to the next.
type Yarn struct {
	Name string   `json:"name"`
	Code string   `json:"code"`
	Hex  string   `json:"hex"`
	Min  *float64 `json:"min"` // nil: everything below the next band
}

func degrees(v float64) *float64 { return &v }

// Yarns are the Stylecraft Special DK shades from cold to warm. The colours
// were measured from the shop's photos.
var Yarns = []Yarn{
	{"Emperor", "1425", "#301736", nil},
	{"Plum", "1061", "#882f5c", degrees(0)},
	{"Magenta", "1084", "#cf5bb3", degrees(4)},
	{"Fondant", "1241", "#f584a6", degrees(8)},
	{"Shrimp", "1132", "#f76662", degrees(12)},
	{"Clementine", "1853", "#f98b2a", degrees(16)},
	{"Saffron", "1081", "#f8b44c", degrees(20)},
	{"Lemon", "1020", "#f0e49e", degrees(24)},
}

// Band returns the index in Yarns for a mean temperature. A temperature on a
// boundary belongs to the warmer yarn.
func Band(temp float64) int {
	if temp < 0 {
		return 0
	}

	return min(int(math.Floor(temp/bandWidth))+1, len(Yarns)-1)
}

// Location is the time zone the days are counted in.
func Location() *time.Location {
	loc, err := time.LoadLocation("Europe/Amsterdam")
	if err != nil {
		panic(err) // embedded by time/tzdata
	}

	return loc
}

// YearAt is the year to show at now: the blanket's own year, and the year before
// it until then, to practise with. A finished blanket stays.
func YearAt(year int, now time.Time) int {
	if now.In(Location()).Year() < year {
		return year - 1
	}

	return year
}

// LastReady returns the last day of the year whose mean temperature can be
// known at now, and false when the year has no such day yet.
func LastReady(year int, now time.Time) (time.Time, bool) {
	local := now.In(Location()).Add(-dayReadyHour * time.Hour)
	last := time.Date(local.Year(), local.Month(), local.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -1)

	if end := End(year); last.After(end) {
		last = end
	}

	return last, !last.Before(Start(year))
}

// Start is the first day of the blanket.
func Start(year int) time.Time { return time.Date(year, time.January, 1, 0, 0, 0, 0, time.UTC) }

// End is the last day of the blanket.
func End(year int) time.Time { return time.Date(year, time.December, 31, 0, 0, 0, 0, time.UTC) }
