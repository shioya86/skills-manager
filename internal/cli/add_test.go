package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestAdd(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")

	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	require.FileExists(t, filepath.Join(claudeAgent(t).SkillsDir, "my-skill", "SKILL.md"))
	require.FileExists(t, filepath.Join(codexAgent(t).SkillsDir, "my-skill", "SKILL.md"))
}

func TestAddRecordsSource(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")

	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	hash, err := skill.Hash(filepath.Join(claudeAgent(t).SkillsDir, "my-skill"))
	require.NoError(t, err)
	require.Equal(t, catalog.ManagedSkill{
		Source:      &catalog.Source{Repo: "owner/repo"},
		ContentHash: hash,
	}, loadCatalog(t).Skills["my-skill"])
}

func TestAddAfterFolderDeleted(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")
	sk := addClaudeSkill(t, "my-skill", "本文")
	_, err := runSkm("adopt", "my-skill")
	require.NoError(t, err)
	require.NoError(t, os.RemoveAll(sk.Path))

	_, err = runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	require.Equal(t, &catalog.Source{Repo: "owner/repo"}, loadCatalog(t).Skills["my-skill"].Source)
}

func TestAddBrokenCatalog(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")
	breakCatalog(t)

	_, err := runSkm("add", "owner/repo", "my-skill")
	require.ErrorContains(t, err, "台帳")

	require.NoDirExists(t, claudeAgent(t).SkillsDir)
	require.NoDirExists(t, codexAgent(t).SkillsDir)
}

func TestAddDownloadFailed(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")

	_, err := runSkm("add", "owner/repo", "other")
	require.ErrorContains(t, err, "not found")

	require.NoDirExists(t, claudeAgent(t).SkillsDir)
	require.NoDirExists(t, codexAgent(t).SkillsDir)
}

func TestAddAlreadyInstalled(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")
	addCodexSkill(t, "my-skill", "本文")

	_, err := runSkm("add", "owner/repo", "my-skill")
	require.ErrorContains(t, err, "すでに入っています")

	require.NoDirExists(t, filepath.Join(claudeAgent(t).SkillsDir, "my-skill"))
}

func TestAddWithoutAgents(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	_, err := runSkm("add", "owner/repo", "my-skill")

	require.ErrorContains(t, err, "エージェントが見つかりません")
}

func TestAddMessage(t *testing.T) {
	useTempHome(t)
	skilltest.UseFakeRemote(t, "my-skill")

	out, err := runSkm("add", "owner/repo", "my-skill")

	require.NoError(t, err)
	require.Equal(t, `my-skill を入れました（claude-code、codex）
使う前に、中身を確かめてください。場所は skm info my-skill で確かめられます
`, out)
}
