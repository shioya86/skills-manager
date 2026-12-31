package cli

import (
	"bytes"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/stretchr/testify/require"
)

func TestPrintList(t *testing.T) {
	agents := []agent.Agent{
		{
			ID: agent.IDClaudeCode,
		},
		{
			ID: agent.IDCodex,
		},
	}

	entries := []inventory.FoundSkill{
		{
			Name:    "alone",
			ByAgent: map[string]skill.Skill{agent.IDClaudeCode: {}},
		},
		{
			Name: "shared-skill",
			ByAgent: map[string]skill.Skill{
				agent.IDClaudeCode: {},
				agent.IDCodex:      {},
			},
		},
		{
			Name: "turned-off",
			ByAgent: map[string]skill.Skill{
				agent.IDClaudeCode: {Name: "turned-off"},
				agent.IDCodex:      {Name: "turned-off"},
			},
		},
	}

	c := catalog.New()
	require.NoError(t, c.Add("shared-skill", nil, "hash"))

	claudeSettings := &claudecode.Settings{}
	claudeSettings.Disable(skill.Skill{Name: "turned-off"})
	settingsByAgent := map[string]settings{
		agent.IDClaudeCode: claudeSettings,
		agent.IDCodex:      &codex.Settings{},
	}

	var buf bytes.Buffer

	require.NoError(t, printList(&buf, agents, entries, c, settingsByAgent))

	want := "NAME          managed  claude-code  codex\n" +
		"alone         -        yes          -\n" +
		"shared-skill  yes      yes          yes\n" +
		"turned-off    -        off          yes\n"

	require.Equal(t, want, buf.String())
}
