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

// newEntry は、contents のキーのエージェントごとに、その中身のスキルを作る。
func newEntry(t *testing.T, contents map[string]string) inventory.Entry {
	t.Helper()
	e := inventory.Entry{Name: "my-skill", ByAgent: map[string]skill.Skill{}}
	for id, content := range contents {
		dir := t.TempDir()
		skilltest.AddSkill(t, dir, e.Name, content)
		e.ByAgent[id] = skill.Skill{Name: e.Name, Path: filepath.Join(dir, e.Name)}
	}

	return e
}

func TestRegister(t *testing.T) {
	c := catalog.New()
	e := newEntry(t, map[string]string{agent.IDClaudeCode: "本文"})
	want, err := skill.Hash(e.ByAgent[agent.IDClaudeCode].Path)
	require.NoError(t, err)

	require.NoError(t, Register(c, e, catalog.KindOwn, nil))

	require.Equal(t, map[string]catalog.Skill{
		"my-skill": {Kind: catalog.KindOwn, ContentHash: want},
	}, c.Skills)
	require.NoError(t, c.Validate())
}

func TestRegisterExternal(t *testing.T) {
	c := catalog.New()
	e := newEntry(t, map[string]string{agent.IDClaudeCode: "本文"})
	source := &catalog.Source{Repo: "owner/repo", Path: "skills/my-skill", Ref: "main", Commit: "abc"}

	require.NoError(t, Register(c, e, catalog.KindExternal, source))

	require.Equal(t, source, c.Skills["my-skill"].Source)
	require.NoError(t, c.Validate())
}

func TestRegisterSameContentInBoth(t *testing.T) {
	c := catalog.New()
	e := newEntry(t, map[string]string{agent.IDClaudeCode: "同じ", agent.IDCodex: "同じ"})

	require.NoError(t, Register(c, e, catalog.KindOwn, nil))
	require.Contains(t, c.Skills, "my-skill")
}

func TestRegisterStopsWhenContentDiffers(t *testing.T) {
	c := catalog.New()
	e := newEntry(t, map[string]string{agent.IDClaudeCode: "こちら", agent.IDCodex: "あちら"})

	err := Register(c, e, catalog.KindOwn, nil)

	require.ErrorContains(t, err, e.ByAgent[agent.IDClaudeCode].Path)
	require.ErrorContains(t, err, e.ByAgent[agent.IDCodex].Path)
	require.Empty(t, c.Skills)
}

func TestRegisterStopsWhenAlreadyRegistered(t *testing.T) {
	c := catalog.New()
	before := catalog.Skill{Kind: catalog.KindUnknown, ContentHash: "前の値"}
	c.Skills["my-skill"] = before
	e := newEntry(t, map[string]string{agent.IDClaudeCode: "本文"})

	require.ErrorContains(t, Register(c, e, catalog.KindOwn, nil), "すでに")
	require.Equal(t, before, c.Skills["my-skill"])
}
