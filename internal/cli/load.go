package cli

import (
	"os"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
)

func load() ([]agent.Agent, []inventory.InstalledSkill, error) {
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
