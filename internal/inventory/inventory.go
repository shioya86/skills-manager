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
// Installed には、置かれているエージェントごとに 1 つずつ入る。
type FoundSkill struct {
	Name      string
	Installed []InstalledSkill
}

// InstalledSkill は、1 つのエージェントに置かれているスキル。
type InstalledSkill struct {
	skill.Skill
	Agent agent.Agent
}

// Hash は、スキルの中身のハッシュを返す。エージェントによって中身が違えば、エラーを返す。
func (f FoundSkill) Hash() (string, error) {
	common := ""
	for _, s := range f.Installed {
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
	installed := map[string][]InstalledSkill{}

	for _, a := range agents {
		skills, err := skill.Scan(a.SkillsDir)
		if err != nil {
			return nil, err
		}

		for _, s := range skills {
			installed[s.Name] = append(installed[s.Name], InstalledSkill{Skill: s, Agent: a})
		}
	}

	entries := []FoundSkill{}
	for _, name := range slices.Sorted(maps.Keys(installed)) {
		entries = append(entries, FoundSkill{Name: name, Installed: installed[name]})
	}

	return entries, nil
}
