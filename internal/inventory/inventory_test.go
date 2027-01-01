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
	require.Len(t, got[0].Installed, 1)
	require.Equal(t, claude, got[0].Installed[0].Agent)

	require.Equal(t, "shared", got[1].Name)
	require.Len(t, got[1].Installed, 2)
	require.Equal(t, claude, got[1].Installed[0].Agent)
	require.Equal(t, codex, got[1].Installed[1].Agent)
	require.Equal(t, filepath.Join(codex.SkillsDir, "shared"), got[1].Installed[1].Path)
}

// newFound は、contents の数だけ、同じ名前のスキルを作る。
func newFound(t *testing.T, contents ...string) FoundSkill {
	t.Helper()
	found := FoundSkill{Name: "my-skill"}
	for _, content := range contents {
		dir := t.TempDir()
		skilltest.AddSkill(t, dir, found.Name, content)
		sk := skill.Skill{Path: filepath.Join(dir, found.Name)}
		found.Installed = append(found.Installed, InstalledSkill{Skill: sk})
	}

	return found
}

func TestHash(t *testing.T) {
	found := newFound(t, "同じ", "同じ")
	want, err := skill.Hash(found.Installed[0].Path)
	require.NoError(t, err)

	got, err := found.Hash()

	require.NoError(t, err)
	require.Equal(t, want, got)
}

func TestHashDifferentContent(t *testing.T) {
	found := newFound(t, "こちら", "あちら")

	_, err := found.Hash()

	require.ErrorContains(t, err, "違います")
}
