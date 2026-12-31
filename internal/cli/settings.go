package cli

import (
	"fmt"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/shioya86/skills-manager/internal/skill"
)

// settings は、エージェントの設定のうち、スキルのオン、オフを扱う部分。
type settings interface {
	IsDisabled(sk skill.Skill) bool
	Disable(sk skill.Skill)
	Enable(sk skill.Skill)
	Save(configDir string) error
}

// loadSettings は、agents の設定を読み、エージェントの ID ごとに返す。1 つでも読めなければ、エラーを返す。
func loadSettings(agents []agent.Agent) (map[string]settings, error) {
	settingsByAgent := map[string]settings{}
	for _, a := range agents {
		s, err := loadAgentSettings(a)
		if err != nil {
			return nil, err
		}
		settingsByAgent[a.ID] = s
	}
	return settingsByAgent, nil
}

func loadAgentSettings(a agent.Agent) (settings, error) {
	switch a.ID {
	case agent.IDClaudeCode:
		return claudecode.Load(a.ConfigDir)
	case agent.IDCodex:
		return codex.Load(a.ConfigDir)
	default:
		return nil, fmt.Errorf("%s の設定には対応していません", a.ID)
	}
}
