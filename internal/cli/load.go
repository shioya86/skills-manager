package cli

import (
	"fmt"
	"strings"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
)

func load() ([]agent.Agent, []inventory.FoundSkill, error) {
	agents, err := agent.Detect()
	if err != nil {
		return nil, nil, err
	}

	entries, err := inventory.Collect(agents)

	if err != nil {
		return nil, nil, err
	}

	return agents, entries, nil
}

// findSkill は、名前の合うスキルと、それが入っているエージェントを返す。なければエラーを返す。
func findSkill(name string) (inventory.FoundSkill, []agent.Agent, error) {
	agents, skills, err := load()
	if err != nil {
		return inventory.FoundSkill{}, nil, err
	}

	for _, found := range skills {
		if found.Name != name {
			continue
		}

		var installed []agent.Agent
		for _, a := range agents {
			if _, ok := found.ByAgent[a.ID]; ok {
				installed = append(installed, a)
			}
		}
		return found, installed, nil
	}

	return inventory.FoundSkill{}, nil, fmt.Errorf("スキル %q が見つかりません", name)
}

func joinIDs(agents []agent.Agent) string {
	var ids []string
	for _, a := range agents {
		ids = append(ids, a.ID)
	}
	return strings.Join(ids, "、")
}
