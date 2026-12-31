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

			ok, err := confirmRemove(cmd.InOrStdin(), cmd.OutOrStdout(), agents, found)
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

			var agentIDs []string
			for _, a := range agents {
				agentIDs = append(agentIDs, a.ID)
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を消しました（%s）\n", found.Name, strings.Join(agentIDs, "、"))
			return err
		},
	}
}

// agentsWith は、agents のうち、スキルが入っているものを返す。
func agentsWith(agents []agent.Agent, found inventory.FoundSkill) []agent.Agent {
	var with []agent.Agent
	for _, a := range agents {
		if _, ok := found.ByAgent[a.ID]; ok {
			with = append(with, a)
		}
	}
	return with
}

// confirmRemove は、消すフォルダを見せて、消してよいかを聞く。y と答えたときだけ true を返す。
func confirmRemove(in io.Reader, out io.Writer, agents []agent.Agent, found inventory.FoundSkill) (bool, error) {
	fmt.Fprintln(out, "次のフォルダを消します。元には戻せません。")
	for _, a := range agents {
		fmt.Fprintf(out, "  %s\n", found.ByAgent[a.ID].Path)
	}
	fmt.Fprint(out, "消しますか？ [y/N] ")

	answer, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return strings.TrimSpace(answer) == "y", nil
}

// remove は、スキルのオフの設定、台帳の記録、フォルダを消す。
// 途中で失敗しても、もう一度実行すれば続きから消せるよう、フォルダは最後にする。
func remove(agents []agent.Agent, found inventory.FoundSkill) error {
	for _, a := range agents {
		if err := clearDisabled(a, found); err != nil {
			return err
		}
	}

	if err := removeFromCatalog(found.Name); err != nil {
		return err
	}

	for _, a := range agents {
		// RemoveAll は、フォルダがリンクなら、リンクだけを消す。
		if err := os.RemoveAll(found.ByAgent[a.ID].Path); err != nil {
			return fmt.Errorf("スキルのフォルダを消せません: %w", err)
		}
	}
	return nil
}

// clearDisabled は、オフの設定を消す。残すと、同じ名前のスキルをまた入れたときに、オフのままになる。
func clearDisabled(a agent.Agent, found inventory.FoundSkill) error {
	s, err := loadSettings(a)
	if err != nil {
		return err
	}
	sk := found.ByAgent[a.ID]
	if !s.IsDisabled(sk) {
		return nil
	}
	s.Enable(sk)
	return s.Save(a.ConfigDir)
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
