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

func loadSettings(a agent.Agent) (settings, error) {
	switch a.ID {
	case agent.IDClaudeCode:
		return claudecode.Load(a.ConfigDir)
	case agent.IDCodex:
		return codex.Load(a.ConfigDir)
	default:
		return nil, fmt.Errorf("%s の設定には対応していません", a.ID)
	}
}
