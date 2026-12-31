package cli

import (
	"fmt"
	"os"
	"path/filepath"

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
			_, skills, err := load()
			if err != nil {
				return err
			}
			found, err := find(skills, args[0])
			if err != nil {
				return err
			}

			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			if err := adopt(filepath.Join(home, ".skm", "catalog.json"), found); err != nil {
				return err
			}

			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を管理に入れました\n", found.Name)
			return err
		},
	}
}

func adopt(catalogPath string, found inventory.FoundSkill) error {
	c, err := catalog.Load(catalogPath)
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

	return c.Save(catalogPath)
}
