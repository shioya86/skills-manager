package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return newSwitchCommand("disable", "オフ", true)
}

func newEnableCommand() *cobra.Command {
	return newSwitchCommand("enable", "オン", false)
}

func newSwitchCommand(use, state string, disable bool) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <スキル名>",
		Short: "スキルを" + state + "にする",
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
			for _, a := range agents {
				if err := setDisabled(a, found.ByAgent[a.ID], disable); err != nil {
					return err
				}
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を%sにしました（%s）\n", found.Name, state, joinIDs(agents))
			return err
		},
	}
}

// setDisabled は、エージェントの設定で、スキルをオフかオンにする。もうその状態なら、何も書かない。
func setDisabled(a agent.Agent, sk skill.Skill, disable bool) error {
	s, err := loadSettings(a)
	if err != nil {
		return err
	}
	if s.IsDisabled(sk) == disable {
		return nil
	}

	if disable {
		s.Disable(sk)
	} else {
		s.Enable(sk)
	}
	return s.Save(a.ConfigDir)
}
