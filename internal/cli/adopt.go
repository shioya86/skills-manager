package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newAdoptCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "adopt <スキル名>",
		Short: "今あるスキルを管理に入れる",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			found, _, err := findSkill(args[0])
			if err != nil {
				return err
			}

			if err := adopt(found); err != nil {
				return err
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を管理に入れました\n", found.Name)
			return err
		},
	}
}

func adopt(found inventory.FoundSkill) error {
	c, err := catalog.Load()
	if err != nil {
		return err
	}

	hash, err := found.Hash()
	if err != nil {
		return err
	}
	if err := c.Add(found.Name, nil, hash); err != nil {
		return err
	}

	return c.Save()
}
