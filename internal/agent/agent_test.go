package agent

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// 置き場所を間違えても気付けるよう、ここだけは文字で確かめる。
func TestPaths(t *testing.T) {
	claude := ClaudeCode("/home")
	require.Equal(t, "/home/.claude", claude.ConfigDir)
	require.Equal(t, "/home/.claude/skills", claude.SkillsDir)

	codex := Codex("/home")
	require.Equal(t, "/home/.codex", codex.ConfigDir)
	require.Equal(t, "/home/.agents/skills", codex.SkillsDir)
}

func TestDetect(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.Mkdir(ClaudeCode(home).ConfigDir, 0o755))

	got := Detect(home)

	require.Equal(t, []Agent{ClaudeCode(home)}, got)
}

func TestDetectNone(t *testing.T) {
	home := t.TempDir()
	got := Detect(home)

	require.Equal(t, []Agent{}, got)
}
