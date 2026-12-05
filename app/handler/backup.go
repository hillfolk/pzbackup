// Package handler holds the work behind each subcommand. Handlers only talk to
// progress.Reporter, so the same code drives the TUI and plain/daemon output.
package handler

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/hillfolk/pzbackup/internal/archive"
	"github.com/hillfolk/pzbackup/internal/backup"
	"github.com/hillfolk/pzbackup/internal/progress"
	"github.com/hillfolk/pzbackup/internal/zomboid"
)

// BackupHandler backs up every world whose fingerprint changed since its last
// backup, then applies the retention policy.
type BackupHandler struct {
	SavesDir string
	Store    *backup.Store
	Keep     int           // retention: passed to backup.SelectPrunable
	Quiet    time.Duration // skip worlds modified more recently than this
	Force    bool          // back up even if unchanged
	Log      io.Writer     // one-line status messages (skips etc.); may be nil

	now func() time.Time
}

// Result summarizes one Handle run (useful for the watch loop and tests).
type Result struct {
	BackedUp []backup.Backup
	Skipped  int
	Pruned   int
}

// ErrChangedDuringBackup means the game wrote to the world while we were
// zipping it; the partial zip is discarded and the next run retries.
var ErrChangedDuringBackup = errors.New("save changed while zipping (game is saving?); will retry")

func (h *BackupHandler) Handle(ctx context.Context, r progress.Reporter) error {
	_, err := h.Run(ctx, r)
	return err
}

func (h *BackupHandler) Run(ctx context.Context, r progress.Reporter) (Result, error) {
	defer r.Done()
	var res Result
	if h.now == nil {
		h.now = time.Now
	}

	worlds, err := zomboid.Discover(h.SavesDir)
	if err != nil {
		r.Fail(err)
		return res, err
	}
	state, err := h.Store.LoadState()
	if err != nil {
		r.Fail(err)
		return res, err
	}

	var errs []error
	for _, w := range worlds {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		fp, err := zomboid.Scan(w.Path)
		if err != nil {
			h.logf("skip %s: %v", w.ID(), err)
			res.Skipped++
			continue
		}
		if !h.Force && fp.Equal(state[w.ID()]) {
			res.Skipped++
			continue
		}
		if h.Quiet > 0 && h.now().Sub(fp.ModTime) < h.Quiet {
			h.logf("skip %s: modified %s ago, waiting for it to settle", w.ID(), h.now().Sub(fp.ModTime).Round(time.Second))
			res.Skipped++
			continue
		}

		b, err := h.backupWorld(ctx, r, w, fp)
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return res, err
			}
			errs = append(errs, fmt.Errorf("%s: %w", w.ID(), err))
			continue
		}
		res.BackedUp = append(res.BackedUp, b)
		state[w.ID()] = fp
		if err := h.Store.SaveState(state); err != nil {
			errs = append(errs, err)
		}
		res.Pruned += h.prune(w.ID())
	}
	return res, errors.Join(errs...)
}

func (h *BackupHandler) backupWorld(ctx context.Context, r progress.Reporter, w zomboid.World, before zomboid.Fingerprint) (backup.Backup, error) {
	r.StartStep(w.ID(), before.Files)
	b, err := h.Store.Create(ctx, w, "", r.Advance)
	if err != nil {
		r.Fail(err)
		return b, err
	}
	// Consistency check: if the folder changed under us, the zip may mix old
	// and new chunk files. Throw it away rather than keep a corrupt backup.
	after, err := zomboid.Scan(w.Path)
	if err != nil || !after.Equal(before) {
		_ = h.Store.Delete(b)
		r.Fail(ErrChangedDuringBackup)
		return b, ErrChangedDuringBackup
	}
	r.CompleteStep()
	h.logf("backed up %s -> %s (%s)", w.ID(), b.Path, HumanSize(b.Size))
	return b, nil
}

func (h *BackupHandler) prune(worldID string) int {
	all, err := h.Store.List(worldID)
	if err != nil {
		h.logf("prune %s: %v", worldID, err)
		return 0
	}
	n := 0
	for _, b := range backup.SelectPrunable(all, h.Keep) {
		if err := h.Store.Delete(b); err != nil {
			h.logf("prune %s: %v", b.ID(), err)
			continue
		}
		n++
	}
	return n
}

func (h *BackupHandler) logf(format string, args ...any) {
	if h.Log != nil {
		fmt.Fprintf(h.Log, format+"\n", args...)
	}
}

// RestoreHandler extracts a backup over a world, after taking a safety backup
// of the current state.
type RestoreHandler struct {
	Backup   backup.Backup
	World    zomboid.World // target (may not exist on disk yet)
	Store    *backup.Store
	SafetyBk *backup.Backup // filled in with the pre-restore backup, if taken
}

func (h *RestoreHandler) Handle(ctx context.Context, r progress.Reporter) error {
	defer r.Done()

	if _, err := zomboid.Scan(h.World.Path); err == nil {
		n, _ := archive.CountFiles(h.World.Path)
		r.StartStep("safety backup", n)
		sb, err := h.Store.Create(ctx, h.World, backup.TagPreRestore, r.Advance)
		if err != nil {
			r.Fail(err)
			return fmt.Errorf("safety backup failed, not restoring: %w", err)
		}
		h.SafetyBk = &sb
		r.CompleteStep()
	}

	n, err := archive.FileCount(h.Backup.Path)
	if err != nil {
		r.Fail(err)
		return err
	}
	r.StartStep("restore", n)
	if err := backup.RestoreInto(ctx, h.Backup, h.World.Path, r.Advance); err != nil {
		r.Fail(err)
		return err
	}
	r.CompleteStep()
	return nil
}

// HumanSize formats bytes as e.g. "271.4 MB".
func HumanSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
