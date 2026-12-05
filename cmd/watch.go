package cmd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/hillfolk/pzbackup/app/handler"
	"github.com/hillfolk/pzbackup/internal/progress"
)

var interval time.Duration

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Keep running and back up changed worlds every --interval",
	Long: `Run in the foreground (start it alongside the game) and, every --interval,
back up each world whose files changed since its last backup.

A world that was written to within --quiet is skipped until the game finishes
saving, and a backup is discarded if the save changed while it was being
zipped; both are retried on the next tick. Stop with ctrl-c.`,
	RunE: func(_ *cobra.Command, _ []string) error {
		if interval <= 0 {
			return errors.New("--interval must be positive")
		}
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		h := newBackupHandler()
		h.Log = os.Stderr
		logf("watching %s every %s, backups -> %s (keep %d)", savesDir, interval, destDir, keep)

		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			tick(ctx, h)
			select {
			case <-ctx.Done():
				logf("stopped")
				return nil
			case <-ticker.C:
			}
		}
	},
}

// tick runs one backup pass. Errors are logged, never fatal: a daemon should
// survive a single failed pass (e.g. the game was mid-save).
func tick(ctx context.Context, h *handler.BackupHandler) {
	res, err := h.Run(ctx, silentReporter{})
	if err != nil && !errors.Is(err, context.Canceled) {
		logf("error: %v", err)
	}
	if len(res.BackedUp) > 0 || res.Pruned > 0 {
		logf("%d backed up, %d pruned", len(res.BackedUp), res.Pruned)
	}
}

func logf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "%s  %s\n", time.Now().Format("2006-01-02 15:04:05"), fmt.Sprintf(format, args...))
}

// silentReporter discards per-file progress; in watch mode the handler's Log
// lines are the useful output and a progress line per tick would be noise.
type silentReporter struct{}

var _ progress.Reporter = silentReporter{}

func (silentReporter) StartStep(string, int) {}
func (silentReporter) Advance()              {}
func (silentReporter) CompleteStep()         {}
func (silentReporter) Fail(error)            {}
func (silentReporter) Done()                 {}

func init() {
	addBackupFlags(watchCmd)
	watchCmd.Flags().DurationVar(&interval, "interval", 5*time.Minute, "how often to check for changed saves")
	rootCmd.AddCommand(watchCmd)
}
