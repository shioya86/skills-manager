package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
)

func load() ([]agent.Agent, []inventory.FoundSkill, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, nil, err
	}

	agents := agent.Detect(home)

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

func claudeSettingsPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".claude", "settings.json"), nil
}

func find(skills []inventory.FoundSkill, name string) (inventory.FoundSkill, error) {
	for _, s := range skills {
		if s.Name == name {
			return s, nil
		}
	}

	return inventory.FoundSkill{}, fmt.Errorf("スキル %q が見つかりません", name)
}
