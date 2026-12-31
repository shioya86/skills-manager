package cli

import (
	"fmt"
	"strings"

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

			var agentIDs []string
			for _, a := range agents {
				sk, ok := found.ByAgent[a.ID]
				if !ok {
					continue
				}
				s, err := loadSettings(a)
				if err != nil {
					return err
				}
				agentIDs = append(agentIDs, a.ID)
				if s.IsDisabled(sk) == disable {
					continue
				}
				if disable {
					s.Disable(sk)
				} else {
					s.Enable(sk)
				}
				if err := s.Save(a.ConfigDir); err != nil {
					return err
				}
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を%sにしました（%s）\n", found.Name, state, strings.Join(agentIDs, "、"))
			return err
		},
	}
}
