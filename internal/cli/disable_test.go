package cli

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

const enabledList = `NAME      managed  claude-code  codex
my-skill  -        yes          yes
`

const disabledList = `NAME      managed  claude-code  codex
my-skill  -        off          off
`

func TestDisable(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	out, err := run("disable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（claude-code、codex）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, disabledList, list)
}

func TestEnable(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), "my-skill", "本文")
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")
	_, err := run("disable", "my-skill")
	require.NoError(t, err)

	out, err := run("enable", "my-skill")
	require.NoError(t, err)
	require.Equal(t, "my-skill をオンにしました（claude-code、codex）\n", out)

	list, err := run("list")
	require.NoError(t, err)
	require.Equal(t, enabledList, list)
}

func TestDisableOnlyWhereInstalled(t *testing.T) {
	home := newHome(t)
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), "my-skill", "本文")

	out, err := run("disable", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill をオフにしました（codex）\n", out)
	require.NoFileExists(t, filepath.Join(home, ".claude", "settings.json"))
}
