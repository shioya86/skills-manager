package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newEnableCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "enable <スキル名>",
		Short: "スキルをオンに戻す",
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

			if err := enable(agents, found); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s をオンにしました（%s）\n", found.Name, joinIDs(agents))
			return err
		},
	}
}

// enable は、agents の設定で、スキルをオンに戻す。
func enable(agents []agent.Agent, found inventory.FoundSkill) error {
	for _, a := range agents {
		sk := found.ByAgent[a.ID]
		s, err := loadSettings(a)
		if err != nil {
			return err
		}
		if !s.IsDisabled(sk) {
			continue
		}

		s.Enable(sk)
		if err := s.Save(a.ConfigDir); err != nil {
			return err
		}
	}
	return nil
}
