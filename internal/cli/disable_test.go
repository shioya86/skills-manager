package cli

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestDisableClaudeCode(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := claudecode.Load(filepath.Join(home, ".claude"))
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.NoFileExists(t, filepath.Join(home, ".codex", "config.toml"))
}

func TestEnableClaudeCode(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")

	before := &claudecode.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(filepath.Join(home, ".claude")))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := claudecode.Load(filepath.Join(home, ".claude"))
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableCodex(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := codex.Load(filepath.Join(home, ".codex"))
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.NoFileExists(t, filepath.Join(home, ".claude", "settings.json"))
}

func TestEnableCodex(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	before := &codex.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(filepath.Join(home, ".codex")))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := codex.Load(filepath.Join(home, ".codex"))
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableBothAgents(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	claudeSettings, err := claudecode.Load(filepath.Join(home, ".claude"))
	require.NoError(t, err)
	require.True(t, claudeSettings.IsDisabled("my-skill"))
	codexSettings, err := codex.Load(filepath.Join(home, ".codex"))
	require.NoError(t, err)
	require.True(t, codexSettings.IsDisabled("my-skill"))
}

func TestDisableMessage(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	out, err := runSkm("disable", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)
}
