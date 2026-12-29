package cli

import (
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "スキルの一覧を表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}

			agents := agent.Detect(home)
			entries, err := inventory.Collect(agents)
			if err != nil {
				return err
			}

			printList(cmd.OutOrStdout(), agents, entries)

			return nil
		},
	}
}

// printList は、entries を表にして w に書く。列は agents の順に並べる。
func printList(w io.Writer, agents []agent.Agent, entries []inventory.Entry) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprint(tw, "NAME")
	for _, a := range agents {
		fmt.Fprint(tw, "\t", a.ID)
	}
	fmt.Fprintln(tw)

	for _, e := range entries {
		fmt.Fprint(tw, e.Name)
		for _, a := range agents {
			mark := "-"
			if _, ok := e.ByAgent[a.ID]; ok {
				mark = "yes"
			}
			fmt.Fprint(tw, "\t", mark)
		}
		fmt.Fprintln(tw)
	}

	return tw.Flush()
}
