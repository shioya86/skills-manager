package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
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

// readCatalog は、台帳を読む。
func readCatalog() (*catalog.Catalog, error) {
	path, err := catalogPath()
	if err != nil {
		return nil, err
	}
	return catalog.Load(path)
}

// saveCatalog は、台帳を保存する。
func saveCatalog(c *catalog.Catalog) error {
	path, err := catalogPath()
	if err != nil {
		return err
	}
	return c.Save(path)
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
