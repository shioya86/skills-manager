package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newRemoveCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "remove <スキル名>",
		Short: "スキルを消す",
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

			ok, err := confirmRemove(cmd, agents, found)
			if err != nil {
				return err
			}
			if !ok {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "何も消しませんでした")
				return err
			}

			if err := remove(agents, found); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を消しました（%s）\n", found.Name, joinIDs(agents))
			return err
		},
	}
}

// confirmRemove は、消すフォルダを見せて、消してよいかを聞く。y と答えたときだけ true を返す。
func confirmRemove(cmd *cobra.Command, agents []agent.Agent, found inventory.FoundSkill) (bool, error) {
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "次のフォルダを消します。元には戻せません。")
	for _, a := range agents {
		fmt.Fprintf(out, "  %s\n", found.ByAgent[a.ID].Path)
	}
	fmt.Fprint(out, "消しますか？ [y/N] ")

	answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return strings.TrimSpace(answer) == "y", nil
}

// remove は、スキルを agents から消す。フォルダのほか、オフの設定と台帳の記録も消え、元には戻せない。
func remove(agents []agent.Agent, found inventory.FoundSkill) error {
	// オフの設定が残ると、同じ名前のスキルをまた入れたときに、最初からオフになる。
	for _, a := range agents {
		if err := setDisabled(a, found.ByAgent[a.ID], false); err != nil {
			return err
		}
	}

	if err := removeFromCatalog(found.Name); err != nil {
		return err
	}

	// 先にフォルダを消すと、途中で失敗したときに、もう一度 remove できない。
	for _, a := range agents {
		// RemoveAll は、フォルダがリンクなら、リンクだけを消す。
		if err := os.RemoveAll(found.ByAgent[a.ID].Path); err != nil {
			return fmt.Errorf("スキルのフォルダを消せません: %w", err)
		}
	}
	return nil
}

func removeFromCatalog(name string) error {
	path, err := catalogPath()
	if err != nil {
		return err
	}
	c, err := catalog.Load(path)
	if err != nil {
		return err
	}
	if _, ok := c.Skills[name]; !ok {
		return nil
	}
	c.Remove(name)
	return c.Save(path)
}
