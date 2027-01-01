package cli

import (
	"fmt"
	"os"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/spf13/cobra"
)

func newOutdatedCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "outdated",
		Short: "GitHub から入れたスキルに、新しい版があるかを調べる",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, skills, err := load()
			if err != nil {
				return err
			}
			c, err := readCatalog()
			if err != nil {
				return err
			}

			// 入っているスキルと比べるため、最新の版は一時フォルダにダウンロードする。
			// https://pkg.go.dev/os#MkdirTemp
			tmp, err := os.MkdirTemp("", "skm-")
			if err != nil {
				return err
			}
			defer os.RemoveAll(tmp)

			out := cmd.OutOrStdout()
			checked, failed := 0, 0
			for _, found := range skills {
				record := c.Skills[found.Name]
				if record.Source == nil {
					continue
				}

				checked++
				status, err := checkForUpdate(found, record, tmp)
				if err != nil {
					// 1 つ調べられなくても、残りのスキルの結果は見せる。
					failed++
					status = fmt.Sprintf("調べられません（%v）", err)
				}
				fmt.Fprintf(out, "%s: %s\n", found.Name, status)
			}

			if failed > 0 {
				return fmt.Errorf("%d 件のスキルを調べられませんでした", failed)
			}
			if checked == 0 {
				_, err = fmt.Fprintln(out, "skm add で入れたスキルはありません")
				return err
			}
			return nil
		},
	}
}

// checkForUpdate は、スキルに新しい版があるかを調べ、表示する文にして返す。最新の版は tmp の下にダウンロードする。
func checkForUpdate(found inventory.FoundSkill, record catalog.ManagedSkill, tmp string) (string, error) {
	latest, err := downloadLatest(record.Source.Repo, found.Name, tmp)
	if err != nil {
		return "", err
	}
	if latest.hash == record.ContentHash {
		return "最新です", nil
	}

	edited, err := isEdited(found, record.ContentHash, latest.hash)
	if err != nil {
		return "", err
	}
	if edited {
		return "新しい版がありますが、手元で直しています", nil
	}
	return "新しい版があります", nil
}
