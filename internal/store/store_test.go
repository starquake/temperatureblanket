package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/starquake/temperatureblanket/internal/store"
)

func open(t *testing.T) *store.Store {
	t.Helper()

	db, err := store.Open(t.Context(), filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = db.Close() })

	return db
}

func TestTicks(t *testing.T) {
	t.Parallel()

	db, ctx, now := open(t), t.Context(), time.Now()
	if err := db.SaveTemps(ctx, map[string]float64{"2027-01-02": 6, "2027-01-01": 3, "2026-12-31": 9}); err != nil {
		t.Fatal(err)
	}

	// One day that doesn't exist: none is ticked.
	if err := db.SetDone(ctx, []string{"2027-01-01", "2027-05-01"}, true, now); !errors.Is(err, store.ErrNoDay) {
		t.Errorf("tick an unknown day: %v, want ErrNoDay", err)
	}

	check := func(when string, first, second store.Day) {
		t.Helper()

		days, err := db.Days(ctx, "2027-01-01", "2027-12-31")
		if err != nil {
			t.Fatal(err)
		}

		if len(days) != 2 || days[0] != first || days[1] != second {
			t.Errorf("%s: %+v", when, days)
		}
	}
	check("after a refused tick", store.Day{Date: "2027-01-01", Temp: 3}, store.Day{Date: "2027-01-02", Temp: 6})

	if err := db.SetDone(ctx, []string{"2027-01-01"}, true, now); err != nil {
		t.Fatal(err)
	}

	// A ticked day keeps the temperature it was made with.
	if err := db.SaveTemps(ctx, map[string]float64{"2027-01-01": 5, "2027-01-02": 7}); err != nil {
		t.Fatal(err)
	}

	check("after a correction", store.Day{Date: "2027-01-01", Temp: 3, Done: true}, store.Day{Date: "2027-01-02", Temp: 7})
}

func TestSessions(t *testing.T) {
	t.Parallel()

	db, ctx, now := open(t), t.Context(), time.Now()
	if err := db.AddSession(ctx, "token", now, now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}

	has := func(token string, at time.Time) bool {
		t.Helper()

		ok, err := db.HasSession(ctx, token, at)
		if err != nil {
			t.Fatal(err)
		}

		return ok
	}

	if !has("token", now) || has("other", now) || has("token", now.Add(2*time.Hour)) {
		t.Error("only a known login that hasn't expired is valid")
	}

	if err := db.DeleteSession(ctx, "token"); err != nil {
		t.Fatal(err)
	}

	if has("token", now) {
		t.Error("still logged in after logging out")
	}
}

func TestCheckRefusesDamage(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "broken.sqlite")
	if err := os.WriteFile(path, []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := store.Check(t.Context(), path); err == nil {
		t.Error("a broken file passed the check")
	}
}
