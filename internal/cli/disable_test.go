package cli

import (
	"os"
	"testing"

	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/codex"
	"github.com/stretchr/testify/require"
)

func TestDisableClaudeCode(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled(mySkill))

	other, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.Equal(t, &codex.Settings{}, other)
}

func TestEnableClaudeCode(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")

	before := &claudecode.Settings{}
	before.Disable(mySkill)
	require.NoError(t, before.Save(claudeAgent(t).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled(mySkill))
}

func TestDisableCodex(t *testing.T) {
	useTempHome(t)
	mySkill := addCodexSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	s, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled(mySkill))

	other, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.Equal(t, &claudecode.Settings{}, other)
}

func TestEnableCodex(t *testing.T) {
	useTempHome(t)
	mySkill := addCodexSkill(t, "my-skill", "本文")

	before := &codex.Settings{}
	before.Disable(mySkill)
	require.NoError(t, before.Save(codexAgent(t).ConfigDir))

	_, err := runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled(mySkill))
}

func TestDisableBothAgents(t *testing.T) {
	useTempHome(t)
	claudeSkill := addClaudeSkill(t, "my-skill", "本文")
	codexSkill := addCodexSkill(t, "my-skill", "本文")

	_, err := runSkm("disable", "my-skill")
	require.NoError(t, err)

	claudeSettings, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, claudeSettings.IsDisabled(claudeSkill))
	codexSettings, err := codex.Load(codexAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, codexSettings.IsDisabled(codexSkill))
}

func TestDisableMessage(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")
	addCodexSkill(t, "my-skill", "本文")

	out, err := runSkm("disable", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)
}

func TestEnableAlreadyEnabled(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")
	before, err := os.ReadDir(claudeAgent(t).ConfigDir)
	require.NoError(t, err)

	_, err = runSkm("enable", "my-skill")
	require.NoError(t, err)

	after, err := os.ReadDir(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.Len(t, after, len(before), "設定ファイルが作られた")
}

func TestDisableBrokenSettings(t *testing.T) {
	useTempHome(t)
	claudeSkill := addClaudeSkill(t, "my-skill", "本文")
	addCodexSkill(t, "my-skill", "本文")
	breakCodexSettings(t)

	_, err := runSkm("disable", "my-skill")
	require.ErrorContains(t, err, "読み取れません")

	s, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, s.IsDisabled(claudeSkill), "片方だけオフになった")
}

func TestEnableBrokenSettings(t *testing.T) {
	useTempHome(t)
	claudeSkill := addClaudeSkill(t, "my-skill", "本文")
	addCodexSkill(t, "my-skill", "本文")
	before := &claudecode.Settings{}
	before.Disable(claudeSkill)
	require.NoError(t, before.Save(claudeAgent(t).ConfigDir))
	breakCodexSettings(t)

	_, err := runSkm("enable", "my-skill")
	require.ErrorContains(t, err, "読み取れません")

	after, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, after.IsDisabled(claudeSkill), "片方だけオンになった")
}
