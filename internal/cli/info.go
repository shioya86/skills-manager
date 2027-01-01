package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

// printInfo は、スキル 1 つの詳細を w に書く。
// 置き場所と説明はエージェントごとに違うことがあるため、すべて並べる。
func printInfo(w io.Writer, e inventory.FoundSkill) error {
	var b strings.Builder

	fmt.Fprintln(&b, e.Name)
	for _, a := range e.Agents {
		s := e.ByAgent[a.ID]
		fmt.Fprintf(&b, "\n%s\n", a.ID)
		fmt.Fprintf(&b, "  場所: %s\n", s.Path)
		if s.MetaErr != nil {
			fmt.Fprintf(&b, "  説明: 読めません（%v）\n", s.MetaErr)
		} else {
			fmt.Fprintf(&b, "  説明: %s\n", s.Meta.Description)
		}
	}

	_, err := io.WriteString(w, b.String())
	return err
}

func newInfoCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "info <スキル名>",
		Short: "スキルの詳細を表示する",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			found, err := findSkill(args[0])
			if err != nil {
				return err
			}

			return printInfo(cmd.OutOrStdout(), found)
		},
	}
}
