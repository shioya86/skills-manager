// Package inventory は、エージェントごとに置かれたスキルを、1 つの一覧にまとめる。
package inventory

import (
	"fmt"
	"maps"
	"slices"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
)

// FoundSkill は、フォルダを探して見つかったスキル。同じ名前のスキルを、エージェントをまたいで 1 つにまとめたもの。
// ByAgent のキーはエージェントの ID で、そのエージェントに置かれているものだけが入る。
type FoundSkill struct {
	Name    string
	ByAgent map[string]skill.Skill
}

// Hash は、スキルの中身のハッシュを返す。エージェントによって中身が違えば、エラーを返す。
func (f FoundSkill) Hash() (string, error) {
	common := ""
	for _, s := range f.ByAgent {
		hash, err := skill.Hash(s.Path)
		if err != nil {
			return "", err
		}
		if common != "" && hash != common {
			return "", fmt.Errorf("スキル %s の中身が、エージェントによって違います。場所は skm info %s で確かめられます", f.Name, f.Name)
		}
		common = hash
	}

	return common, nil
}

// Collect は、agents に置かれているスキルを集め、名前の順に返す。
// 同じスキルかどうかは、フォルダの名前だけで決める。中身の違いは見ない。
func Collect(agents []agent.Agent) ([]FoundSkill, error) {
	found := map[string]map[string]skill.Skill{}

	for _, a := range agents {
		skills, err := skill.Scan(a.SkillsDir)
		if err != nil {
			return nil, err
		}

		for _, s := range skills {
			if found[s.Name] == nil {
				found[s.Name] = map[string]skill.Skill{}
			}

			found[s.Name][a.ID] = s
		}
	}

	entries := []FoundSkill{}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		entries = append(entries, FoundSkill{Name: name, ByAgent: found[name]})
	}

	return entries, nil
}
