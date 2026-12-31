package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "disable <スキル名>",
		Short: "スキルをオフにする",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			agents, skills, err := load()
			if err != nil {
				return err
			}
			found, err := find(skills, args[0])
			if err != nil {
				return err
			}
			agents = agentsWith(agents, found)

			if err := disable(agents, found); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s をオフにしました（%s）\n", found.Name, joinIDs(agents))
			return err
		},
	}
}

// disable は、agents の設定で、スキルをオフにする。
func disable(agents []agent.Agent, found inventory.FoundSkill) error {
	for _, a := range agents {
		sk := found.ByAgent[a.ID]
		s, err := loadSettings(a)
		if err != nil {
			return err
		}
		if s.IsDisabled(sk) {
			continue
		}

		s.Disable(sk)
		if err := s.Save(a.ConfigDir); err != nil {
			return err
		}
	}
	return nil
}
