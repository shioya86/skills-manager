package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/claudecode"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestRemove(t *testing.T) {
	useTempHome(t)
	claudeSkill := addClaudeSkill(t, "my-skill", "本文")
	codexSkill := addCodexSkill(t, "my-skill", "本文")
	other := addClaudeSkill(t, "other", "本文")

	_, err := runSkmWithInput("y\n", "remove", "my-skill")
	require.NoError(t, err)

	require.NoDirExists(t, claudeSkill.Path)
	require.NoDirExists(t, codexSkill.Path)
	require.DirExists(t, other.Path)
}

func TestRemoveCanceled(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkmWithInput("\n", "remove", "my-skill")
	require.NoError(t, err)

	require.DirExists(t, mySkill.Path)
}

func TestRemoveUpperCaseYes(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkmWithInput("Y\n", "remove", "my-skill")
	require.NoError(t, err)

	require.NoDirExists(t, mySkill.Path)
}

func TestRemoveBrokenCatalog(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")
	before := &claudecode.Settings{}
	before.Disable(mySkill)
	require.NoError(t, before.Save(claudeAgent(t).ConfigDir))
	path, err := catalogPath()
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o644))

	_, err = runSkmWithInput("y\n", "remove", "my-skill")
	require.ErrorContains(t, err, "台帳")

	require.DirExists(t, mySkill.Path)
	after, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.True(t, after.IsDisabled(mySkill), "消していないのにオンになった")
}

func TestRemoveEnables(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")
	before := &claudecode.Settings{}
	before.Disable(mySkill)
	require.NoError(t, before.Save(claudeAgent(t).ConfigDir))

	_, err := runSkmWithInput("y\n", "remove", "my-skill")
	require.NoError(t, err)

	after, err := claudecode.Load(claudeAgent(t).ConfigDir)
	require.NoError(t, err)
	require.False(t, after.IsDisabled(mySkill))
}

func TestRemoveFromCatalog(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")
	_, err := runSkm("adopt", "my-skill")
	require.NoError(t, err)

	_, err = runSkmWithInput("y\n", "remove", "my-skill")
	require.NoError(t, err)

	path, err := catalogPath()
	require.NoError(t, err)
	c, err := catalog.Load(path)
	require.NoError(t, err)
	require.Empty(t, c.Skills)
}

func TestRemoveKeepsLinkTarget(t *testing.T) {
	useTempHome(t)
	store := t.TempDir()
	skilltest.AddSkill(t, store, "my-skill", "本文")
	link := filepath.Join(claudeAgent(t).SkillsDir, "my-skill")
	require.NoError(t, os.Mkdir(claudeAgent(t).SkillsDir, 0o755))
	require.NoError(t, os.Symlink(filepath.Join(store, "my-skill"), link))

	_, err := runSkmWithInput("y\n", "remove", "my-skill")
	require.NoError(t, err)

	require.NoFileExists(t, link)
	require.FileExists(t, filepath.Join(store, "my-skill", "SKILL.md"))
}

func TestRemoveMessage(t *testing.T) {
	useTempHome(t)
	mySkill := addClaudeSkill(t, "my-skill", "本文")

	out, err := runSkmWithInput("y\n", "remove", "my-skill")

	require.NoError(t, err)
	require.Equal(t, fmt.Sprintf(`次のフォルダを消します。元には戻せません。
  %s
消しますか？ [y/N] my-skill を消しました（claude-code）
`, mySkill.Path), out)
}
