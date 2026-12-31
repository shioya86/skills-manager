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

// Register は、見つかったスキルを台帳に登録する。source は入手元で、不明なら nil。
// 登録済みか、エージェントによって中身が違えば、エラーを返す。
func Register(c *catalog.Catalog, found inventory.FoundSkill, source *catalog.Source) error {
	hash, err := commonHash(found)
	if err != nil {
		return err
	}

	return c.Add(found.Name, catalog.ManagedSkill{Source: source, ContentHash: hash})
}

// commonHash は、すべてのエージェントで中身が同じなら、そのハッシュを返す。
func commonHash(found inventory.FoundSkill) (string, error) {
	common := ""
	places := ""
	same := true

	for _, id := range slices.Sorted(maps.Keys(found.ByAgent)) {
		path := found.ByAgent[id].Path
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
		return "", fmt.Errorf("スキル %s の中身が、場所によって違います。同じ中身にそろえてください%s", found.Name, places)
	}

	return common, nil
}
