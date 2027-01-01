package cli

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/skill"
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

			settingsByAgent, err := loadSettings(agents)
			if err != nil {
				return err
			}

			return printList(cmd.OutOrStdout(), agents, entries, c, settingsByAgent)
		},
	}
}

// printList は、entries を表にして w に書く。列は agents の順に並べる。
func printList(w io.Writer, agents []agent.Agent, entries []inventory.FoundSkill, c *catalog.Catalog, settingsByAgent map[string]settings) error {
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
			sk, ok := installedIn(e, a)
			state := mark(ok)
			if ok && settingsByAgent[a.ID].IsDisabled(sk) {
				state = "off"
			}
			fmt.Fprint(tw, "\t", state)
		}
		fmt.Fprintln(tw)
	}

	return tw.Flush()
}

// installedIn は、a に置かれているスキルを返す。a に置かれていなければ、2 つ目に false を返す。
func installedIn(found inventory.FoundSkill, a agent.Agent) (skill.Skill, bool) {
	for _, sk := range found.Installed {
		if sk.Agent.ID == a.ID {
			return sk.Skill, true
		}
	}
	return skill.Skill{}, false
}

func mark(ok bool) string {
	if ok {
		return "yes"
	}

	return "-"
}
