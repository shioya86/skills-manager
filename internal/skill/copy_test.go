package skill

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCopy(t *testing.T) {
	src := newSkillDir(t, "本文")
	require.NoError(t, os.Mkdir(filepath.Join(src, "scripts"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(src, "scripts", "run.sh"), []byte("echo"), 0o755))
	dst := filepath.Join(t.TempDir(), "own", "my-skill")

	require.NoError(t, Copy(src, dst))

	require.Equal(t, mustHash(t, src), mustHash(t, dst))
	info, err := os.Stat(filepath.Join(dst, "scripts", "run.sh"))
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&0o100, "実行権限が写っていない")
}

func TestCopyKeepsExistingDst(t *testing.T) {
	src := newSkillDir(t, "新しい")
	dst := newSkillDir(t, "前からある")
	before := mustHash(t, dst)

	require.ErrorIs(t, Copy(src, dst), fs.ErrExist)
	require.Equal(t, before, mustHash(t, dst))
}

func TestCopyRemovesPartialDst(t *testing.T) {
	src := newSkillDir(t, "本文")
	dst := filepath.Join(t.TempDir(), "my-skill")
	// Hash は .DS_Store を読まないため、コピーを始めた後で失敗する。
	require.NoError(t, os.WriteFile(filepath.Join(src, ".DS_Store"), []byte("x"), 0o000))

	require.ErrorIs(t, Copy(src, dst), fs.ErrPermission)
	require.NoDirExists(t, dst)
}

func TestCopyRejectsLinkInside(t *testing.T) {
	src := newSkillDir(t, "本文")
	require.NoError(t, os.Symlink("SKILL.md", filepath.Join(src, "link.md")))
	dst := filepath.Join(t.TempDir(), "my-skill")

	require.ErrorContains(t, Copy(src, dst), "link.md")
	require.NoDirExists(t, dst)
}
