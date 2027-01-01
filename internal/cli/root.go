// Package cli は、命令の受け取りと結果の表示を受け持つ。規則は catalog などに置く。
package cli

import "github.com/spf13/cobra"

const version = "0.1.0-dev"

// NewRootCommand は skm の命令の入口を作る。
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:           "skm",
		Short:         "AI エージェントのスキルをパッケージのように管理する",
		Version:       version,
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}
	root.AddCommand(newListCommand())
	root.AddCommand(newInfoCommand())
	root.AddCommand(newAddCommand())
	root.AddCommand(newOutdatedCommand())
	root.AddCommand(newUpdateCommand())
	root.AddCommand(newAdoptCommand())
	root.AddCommand(newDisableCommand())
	root.AddCommand(newEnableCommand())
	root.AddCommand(newRemoveCommand())

	return root
}
