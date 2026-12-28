package backup_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/starquake/temperatureblanket/internal/backup"
	"github.com/starquake/temperatureblanket/internal/store"
)

func TestBackupCanBeRestored(t *testing.T) {
	t.Parallel()

	ctx, dir := t.Context(), t.TempDir()

	db, err := store.Open(ctx, filepath.Join(dir, "live.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	if err := db.SaveTemps(ctx, map[string]float64{"2027-01-01": 3.5, "2027-01-02": 6}); err != nil {
		t.Fatal(err)
	}

	night := time.Date(2027, 1, 3, 2, 30, 0, 0, time.UTC) // 03:30 in the Netherlands
	if err := db.SetDone(ctx, []string{"2027-01-01"}, true, night); err != nil {
		t.Fatal(err)
	}

	b := &backup.Backup{Store: db, Dir: filepath.Join(dir, "backups"), Keep: 3}

	if ran, err := b.RunIfDue(ctx, night.Add(-time.Minute)); ran || err != nil {
		t.Fatalf("before 03:30: ran %v, %v", ran, err)
	}

	if ran, err := b.RunIfDue(ctx, night); !ran || err != nil {
		t.Fatalf("at 03:30: ran %v, %v", ran, err)
	}

	if ran, err := b.RunIfDue(ctx, night.Add(time.Hour)); ran || err != nil {
		t.Fatalf("second time that day: ran %v, %v", ran, err)
	}

	// Lose the tick, then restore: copy the snapshot to where the app looks.
	if err := db.SetDone(ctx, []string{"2027-01-01"}, false, night); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(dir, "backups", "blanket-2027-01-03.sqlite"))
	if err != nil {
		t.Fatal(err)
	}

	restored := filepath.Join(dir, "restored.sqlite")
	if err := os.WriteFile(restored, data, 0o600); err != nil {
		t.Fatal(err)
	}

	again, err := store.Open(ctx, restored)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()

	days, err := again.Days(ctx, "2027-01-01", "2027-12-31")
	if err != nil {
		t.Fatal(err)
	}

	if len(days) != 2 || !days[0].Done || days[0].Temp != 3.5 || days[1].Done {
		t.Errorf("restored days = %+v", days)
	}

	for i := 1; i <= 5; i++ {
		if _, err := b.RunIfDue(ctx, night.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}

	files, _ := filepath.Glob(filepath.Join(dir, "backups", "*"))
	if len(files) != 3 || b.Last() != "2027-01-08" {
		t.Errorf("kept %v, last %s", files, b.Last())
	}
}
