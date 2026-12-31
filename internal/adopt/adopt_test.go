package adopt

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/inventory"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

// newFound は、contents のキーのエージェントごとに、その中身のスキルを作る。
func newFound(t *testing.T, contents map[string]string) inventory.FoundSkill {
	t.Helper()
	found := inventory.FoundSkill{Name: "my-skill", ByAgent: map[string]skill.Skill{}}
	for id, content := range contents {
		dir := t.TempDir()
		skilltest.AddSkill(t, dir, found.Name, content)
		found.ByAgent[id] = skill.Skill{Name: found.Name, Path: filepath.Join(dir, found.Name)}
	}

	return found
}

func TestRegister(t *testing.T) {
	c := catalog.New()
	found := newFound(t, map[string]string{agent.IDClaudeCode: "本文"})
	want, err := skill.Hash(found.ByAgent[agent.IDClaudeCode].Path)
	require.NoError(t, err)

	require.NoError(t, Register(c, found, nil))

	require.Equal(t, map[string]catalog.ManagedSkill{
		"my-skill": {ContentHash: want},
	}, c.Skills)
	require.NoError(t, c.Validate())
}

func TestRegisterWithSource(t *testing.T) {
	c := catalog.New()
	found := newFound(t, map[string]string{agent.IDClaudeCode: "本文"})
	source := &catalog.Source{Repo: "owner/repo", Path: "skills/my-skill", Ref: "main", Commit: "abc"}

	require.NoError(t, Register(c, found, source))

	require.Equal(t, source, c.Skills["my-skill"].Source)
	require.NoError(t, c.Validate())
}

func TestRegisterSameContentInBoth(t *testing.T) {
	c := catalog.New()
	found := newFound(t, map[string]string{agent.IDClaudeCode: "同じ", agent.IDCodex: "同じ"})

	require.NoError(t, Register(c, found, nil))
	require.Contains(t, c.Skills, "my-skill")
}

func TestRegisterStopsWhenContentDiffers(t *testing.T) {
	c := catalog.New()
	found := newFound(t, map[string]string{agent.IDClaudeCode: "こちら", agent.IDCodex: "あちら"})

	err := Register(c, found, nil)

	require.ErrorContains(t, err, found.ByAgent[agent.IDClaudeCode].Path)
	require.ErrorContains(t, err, found.ByAgent[agent.IDCodex].Path)
	require.Empty(t, c.Skills)
}

func TestRegisterStopsWhenAlreadyRegistered(t *testing.T) {
	c := catalog.New()
	before := catalog.ManagedSkill{ContentHash: "前の値"}
	c.Skills["my-skill"] = before
	found := newFound(t, map[string]string{agent.IDClaudeCode: "本文"})

	require.ErrorContains(t, Register(c, found, nil), "すでに")
	require.Equal(t, before, c.Skills["my-skill"])
}
