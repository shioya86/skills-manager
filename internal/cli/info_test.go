package cli

import (
	"bytes"
	"errors"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/stretchr/testify/require"
)

func TestPrintInfo(t *testing.T) {
	agents := []agent.Agent{
		{ID: agent.IDClaudeCode},
		{ID: "not-installed"}, // このスキルが置かれていないエージェント
		{ID: agent.IDCodex},
	}
	entry := inventory.InstalledSkill{
		Name: "my-skill",
		ByAgent: map[string]skill.Skill{
			agent.IDClaudeCode: {
				Path: "/a/my-skill",
				Meta: skill.Meta{Description: "説明です"},
			},
			agent.IDCodex: {
				Path:    "/b/my-skill",
				MetaErr: errors.New("壊れています"),
			},
		},
	}

	var buf bytes.Buffer
	require.NoError(t, printInfo(&buf, agents, entry))

	want := `my-skill

claude-code
  場所: /a/my-skill
  説明: 説明です

codex
  場所: /b/my-skill
  説明: 読めません（壊れています）
`
	require.Equal(t, want, buf.String())
}
