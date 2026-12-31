package skill

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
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

// snapshot は、root の中にあるすべてのファイルとフォルダの状態を返す。
func snapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	got := map[string]string{}
	require.NoError(t, filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		got[path] = info.Mode().String()
		if !d.IsDir() {
			got[path] += fmt.Sprint(info.Size(), info.ModTime())
		}
		return nil
	}))

	return got
}

func TestCopyChangesOnlyDst(t *testing.T) {
	root := t.TempDir()
	skilltest.AddSkill(t, root, "src", "本文")
	skilltest.AddSkill(t, root, "neighbor", "隣のスキル")
	src, dst := filepath.Join(root, "src"), filepath.Join(root, "dst")
	before := snapshot(t, root)

	require.NoError(t, Copy(src, dst))
	require.NoError(t, os.RemoveAll(dst))
	require.Equal(t, before, snapshot(t, root), "成功したとき")

	require.NoError(t, os.WriteFile(filepath.Join(src, ".DS_Store"), []byte("x"), 0o000))
	before = snapshot(t, root)
	require.Error(t, Copy(src, dst))
	require.Equal(t, before, snapshot(t, root), "途中で失敗したとき")
}

func TestCopyDoesNotFollowLinkAtDst(t *testing.T) {
	src := newSkillDir(t, "新しい")
	other := newSkillDir(t, "ほかの大事なスキル")
	dst := filepath.Join(t.TempDir(), "my-skill")
	require.NoError(t, os.Symlink(other, dst))
	before := snapshot(t, other)

	require.ErrorIs(t, Copy(src, dst), fs.ErrExist)
	require.Equal(t, before, snapshot(t, other))
}

func TestCopyRejectsDstInsideSrc(t *testing.T) {
	src := newSkillDir(t, "本文")
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(src, link))
	before := snapshot(t, src)

	for _, dst := range []string{
		src,
		filepath.Join(src, "copy"),
		filepath.Join(src, "a", "b", "copy"),
		filepath.Join(link, "copy"),
	} {
		require.ErrorContains(t, Copy(src, dst), "の中にあります", dst)
		require.Equal(t, before, snapshot(t, src), dst)
	}
}

func TestCopyAllowsSimilarName(t *testing.T) {
	src := newSkillDir(t, "本文")

	require.NoError(t, Copy(src, src+"-copy"))
}
