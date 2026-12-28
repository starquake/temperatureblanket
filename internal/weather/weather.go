// Package weather gets daily mean temperatures from Open-Meteo.
package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"github.com/starquake/temperatureblanket/internal/blanket"
	"github.com/starquake/temperatureblanket/internal/store"
)

const (
	// URL is Open-Meteo's archive.
	URL = "https://archive-api.open-meteo.com/v1/archive"

	// settleDays is how long an unticked day still follows corrections.
	settleDays = 7
)

// Client asks Open-Meteo.
type Client struct {
	HTTP *http.Client
	URL  string
	// Latitude and Longitude are the blanket's place, in degrees.
	Latitude, Longitude string
}

// Means returns the mean temperature per day. Days without one yet are left out.
func (c *Client) Means(ctx context.Context, from, to time.Time) (map[string]float64, error) {
	query := url.Values{
		"latitude": {c.Latitude}, "longitude": {c.Longitude}, "timezone": {"Europe/Amsterdam"},
		"daily":      {"temperature_2m_mean"},
		"start_date": {from.Format(blanket.DateFormat)}, "end_date": {to.Format(blanket.DateFormat)},
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.URL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}

	res, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("ask open-meteo: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("open-meteo answered %s", res.Status)
	}

	var body struct {
		Daily struct {
			Time []string   `json:"time"`
			Mean []*float64 `json:"temperature_2m_mean"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("read open-meteo's answer: %w", err)
	}

	if len(body.Daily.Time) != len(body.Daily.Mean) {
		return nil, fmt.Errorf("open-meteo sent %d days and %d temperatures", len(body.Daily.Time), len(body.Daily.Mean))
	}

	means := map[string]float64{}

	for i, day := range body.Daily.Time {
		if mean := body.Daily.Mean[i]; mean != nil {
			means[day] = *mean
		}
	}

	return means, nil
}

// Updater keeps the store's temperatures up to date.
type Updater struct {
	Client *Client
	Store  *store.Store
	Year   int // of the blanket; see blanket.YearAt

	refreshed string // the last ready day at the last complete refresh
}

// Update fetches missing days, and once a day the recent ones again. It does
// nothing when everything is in, so it can be called often.
func (u *Updater) Update(ctx context.Context, now time.Time) error {
	year := blanket.YearAt(u.Year, now)

	last, ok := blanket.LastReady(year, now)
	if !ok {
		return nil
	}

	start := blanket.Start(year)

	days, err := u.Store.Days(ctx, start.Format(blanket.DateFormat), last.Format(blanket.DateFormat))
	if err != nil {
		return err
	}

	missing := start
	for _, day := range days {
		if day.Date != missing.Format(blanket.DateFormat) {
			break
		}

		missing = missing.AddDate(0, 0, 1)
	}

	complete := missing.After(last)
	if complete && u.refreshed == last.Format(blanket.DateFormat) {
		return nil
	}

	from := last.AddDate(0, 0, 1-settleDays)
	if missing.Before(from) {
		from = missing
	}

	if from.Before(start) {
		from = start
	}

	means, err := u.Client.Means(ctx, from, last)
	if err != nil {
		return err
	}

	if err := u.Store.SaveTemps(ctx, means); err != nil {
		return err
	}

	slog.InfoContext(ctx, "temperatures updated", "from", from.Format(blanket.DateFormat), "days", len(means))

	if _, ok := means[last.Format(blanket.DateFormat)]; ok {
		u.refreshed = last.Format(blanket.DateFormat)
	}

	return nil
}
