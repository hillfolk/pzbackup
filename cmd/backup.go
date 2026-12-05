package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/hillfolk/pzbackup/app/handler"
	"github.com/hillfolk/pzbackup/internal/backup"
)

var (
	keep  int
	quiet time.Duration
	force bool
)

// addBackupFlags registers flags shared by `backup` and `watch`.
func addBackupFlags(c *cobra.Command) {
	c.Flags().IntVar(&keep, "keep", 10, "backups to keep per world (retention policy)")
	c.Flags().DurationVar(&quiet, "quiet", 10*time.Second, "skip worlds modified more recently than this (0 to disable)")
}

func newBackupHandler() *handler.BackupHandler {
	return &handler.BackupHandler{
		SavesDir: savesDir,
		Store:    backup.NewStore(destDir),
		Keep:     keep,
		Quiet:    quiet,
		Force:    force,
	}
}

var backupCmd = &cobra.Command{
	Use:   "backup",
	Short: "Back up every world that changed since its last backup, once",
	RunE: func(_ *cobra.Command, _ []string) error {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		h := newBackupHandler()
		if !useTUI() {
			h.Log = os.Stderr
		}
		var res handler.Result
		var runErr error
		err := runHandler(ctx, "Backing up Project Zomboid saves", handlerFunc(func(ctx context.Context, r reporter) error {
			res, runErr = h.Run(ctx, r)
			return runErr
		}))
		fmt.Fprintf(os.Stderr, "%d backed up, %d unchanged/skipped, %d pruned\n", len(res.BackedUp), res.Skipped, res.Pruned)
		for _, b := range res.BackedUp {
			fmt.Fprintf(os.Stderr, "  %s  %s\n", b.ID(), handler.HumanSize(b.Size))
		}
		return err
	},
}

func init() {
	addBackupFlags(backupCmd)
	backupCmd.Flags().BoolVar(&force, "force", false, "back up all worlds even if unchanged")
	rootCmd.AddCommand(backupCmd)
}
