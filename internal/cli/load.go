package cli

import (
	"fmt"
	"os"
	"path/filepath"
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

func catalogPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".skm", "catalog.json"), nil
}

func find(skills []inventory.FoundSkill, name string) (inventory.FoundSkill, error) {
	for _, s := range skills {
		if s.Name == name {
			return s, nil
		}
	}

	return inventory.FoundSkill{}, fmt.Errorf("スキル %q が見つかりません", name)
}

// agentsWith は、agents のうち、スキルが入っているものを返す。
func agentsWith(agents []agent.Agent, found inventory.FoundSkill) []agent.Agent {
	var with []agent.Agent
	for _, a := range agents {
		if _, ok := found.ByAgent[a.ID]; ok {
			with = append(with, a)
		}
	}
	return with
}

func joinIDs(agents []agent.Agent) string {
	var ids []string
	for _, a := range agents {
		ids = append(ids, a.ID)
	}
	return strings.Join(ids, "、")
}
