// Package adopt は、もとからあるスキルを台帳に登録する。スキルのフォルダは読むだけで、変えない。
package adopt

import (
	"fmt"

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

	return c.Add(found.Name, source, hash)
}

// commonHash は、すべてのエージェントで中身が同じなら、そのハッシュを返す。
func commonHash(found inventory.FoundSkill) (string, error) {
	common := ""
	for _, s := range found.ByAgent {
		hash, err := skill.Hash(s.Path)
		if err != nil {
			return "", err
		}
		if common != "" && hash != common {
			return "", fmt.Errorf("スキル %s の中身が、エージェントによって違います。場所は skm info %s で確かめられます", found.Name, found.Name)
		}
		common = hash
	}

	return common, nil
}
