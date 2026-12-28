package agent

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDetect(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(home, ".claude"), 0o755))

	got := Detect(home)

	require.Len(t, got, 1)
	require.Equal(t, IDClaudeCode, got[0].ID)
	require.Equal(t, filepath.Join(home, ".claude", "skills"), got[0].SkillsDir)
}

func TestDetectNone(t *testing.T) {
	home := t.TempDir()
	got := Detect(home)

	require.Equal(t, []Agent{}, got)
}
