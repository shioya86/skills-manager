package skill

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

// newSkillDir は、content を SKILL.md に持つスキルを一時フォルダに作り、その場所を返す。
func newSkillDir(t *testing.T, content string) string {
	t.Helper()
	parent := t.TempDir()
	skilltest.AddSkill(t, parent, "my-skill", content)

	return filepath.Join(parent, "my-skill")
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func mustHash(t *testing.T, dir string) string {
	t.Helper()
	got, err := Hash(dir)
	require.NoError(t, err)

	return got
}

func TestHashSameContent(t *testing.T) {
	a := newSkillDir(t, "同じ")
	b := newSkillDir(t, "同じ")

	require.Equal(t, mustHash(t, a), mustHash(t, b))
}

func TestHashDifferentContent(t *testing.T) {
	a := newSkillDir(t, "前")
	b := newSkillDir(t, "後")

	require.NotEqual(t, mustHash(t, a), mustHash(t, b))
}

func TestHashDifferentFileName(t *testing.T) {
	a := newSkillDir(t, "同じ")
	b := newSkillDir(t, "同じ")
	writeFile(t, filepath.Join(a, "a.md"), "メモ")
	writeFile(t, filepath.Join(b, "b.md"), "メモ")

	require.NotEqual(t, mustHash(t, a), mustHash(t, b))
}

func TestHashMissingDir(t *testing.T) {
	_, err := Hash(filepath.Join(t.TempDir(), "none"))
	require.Error(t, err)
}
