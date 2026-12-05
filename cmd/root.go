package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/hillfolk/pzbackup/internal/backup"
	"github.com/hillfolk/pzbackup/internal/zomboid"
)

var (
	savesDir string
	destDir  string
	noTUI    bool
)

var rootCmd = &cobra.Command{
	Use:   "pzbackup",
	Short: "Automatic Project Zomboid save backups",
	Long: `pzbackup backs up Project Zomboid save worlds as timestamped zip files.

  pzbackup watch            keep running and back up changed worlds periodically
  pzbackup backup           back up changed worlds once
  pzbackup list             show backups
  pzbackup restore <id>     restore a backup (close the game first!)

Saves are read from ~/Zomboid/Saves/<Mode>/<World> and backups are written to
~/Backup/Zomboid/<Mode>/<World>/<YYYYMMDD-HHMMSS>.zip by default.`,
	SilenceUsage: true,
}

func init() {
	defSaves, _ := zomboid.DefaultSavesDir()
	defDest, _ := backup.DefaultRoot()
	pf := rootCmd.PersistentFlags()
	pf.StringVar(&savesDir, "saves", defSaves, "Project Zomboid Saves directory")
	pf.StringVar(&destDir, "dest", defDest, "backup destination directory")
	pf.BoolVar(&noTUI, "no-tui", false, "force plain output (no TUI)")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
