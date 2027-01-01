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
	entry := inventory.FoundSkill{
		Name: "my-skill",
		Installed: []inventory.InstalledSkill{
			{
				Agent: agent.Agent{ID: agent.IDClaudeCode},
				Skill: skill.Skill{Path: "/a/my-skill", Meta: skill.Meta{Description: "説明です"}},
			},
			{
				Agent: agent.Agent{ID: agent.IDCodex},
				Skill: skill.Skill{Path: "/b/my-skill", MetaErr: errors.New("壊れています")},
			},
		},
	}

	var buf bytes.Buffer
	require.NoError(t, printInfo(&buf, entry))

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
