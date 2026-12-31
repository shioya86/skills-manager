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
	cmd := &cobra.Command{
		Use:   "update <スキル名>",
		Short: "GitHub から入れたスキルを新しい版にする",
		Args:  cobra.ExactArgs(1),
	}

	// --force と打たれると、force が true になる。
	// https://pkg.go.dev/github.com/spf13/pflag#BoolVar
	var force bool
	cmd.Flags().BoolVar(&force, "force", false, "手元の変更を捨てて、GitHub にある版にする")

	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		found, agents, err := findSkill(args[0])
		if err != nil {
			return err
		}
		c, path, err := readCatalog()
		if err != nil {
			return err
		}
		record := c.Skills[found.Name]
		if record.Source == nil {
			return fmt.Errorf("スキル %s は、skm add で入れたものではないので、入手元がわかりません", found.Name)
		}

		// 入っているスキルと比べるため、最新の版は一時フォルダにダウンロードする。
		// https://pkg.go.dev/os#MkdirTemp
		tmp, err := os.MkdirTemp("", "skm-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)

		latest, err := downloadLatest(record.Source.Repo, found.Name, tmp)
		if err != nil {
			return err
		}
		hasNew := latest.hash != record.ContentHash
		edited, err := isEdited(found, record.ContentHash, latest.hash)
		if err != nil {
			return err
		}

		out := cmd.OutOrStdout()
		switch {
		case edited && force:
			fmt.Fprintf(out, "%s: 手元の変更を捨てて、GitHub にある版にします\n", found.Name)
		case edited && hasNew:
			_, err = fmt.Fprintf(out, "%s: 新しい版がありますが、手元で直しているので、そのままにします\n", found.Name)
			return err
		case hasNew:
			fmt.Fprintf(out, "%s: 新しい版があります\n", found.Name)
		default:
			_, err = fmt.Fprintf(out, "%s: 最新です\n", found.Name)
			return err
		}

		ok, err := confirmUpdate(cmd)
		if err != nil {
			return err
		}
		if !ok {
			_, err = fmt.Fprintln(out, "何も更新しませんでした")
			return err
		}

		if err := update(found, agents, latest, c, path); err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%s を更新しました（%s）\n", found.Name, joinIDs(agents))
		return err
	}
	return cmd
}

// latestVersion は、ダウンロードした最新の版。
type latestVersion struct {
	dir  string
	hash string
}

// downloadLatest は、repo にあるスキルの最新の版を、tmp の下にダウンロードする。
func downloadLatest(repo, skillName, tmp string) (latestVersion, error) {
	if err := remote.Download(repo, skillName, tmp); err != nil {
		return latestVersion{}, err
	}

	dir := filepath.Join(tmp, skillName)
	hash, err := skill.Hash(dir)
	if err != nil {
		return latestVersion{}, err
	}
	return latestVersion{dir: dir, hash: hash}, nil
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

// confirmUpdate は、更新してよいかを聞く。y か Y と答えたときだけ true を返す。
func confirmUpdate(cmd *cobra.Command) (bool, error) {
	fmt.Fprint(cmd.OutOrStdout(), "更新しますか？ [y/N] ")

	answer, err := bufio.NewReader(cmd.InOrStdin()).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, err
	}
	return strings.EqualFold(strings.TrimSpace(answer), "y"), nil
}

// update は、スキルを最新の版に置き換え、台帳のハッシュを書き直す。前の中身は消える。
func update(found inventory.FoundSkill, agents []agent.Agent, latest latestVersion, c *catalog.Catalog, catalogPath string) error {
	for _, a := range agents {
		dir := found.ByAgent[a.ID].Path
		if err := os.RemoveAll(dir); err != nil {
			return fmt.Errorf("%s を置き換えられません: %w", dir, err)
		}
		// CopyFS は、フォルダの中身をまるごと写す。
		// https://pkg.go.dev/os#CopyFS
		if err := os.CopyFS(dir, os.DirFS(latest.dir)); err != nil {
			return fmt.Errorf("%s を置き換えられません: %w", dir, err)
		}
	}

	// 先に書くと、置き換えに失敗したものが、次から最新と見なされる。
	c.Skills[found.Name] = catalog.ManagedSkill{Source: c.Skills[found.Name].Source, ContentHash: latest.hash}
	return c.Save(catalogPath)
}
