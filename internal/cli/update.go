package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/remote"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/spf13/cobra"
)

func newUpdateCommand() *cobra.Command {
	// --force と打たれると、RunE が呼ばれる前に true になる。
	// https://pkg.go.dev/github.com/spf13/pflag#BoolVar
	var force bool
	cmd := &cobra.Command{
		Use:   "update [スキル名]",
		Short: "GitHub から入れたスキルを新しい版にする",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if force && len(args) == 0 {
				return errors.New("--force を使うときは、スキル名も書いてください")
			}
			path, err := catalogPath()
			if err != nil {
				return err
			}
			c, err := catalog.Load(path)
			if err != nil {
				return err
			}
			skillNames := args
			if len(skillNames) == 0 {
				skillNames, err = updatableSkillNames(c)
				if err != nil {
					return err
				}
			}

			tmp, err := os.MkdirTemp("", "skm-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(tmp)

			var checked []checkedSkill
			for _, skillName := range skillNames {
				sk, err := checkUpdate(skillName, c, tmp)
				if err != nil {
					return fmt.Errorf("%s の新しい版を調べられません: %w", skillName, err)
				}
				checked = append(checked, sk)
			}

			out := cmd.OutOrStdout()
			updates := selectUpdates(out, checked, force)
			if len(updates) == 0 {
				return nil
			}
			ok, err := confirmUpdate(cmd, len(updates))
			if err != nil {
				return err
			}
			if !ok {
				_, err = fmt.Fprintln(out, "何も更新しませんでした")
				return err
			}
			for _, sk := range updates {
				if err := update(sk, c, path); err != nil {
					return err
				}
				fmt.Fprintf(out, "%s を更新しました（%s）\n", sk.found.Name, joinIDs(sk.agents))
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&force, "force", false, "手元の変更を捨てて、GitHub にある版にする（スキル名が要る）")
	return cmd
}

// checkedSkill は、入っているスキルと、最新の版を比べた結果。
type checkedSkill struct {
	found      inventory.FoundSkill
	agents     []agent.Agent
	latestDir  string // 最新の版をダウンロードした場所
	latestHash string
	hasNew     bool
	edited     bool // 手元で直されている
}

// updatableSkillNames は、skm add で入れたスキルの名前を返す。新しい版があるかは調べない。1 つもなければ、エラーを返す。
func updatableSkillNames(c *catalog.Catalog) ([]string, error) {
	_, skills, err := load()
	if err != nil {
		return nil, err
	}

	var skillNames []string
	for _, s := range skills {
		if c.Skills[s.Name].Source != nil {
			skillNames = append(skillNames, s.Name)
		}
	}
	if len(skillNames) == 0 {
		return nil, errors.New("skm add で入れたスキルがありません")
	}
	return skillNames, nil
}

// checkUpdate は、スキルの最新の版を tmp の下にダウンロードし、入っているものと比べる。
func checkUpdate(skillName string, c *catalog.Catalog, tmp string) (checkedSkill, error) {
	found, agents, err := findSkill(skillName)
	if err != nil {
		return checkedSkill{}, err
	}
	record := c.Skills[skillName]
	if record.Source == nil {
		return checkedSkill{}, errors.New("skm add で入れたスキルではないので、入手元がわかりません")
	}

	if err := remote.Download(record.Source.Repo, skillName, tmp); err != nil {
		return checkedSkill{}, err
	}
	latestDir := filepath.Join(tmp, skillName)
	latestHash, err := skill.Hash(latestDir)
	if err != nil {
		return checkedSkill{}, err
	}
	edited, err := isEdited(found, record.ContentHash, latestHash)
	if err != nil {
		return checkedSkill{}, err
	}

	return checkedSkill{
		found:      found,
		agents:     agents,
		latestDir:  latestDir,
		latestHash: latestHash,
		hasNew:     latestHash != record.ContentHash,
		edited:     edited,
	}, nil
}

// isEdited は、スキルが手元で直されているかを返す。1 つのエージェントだけで直されていても、true を返す。
func isEdited(found inventory.FoundSkill, recordedHash, latestHash string) (bool, error) {
	for _, sk := range found.ByAgent {
		hash, err := skill.Hash(sk.Path)
		if err != nil {
			return false, err
		}
		// 前の更新が途中で失敗すると、一部のエージェントだけが最新になっている。
		if hash != recordedHash && hash != latestHash {
			return true, nil
		}
	}
	return false, nil
}

// selectUpdates は、調べた結果を表示し、更新するものを返す。手元で直されたものは、force のときだけ含める。
func selectUpdates(out io.Writer, checked []checkedSkill, force bool) []checkedSkill {
	var updates []checkedSkill
	for _, sk := range checked {
		name := sk.found.Name
		switch {
		case sk.edited && force:
			fmt.Fprintf(out, "%s: 手元の変更を捨てて、GitHub にある版にします\n", name)
			updates = append(updates, sk)
		case sk.edited && sk.hasNew:
			fmt.Fprintf(out, "%s: 新しい版がありますが、手元で直しているので、そのままにします\n", name)
		case sk.hasNew:
			fmt.Fprintf(out, "%s: 新しい版があります\n", name)
			updates = append(updates, sk)
		default:
			fmt.Fprintf(out, "%s: 最新です\n", name)
		}
	}
	return updates
}

// confirmUpdate は、count 件を更新してよいかを聞く。y か Y と答えたときだけ true を返す。
func confirmUpdate(cmd *cobra.Command, count int) (bool, error) {
	fmt.Fprintf(cmd.OutOrStdout(), "%d 件を更新しますか？ [y/N] ", count)

	answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(answer), "y"), nil
}

// update は、スキルを最新の版に置き換え、台帳のハッシュを書き直す。前の中身は消える。
func update(sk checkedSkill, c *catalog.Catalog, catalogPath string) error {
	for _, a := range sk.agents {
		dir := sk.found.ByAgent[a.ID].Path
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("%s を置き換えられません: %w", dir, err)
		}
		// CopyFS は、フォルダの中身をまるごと写す。
		// https://pkg.go.dev/os#CopyFS
		if err := os.CopyFS(dir, os.DirFS(sk.latestDir)); err != nil {
			return fmt.Errorf("%s を置き換えられません: %w", dir, err)
		}
	}

	// 先に書くと、置き換えに失敗したものが、次から最新と見なされる。
	name := sk.found.Name
	c.Skills[name] = catalog.ManagedSkill{Source: c.Skills[name].Source, ContentHash: sk.latestHash}
	return c.Save(catalogPath)
}
