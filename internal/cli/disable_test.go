package cli

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestDisableClaudeCode(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")

	out, err := run("disable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, `NAME      managed  claude-code  codex
my-skill  -        off          -
`, list)
	require.NoFileExists(t, filepath.Join(home, ".codex", "config.toml"))
}

func TestEnableClaudeCode(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	_, err := run("disable", "my-skill")
	require.NoError(t, err)

	out, err := run("enable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオンにしました（claude-code）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, `NAME      managed  claude-code  codex
my-skill  -        yes          -
`, list)
}

func TestDisableCodex(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	out, err := run("disable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（codex）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, `NAME      managed  claude-code  codex
my-skill  -        -            off
`, list)
	require.NoFileExists(t, filepath.Join(home, ".claude", "settings.json"))
}

func TestEnableCodex(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")
	_, err := run("disable", "my-skill")
	require.NoError(t, err)

	out, err := run("enable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオンにしました（codex）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, `NAME      managed  claude-code  codex
my-skill  -        -            yes
`, list)
}

func TestDisableBothAgents(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	out, err := run("disable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, `NAME      managed  claude-code  codex
my-skill  -        off          off
`, list)
}
