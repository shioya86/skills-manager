package cli

import (
	"bytes"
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

	root := NewRootCommand()
	root.SetArgs([]string{"disable", "my-skill"})
	require.NoError(t, root.Execute())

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

	root := NewRootCommand()
	root.SetArgs([]string{"enable", "my-skill"})
	require.NoError(t, root.Execute())

	after, err := claudecode.Load(filepath.Join(home, ".claude"))
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableCodex(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	root := NewRootCommand()
	root.SetArgs([]string{"disable", "my-skill"})
	require.NoError(t, root.Execute())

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

	root := NewRootCommand()
	root.SetArgs([]string{"enable", "my-skill"})
	require.NoError(t, root.Execute())

	after, err := codex.Load(filepath.Join(home, ".codex"))
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableBothAgents(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	root := NewRootCommand()
	root.SetArgs([]string{"disable", "my-skill"})
	require.NoError(t, root.Execute())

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

	var out bytes.Buffer
	root := NewRootCommand()
	root.SetOut(&out)
	root.SetArgs([]string{"disable", "my-skill"})
	require.NoError(t, root.Execute())

	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out.String())
}
