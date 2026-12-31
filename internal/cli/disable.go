package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return newSwitchCommand("disable", "オフ", settings.Disable)
}

func newEnableCommand() *cobra.Command {
	return newSwitchCommand("enable", "オン", settings.Enable)
}

func newSwitchCommand(use, state string, change func(settings, string)) *cobra.Command {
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

			var changed []string
			for _, a := range agents {
				if _, ok := found.ByAgent[a.ID]; !ok {
					continue
				}
				s, err := loadSettings(a)
				if err != nil {
					return err
				}
				change(s, found.Name)
				if err := s.Save(a.ConfigDir); err != nil {
					return err
				}
				changed = append(changed, a.ID)
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を%sにしました（%s）\n", found.Name, state, strings.Join(changed, "、"))
			return err
		},
	}
}
