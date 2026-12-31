package cli

import (
	"testing"

	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/stretchr/testify/require"
)

func TestDisableClaudeCode(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))

	other, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, other.IsDisabled("my-skill"))
}

func TestEnableClaudeCode(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	before := &claudecode.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(claudeAgent(t).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableCodex(t *testing.T) {
	useTempHome(t)
	addCodexSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))

	other, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, other.IsDisabled("my-skill"))
}

func TestEnableCodex(t *testing.T) {
	useTempHome(t)
	addCodexSkill(t, "my-skill", "本文")

	before := &codex.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(codexAgent(t).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableBothAgents(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")
	addCodexSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	claudeSettings, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, claudeSettings.IsDisabled("my-skill"))
	codexSettings, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, codexSettings.IsDisabled("my-skill"))
}

func TestDisableMessage(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")
	addCodexSkill(t, "my-skill", "本文")

	out, err := runSkm("disable", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)
}
