package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return newSwitchCommand("disable", "オフ", disable)
}

func newEnableCommand() *cobra.Command {
	return newSwitchCommand("enable", "オン", enable)
}

func newSwitchCommand(use, state string, change func(agent.Agent, skill.Skill) error) *cobra.Command {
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
				if err := change(a, found.ByAgent[a.ID]); err != nil {
					return err
				}
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を%sにしました（%s）\n", found.Name, state, joinIDs(agents))
			return err
		},
	}
}

// disable は、エージェントの設定で、スキルをオフにする。
func disable(a agent.Agent, sk skill.Skill) error {
	s, err := loadSettings(a)
	if err != nil {
		return err
	}
	if s.IsDisabled(sk) {
		return nil
	}

	s.Disable(sk)
	return s.Save(a.ConfigDir)
}

// enable は、エージェントの設定で、スキルをオンに戻す。
func enable(a agent.Agent, sk skill.Skill) error {
	s, err := loadSettings(a)
	if err != nil {
		return err
	}
	if !s.IsDisabled(sk) {
		return nil
	}

	s.Enable(sk)
	return s.Save(a.ConfigDir)
}
