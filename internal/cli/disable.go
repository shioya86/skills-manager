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
			found, agents, err := findSkill(args[0])
			if err != nil {
				return err
			}

			if err := disable(found, agents); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s をオフにしました（%s）\n", found.Name, joinIDs(agents))
			return err
		},
	}
}

// disable は、agents の設定で、スキルをオフにする。
func disable(found inventory.FoundSkill, agents []agent.Agent) error {
	// 読めない設定があるときに片方だけ変わらないよう、先に全部読む。
	settingsByAgent, err := loadSettings(agents)
	if err != nil {
		return err
	}

	for _, a := range agents {
		s, sk := settingsByAgent[a.ID], found.ByAgent[a.ID]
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
