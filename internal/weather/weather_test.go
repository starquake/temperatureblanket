package weather_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/starquake/temperatureblanket/internal/store"
	"github.com/starquake/temperatureblanket/internal/weather"
)

func TestUpdate(t *testing.T) {
	t.Parallel()

	temp, down := "5.0", false

	var asked []string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if down {
			http.Error(w, "down", http.StatusBadGateway)

			return
		}

		if r.FormValue("latitude") != "52.10" || r.FormValue("longitude") != "5.18" {
			t.Errorf("asked for another place: %s", r.URL.RawQuery)
		}

		from, _ := time.Parse("2006-01-02", r.FormValue("start_date"))
		to, _ := time.Parse("2006-01-02", r.FormValue("end_date"))
		asked = append(asked, r.FormValue("start_date")+"/"+r.FormValue("end_date"))

		var days, temps []string
		for d := from; !d.After(to); d = d.AddDate(0, 0, 1) {
			days = append(days, `"`+d.Format("2006-01-02")+`"`)
			temps = append(temps, temp)
		}

		_, _ = fmt.Fprintf(w, `{"daily":{"time":[%s],"temperature_2m_mean":[%s]}}`, strings.Join(days, ","), strings.Join(temps, ","))
	}))
	defer srv.Close()

	ctx := t.Context()

	db, err := store.Open(ctx, filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	u := &weather.Updater{Client: &weather.Client{HTTP: srv.Client(), URL: srv.URL, Latitude: "52.10", Longitude: "5.18"}, Store: db, Year: 2027}
	at := func(day int) time.Time { return time.Date(2027, 1, day, 9, 0, 0, 0, time.UTC) }

	update := func(day int) {
		t.Helper()

		if err := u.Update(ctx, at(day)); err != nil {
			t.Fatal(err)
		}
	}

	update(1) // nothing ready on new year's day
	update(3)
	update(3) // complete: doesn't ask again

	if err := db.SetDone(ctx, []string{"2027-01-01"}, true, at(3)); err != nil {
		t.Fatal(err)
	}

	temp, down = "9.0", true
	if err := u.Update(ctx, at(20)); err == nil {
		t.Error("no error while open-meteo is down")
	}

	temp, down = "null", false
	update(20)

	temp = "9.0"
	update(20) // catches up every day missed

	if got, want := strings.Join(asked, " "), "2027-01-01/2027-01-02 2027-01-03/2027-01-19 2027-01-03/2027-01-19"; got != want {
		t.Errorf("asked %s, want %s", got, want)
	}

	temp = "7.0"
	update(21)

	days, err := db.Days(ctx, "2027-01-01", "2027-12-31")
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != 20 || days[0].Temp != 5 || days[10].Temp != 9 || days[19].Temp != 7 {
		t.Errorf("days = %+v", days)
	}

	// A ticked day keeps its temperature, an unticked one follows a correction.
	if err := db.SaveTemps(ctx, map[string]float64{"2027-01-01": 1, "2027-01-02": 1}); err != nil {
		t.Fatal(err)
	}

	if days, _ = db.Days(ctx, "2027-01-01", "2027-01-02"); days[0].Temp != 5 || days[1].Temp != 1 {
		t.Errorf("after correction: %+v", days)
	}
}
