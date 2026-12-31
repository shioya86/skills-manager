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
			found, agents, err := findSkill(args[0])
			if err != nil {
				return err
			}

			ok, err := confirmRemove(cmd, found, agents)
			if err != nil {
				return err
			}
			if !ok {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), "何も消しませんでした")
				return err
			}

			if err := remove(found, agents); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を消しました（%s）\n", found.Name, joinIDs(agents))
			return err
		},
	}
}

// confirmRemove は、消すフォルダを見せて、消してよいかを聞く。y か Y と答えたときだけ true を返す。
func confirmRemove(cmd *cobra.Command, found inventory.FoundSkill, agents []agent.Agent) (bool, error) {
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
	return strings.EqualFold(strings.TrimSpace(answer), "y"), nil
}

// remove は、スキルを agents から消す。フォルダのほか、オフの設定と台帳の記録も消え、元には戻せない。
func remove(found inventory.FoundSkill, agents []agent.Agent) error {
	path, err := catalogPath()
	if err != nil {
		return err
	}
	// 読めない台帳があるときに途中まで変わらないよう、先に読む。
	c, err := catalog.Load(path)
	if err != nil {
		return err
	}

	// オフの設定が残ると、同じ名前のスキルをまた入れたときに、最初からオフになる。
	if err := enable(found, agents); err != nil {
		return err
	}

	if _, ok := c.Skills[found.Name]; ok {
		c.Remove(found.Name)
		if err := c.Save(path); err != nil {
			return err
		}
	}

	// 先にフォルダを消すと、途中で失敗したときに、もう一度 remove できない。
	for _, a := range agents {
		dir := found.ByAgent[a.ID].Path
		// RemoveAll は、フォルダがリンクなら、リンクだけを消す。
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("%s を消し切れませんでした。残ったフォルダは、手で消してください: %w", dir, err)
		}
	}
	return nil
}
