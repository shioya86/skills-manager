package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/spf13/cobra"
)

func newDisableCommand() *cobra.Command {
	return newSwitchCommand("disable", "オフ", (*claudecode.Settings).Disable)
}

func newEnableCommand() *cobra.Command {
	return newSwitchCommand("enable", "オン", (*claudecode.Settings).Enable)
}

func newSwitchCommand(use, state string, change func(*claudecode.Settings, string)) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <スキル名>",
		Short: "Claude Code で、スキルを" + state + "にする",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			_, skills, err := load()
			if err != nil {
				return err
			}
			found, err := find(skills, args[0])
			if err != nil {
				return err
			}
			if _, ok := found.ByAgent[agent.IDClaudeCode]; !ok {
				return fmt.Errorf("スキル %s は、Claude Code に入っていません", found.Name)
			}

			path, err := claudeSettingsPath()
			if err != nil {
				return err
			}
			settings, err := claudecode.Load(path)
			if err != nil {
				return err
			}
			change(settings, found.Name)
			if err := settings.Save(path); err != nil {
				return err
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を%sにしました（%s）\n", found.Name, state, agent.IDClaudeCode)
			return err
		},
	}
}
