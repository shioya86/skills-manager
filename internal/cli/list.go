package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "スキルの一覧を表示する",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			agents, entries, err := load()

			if err != nil {
				return err
			}

			path, err := catalogPath()
			if err != nil {
				return err
			}
			c, err := catalog.Load(path)
			if err != nil {
				return err
			}

			settingsPath, err := claudeSettingsPath()
			if err != nil {
				return err
			}
			settings, err := claudecode.Load(settingsPath)
			if err != nil {
				return err
			}

			return printList(cmd.OutOrStdout(), agents, entries, c, settings)
		},
	}
}

// printList は、entries を表にして w に書く。列は agents の順に並べる。
func printList(w io.Writer, agents []agent.Agent, entries []inventory.FoundSkill, c *catalog.Catalog, settings *claudecode.Settings) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)

	fmt.Fprint(tw, "NAME\tmanaged")
	for _, a := range agents {
		fmt.Fprint(tw, "\t", a.ID)
	}
	fmt.Fprintln(tw)

	for _, e := range entries {
		_, managed := c.Skills[e.Name]
		fmt.Fprint(tw, e.Name, "\t", mark(managed))
		for _, a := range agents {
			_, ok := e.ByAgent[a.ID]
			state := mark(ok)
			if ok && a.ID == agent.IDClaudeCode && settings.Disabled(e.Name) {
				state = "off"
			}
			fmt.Fprint(tw, "\t", state)
		}
		fmt.Fprintln(tw)
	}

	return tw.Flush()
}

func mark(ok bool) string {
	if ok {
		return "yes"
	}

	return "-"
}
