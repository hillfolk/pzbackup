package cmd

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/hillfolk/pzbackup/app/handler"
	"github.com/hillfolk/pzbackup/internal/backup"
	"github.com/hillfolk/pzbackup/internal/zomboid"
)

var assumeYes bool

var restoreCmd = &cobra.Command{
	Use:   "restore <backup-id | Mode/World>",
	Short: "Restore a backup over its world (close the game first)",
	Long: `Restore a backup. Pass a backup ID from 'pzbackup list', or just
"<Mode>/<World>" to restore that world's newest backup.

The current save is first backed up with the "pre-restore" tag, so a restore
can itself be undone. Project Zomboid must NOT be running: the game would
overwrite the restored files with its in-memory state on its next save.`,
	Args: cobra.ExactArgs(1),
	RunE: func(_ *cobra.Command, args []string) error {
		ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
		defer cancel()

		store := backup.NewStore(destDir)
		b, err := store.Resolve(args[0])
		if err != nil {
			return err
		}
		mode, name, _ := strings.Cut(b.WorldID, "/")
		w := zomboid.World{Mode: mode, Name: name, Path: filepath.Join(savesDir, mode, name)}

		fmt.Fprintf(os.Stderr, "restore %s\n     -> %s\n", b.ID(), w.Path)
		fmt.Fprintln(os.Stderr, "Make sure Project Zomboid is closed. The current save will be backed up first.")
		if !assumeYes && !confirm("Continue? [y/N] ") {
			return errors.New("aborted")
		}

		h := &handler.RestoreHandler{Backup: b, World: w, Store: store}
		if err := runHandler(ctx, "Restoring "+b.WorldID, h); err != nil {
			return err
		}
		if h.SafetyBk != nil {
			fmt.Fprintf(os.Stderr, "previous save kept as %s\n", h.SafetyBk.ID())
		}
		fmt.Fprintln(os.Stderr, "restored.")
		return nil
	},
}

func confirm(prompt string) bool {
	fmt.Fprint(os.Stderr, prompt)
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

func init() {
	restoreCmd.Flags().BoolVarP(&assumeYes, "yes", "y", false, "skip the confirmation prompt")
	rootCmd.AddCommand(restoreCmd)
}
