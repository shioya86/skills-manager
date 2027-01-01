package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "disable <スキル名>",
		Short: "スキルをオフにする",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := findSkill(args[0])
			if err != nil {
				return err
			}

			if err := disable(found); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s をオフにしました（%s）\n", found.Name, joinIDs(installedAgents(found)))
			return err
		},
	}
}

// disable は、入っているすべてのエージェントの設定で、スキルをオフにする。
func disable(found inventory.FoundSkill) error {
	// 読めない設定があるときに片方だけ変わらないよう、先に全部読む。
	settingsByAgent, err := loadSettings(installedAgents(found))
	if err != nil {
		return err
	}

	for _, sk := range found.Installed {
		s := settingsByAgent[sk.Agent.ID]
		if s.IsDisabled(sk.Skill) {
			continue
		}

		s.Disable(sk.Skill)
		if err := s.Save(sk.Agent.ConfigDir); err != nil {
			return err
		}
	}
	return nil
}
