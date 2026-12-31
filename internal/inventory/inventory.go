// Package inventory は、エージェントごとに置かれたスキルを、1 つの一覧にまとめる。
package inventory

import (
	"maps"
	"slices"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
)

// InstalledSkill は、この端末に入っているスキル。同じ名前のスキルを、エージェントをまたいで 1 つにまとめたもの。
// ByAgent のキーはエージェントの ID で、そのエージェントに置かれているものだけが入る。
type InstalledSkill struct {
	Name    string
	ByAgent map[string]skill.Skill
}

// Collect は、agents に置かれているスキルを集め、名前の順に返す。
// 同じスキルかどうかは、フォルダの名前だけで決める。中身の違いは見ない。
func Collect(agents []agent.Agent) ([]InstalledSkill, error) {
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

	entries := []InstalledSkill{}
	for _, name := range slices.Sorted(maps.Keys(found)) {
		entries = append(entries, InstalledSkill{Name: name, ByAgent: found[name]})
	}

	return entries, nil
}
