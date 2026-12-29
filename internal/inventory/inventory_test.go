package inventory

import (
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestCollect(t *testing.T) {
	claude := agent.Agent{ID: agent.IDClaudeCode, SkillsDir: t.TempDir()}
	codex := agent.Agent{ID: agent.IDCodex, SkillsDir: t.TempDir()}

	skilltest.AddSkill(t, claude.SkillsDir, "shared", "")
	skilltest.AddSkill(t, codex.SkillsDir, "shared", "")
	skilltest.AddSkill(t, claude.SkillsDir, "alone", "")

	got, err := Collect([]agent.Agent{claude, codex})
	require.NoError(t, err)

	require.Len(t, got, 2)

	require.Equal(t, "alone", got[0].Name)
	require.Contains(t, got[0].ByAgent, agent.IDClaudeCode)
	require.NotContains(t, got[0].ByAgent, agent.IDCodex)

	require.Equal(t, "shared", got[1].Name)
	require.Contains(t, got[1].ByAgent, agent.IDClaudeCode)
	require.Contains(t, got[1].ByAgent, agent.IDCodex)
}
