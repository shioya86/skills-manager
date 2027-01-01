package inventory

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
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
	require.Equal(t, []agent.Agent{claude}, got[0].Agents)
	require.Contains(t, got[0].ByAgent, agent.IDClaudeCode)
	require.NotContains(t, got[0].ByAgent, agent.IDCodex)

	require.Equal(t, "shared", got[1].Name)
	require.Equal(t, []agent.Agent{claude, codex}, got[1].Agents)
	require.Contains(t, got[1].ByAgent, agent.IDClaudeCode)
	require.Contains(t, got[1].ByAgent, agent.IDCodex)
}

// newFound は、contents のキーのエージェントごとに、その中身のスキルを作る。
func newFound(t *testing.T, contents map[string]string) FoundSkill {
	t.Helper()
	found := FoundSkill{Name: "my-skill", ByAgent: map[string]skill.Skill{}}
	for id, content := range contents {
		dir := t.TempDir()
		skilltest.AddSkill(t, dir, found.Name, content)
		found.ByAgent[id] = skill.Skill{Path: filepath.Join(dir, found.Name)}
	}

	return found
}

func TestHash(t *testing.T) {
	found := newFound(t, map[string]string{agent.IDClaudeCode: "同じ", agent.IDCodex: "同じ"})
	want, err := skill.Hash(found.ByAgent[agent.IDClaudeCode].Path)
	require.NoError(t, err)

	got, err := found.Hash()

	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestHashDifferentContent(t *testing.T) {
	found := newFound(t, map[string]string{agent.IDClaudeCode: "こちら", agent.IDCodex: "あちら"})

	_, err := found.Hash()

	require.ErrorContains(t, err, "違います")
}
