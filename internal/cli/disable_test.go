package cli

import (
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/stretchr/testify/require"
)

func TestDisableClaudeCode(t *testing.T) {
	home := newHome(t)
	addClaudeSkill(t, home, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := claudecode.Load(agent.ClaudeCode(home).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.NoFileExists(t, codex.Path(agent.Codex(home).ConfigDir))
}

func TestEnableClaudeCode(t *testing.T) {
	home := newHome(t)
	addClaudeSkill(t, home, "my-skill", "本文")

	before := &claudecode.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(agent.ClaudeCode(home).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := claudecode.Load(agent.ClaudeCode(home).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableCodex(t *testing.T) {
	home := newHome(t)
	addCodexSkill(t, home, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := codex.Load(agent.Codex(home).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.NoFileExists(t, claudecode.Path(agent.ClaudeCode(home).ConfigDir))
}

func TestEnableCodex(t *testing.T) {
	home := newHome(t)
	addCodexSkill(t, home, "my-skill", "本文")

	before := &codex.Settings{}
	before.Disable("my-skill")
	require.NoError(t, before.Save(agent.Codex(home).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := codex.Load(agent.Codex(home).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled("my-skill"))
}

func TestDisableBothAgents(t *testing.T) {
	home := newHome(t)
	addClaudeSkill(t, home, "my-skill", "本文")
	addCodexSkill(t, home, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	claudeSettings, err := claudecode.Load(agent.ClaudeCode(home).ConfigDir)
	require.NoError(t, err)
	require.True(t, claudeSettings.IsDisabled("my-skill"))
	codexSettings, err := codex.Load(agent.Codex(home).ConfigDir)
	require.NoError(t, err)
	require.True(t, codexSettings.IsDisabled("my-skill"))
}

func TestDisableMessage(t *testing.T) {
	home := newHome(t)
	addClaudeSkill(t, home, "my-skill", "本文")
	addCodexSkill(t, home, "my-skill", "本文")

	out, err := runSkm("disable", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)
}
