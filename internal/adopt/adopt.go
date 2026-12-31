// Package adopt は、もとからあるスキルを台帳に登録する。スキルのフォルダは読むだけで、変えない。
package adopt

import (
	"fmt"
	"maps"
	"slices"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/skill"
)

// Register は、この端末に入っているスキルを 1 つ、skm が管理するものとして台帳 c に書き足す。
// source はスキルの入手元で、わからなければ nil を渡す。
// すでに台帳にあるときと、エージェントによって中身が違うときは、台帳を変えずにエラーを返す。
func Register(c *catalog.Catalog, installed inventory.InstalledSkill, source *catalog.Source) error {
	hash, err := commonHash(installed)
	if err != nil {
		return err
	}

	return c.Add(installed.Name, catalog.ManagedSkill{Source: source, ContentHash: hash})
}

// commonHash は、すべてのエージェントで中身が同じなら、そのハッシュを返す。
func commonHash(installed inventory.InstalledSkill) (string, error) {
	common := ""
	places := ""
	same := true

	for _, id := range slices.Sorted(maps.Keys(installed.ByAgent)) {
		path := installed.ByAgent[id].Path
		hash, err := skill.Hash(path)
		if err != nil {
			return "", err
		}

		if common == "" {
			common = hash
		}
		if hash != common {
			same = false
		}
		places += fmt.Sprintf("\n  %s: %s", id, path)
	}

	if !same {
		return "", fmt.Errorf("スキル %s の中身が、場所によって違います。同じ中身にそろえてください%s", installed.Name, places)
	}

	return common, nil
}
