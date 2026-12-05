package cmd

import (
	"fmt"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/hillfolk/pzbackup/app/handler"
	"github.com/hillfolk/pzbackup/internal/backup"
)

var listCmd = &cobra.Command{
	Use:   "list [Mode/World]",
	Short: "List backups, newest first",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		world := ""
		if len(args) == 1 {
			world = args[0]
		}
		all, err := backup.NewStore(destDir).List(world)
		if err != nil {
			return err
		}
		out := cmd.OutOrStdout()
		if len(all) == 0 {
			fmt.Fprintf(out, "no backups in %s\n", destDir)
			return nil
		}
		tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "ID\tCREATED\tSIZE\tTAG")
		for _, b := range all {
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", b.ID(), b.Created.Format("2006-01-02 15:04:05"), handler.HumanSize(b.Size), b.Tag)
		}
		return tw.Flush()
	},
}

func init() { rootCmd.AddCommand(listCmd) }
