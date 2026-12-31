package cli

import (
	"bytes"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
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

	entries := []inventory.InstalledSkill{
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
	}

	var buf bytes.Buffer

	require.NoError(t, printList(&buf, agents, entries))

	want := "NAME          claude-code  codex\n" +
		"alone         yes          -\n" +
		"shared-skill  yes          yes\n"

	require.Equal(t, want, buf.String())
}
