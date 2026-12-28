// Package backup makes a daily snapshot of the database. The server's own
// nightly backup then copies the snapshots off the machine.
package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/starquake/temperatureblanket/internal/blanket"
	"github.com/starquake/temperatureblanket/internal/store"
)

const (
	prefix = "blanket-"
	suffix = ".sqlite"
	// The snapshot is due at 03:30, before zoot's restic run at 04:15.
	dueHour, dueMinute = 3, 30
)

// Backup writes snapshots to a folder and keeps the newest Keep.
type Backup struct {
	Store *store.Store
	Dir   string
	Keep  int
}

func (b *Backup) path(now time.Time) string {
	return filepath.Join(b.Dir, prefix+now.In(blanket.Location()).Format(blanket.DateFormat)+suffix)
}

// RunIfDue makes today's snapshot when it is past 03:30 and there is none yet,
// so a night that the app was down is made up for as soon as it runs.
func (b *Backup) RunIfDue(ctx context.Context, now time.Time) (bool, error) {
	local := now.In(blanket.Location())
	if local.Hour()*60+local.Minute() < dueHour*60+dueMinute {
		return false, nil
	}

	if _, err := os.Stat(b.path(now)); err == nil {
		return false, nil
	}

	return true, b.Run(ctx, now)
}

// Run makes today's snapshot, checks it, and removes the oldest ones.
func (b *Backup) Run(ctx context.Context, now time.Time) error {
	if err := os.MkdirAll(b.Dir, 0o700); err != nil {
		return fmt.Errorf("backup folder: %w", err)
	}

	tmp := filepath.Join(b.Dir, "snapshot.tmp")
	if err := os.RemoveAll(tmp); err != nil {
		return fmt.Errorf("remove old snapshot: %w", err)
	}
	defer func() { _ = os.Remove(tmp) }() // gone already when all went well

	if err := b.Store.Snapshot(ctx, tmp); err != nil {
		return err
	}

	if err := store.Check(ctx, tmp); err != nil {
		return fmt.Errorf("check snapshot: %w", err)
	}

	if err := os.Rename(tmp, b.path(now)); err != nil {
		return fmt.Errorf("keep snapshot: %w", err)
	}

	files, err := b.files()
	if err != nil {
		return err
	}

	for len(files) > b.Keep {
		if err := os.Remove(files[0]); err != nil {
			return fmt.Errorf("remove oldest snapshot: %w", err)
		}

		files = files[1:]
	}

	return nil
}

// Last returns the date of the newest snapshot, or "" without one.
func (b *Backup) Last() string {
	files, err := b.files()
	if err != nil || len(files) == 0 {
		return ""
	}

	name := filepath.Base(files[len(files)-1])

	return name[len(prefix) : len(name)-len(suffix)]
}

func (b *Backup) files() ([]string, error) {
	files, err := filepath.Glob(filepath.Join(b.Dir, prefix+"????-??-??"+suffix))
	if err != nil {
		return nil, fmt.Errorf("list snapshots: %w", err)
	}

	slices.Sort(files)

	return files, nil
}
