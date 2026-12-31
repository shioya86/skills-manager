package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/remote"
	"github.com/spf13/cobra"
)

func newAddCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "add <owner/repo> <スキル名>",
		Short: "GitHub にあるスキルを入れる",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, name := args[0], args[1]
			agents, skills, err := load()
			if err != nil {
				return err
			}
			if len(agents) == 0 {
				return errors.New("スキルを入れる AI エージェントが見つかりません")
			}
			if slices.ContainsFunc(skills, func(s inventory.FoundSkill) bool { return s.Name == name }) {
				return fmt.Errorf("スキル %s は、すでに入っています。場所は skm info %s で確かめられます", name, name)
			}

			if err := add(repo, name, agents); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "%s を入れました（%s）\n使う前に、中身を確かめてください。場所は skm info %s で確かめられます\n", name, joinIDs(agents), name)
			return err
		},
	}
}

// add は、repo にあるスキルを、すべての agents に入れる。
func add(repo, name string, agents []agent.Agent) error {
	// ダウンロードに失敗したときに片方だけ入らないよう、1 回だけダウンロードしてから配る。
	tmp, err := os.MkdirTemp("", "skm-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	if err := remote.Download(repo, name, tmp); err != nil {
		return err
	}

	downloaded := os.DirFS(filepath.Join(tmp, name))
	for _, a := range agents {
		// CopyFS は、フォルダの中身をまるごと写す。
		// https://pkg.go.dev/os#CopyFS
		if err := os.CopyFS(filepath.Join(a.SkillsDir, name), downloaded); err != nil {
			return fmt.Errorf("%s に入れられません: %w", a.ID, err)
		}
	}
	return nil
}
