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
	claude := agent.Agent{ID: agent.IDClaudeCode}
	codexCLI := agent.Agent{ID: agent.IDCodex}
	turnedOff := skill.Skill{Name: "turned-off"}

	entries := []inventory.FoundSkill{
		{
			Name:      "alone",
			Installed: []inventory.InstalledSkill{{Agent: claude}},
		},
		{
			Name:      "shared-skill",
			Installed: []inventory.InstalledSkill{{Agent: claude}, {Agent: codexCLI}},
		},
		{
			Name: "turned-off",
			Installed: []inventory.InstalledSkill{
				{Agent: claude, Skill: turnedOff},
				{Agent: codexCLI, Skill: turnedOff},
			},
		},
	}

	c := catalog.New()
	require.NoError(t, c.Add("shared-skill", nil, "hash"))

	claudeSettings := &claudecode.Settings{}
	claudeSettings.Disable(turnedOff)
	settingsByAgent := map[string]settings{
		agent.IDClaudeCode: claudeSettings,
		agent.IDCodex:      &codex.Settings{},
	}

	var buf bytes.Buffer

	require.NoError(t, printList(&buf, []agent.Agent{claude, codexCLI}, entries, c, settingsByAgent))

	want := "NAME          managed  claude-code  codex\n" +
		"alone         -        yes          -\n" +
		"shared-skill  yes      yes          yes\n" +
		"turned-off    -        off          yes\n"

	require.Equal(t, want, buf.String())
}
