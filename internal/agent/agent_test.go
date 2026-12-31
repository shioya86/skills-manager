package agent

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// 置き場所を間違えても気付けるよう、ここだけは文字で確かめる。
func TestAll(t *testing.T) {
	t.Setenv("HOME", "/home")

	got, err := All()

	require.NoError(t, err)
	require.Equal(t, []Agent{
		{ID: "claude-code", Name: "Claude Code", ConfigDir: "/home/.claude", SkillsDir: "/home/.claude/skills"},
		{ID: "codex", Name: "Codex", ConfigDir: "/home/.codex", SkillsDir: "/home/.agents/skills"},
	}, got)
}

func TestDetect(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	all, err := All()
	require.NoError(t, err)
	claude := all[0]
	require.NoError(t, os.Mkdir(claude.ConfigDir, 0o755))

	got, err := Detect()

	require.NoError(t, err)
	require.Equal(t, []Agent{claude}, got)
}

func TestDetectNone(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	got, err := Detect()

	require.NoError(t, err)
	require.Equal(t, []Agent{}, got)
}
