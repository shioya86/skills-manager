package cli

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

// addFromGitHub は、my-skill を skm add で入れ、その後で GitHub に新しい版が出たことにする。
func addFromGitHub(t *testing.T) {
	t.Helper()
	fakeDownload(t)
	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	// $4 は置き場所、$7 はスキルの名前。
	skilltest.FakeGh(t, `mkdir "$4/$7"; echo "新しい本文" > "$4/$7/SKILL.md"`)
}

func skillFile(a agent.Agent) string {
	return filepath.Join(a.SkillsDir, "my-skill", "SKILL.md")
}

func requireContent(t *testing.T, want, path string) {
	t.Helper()
	got, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, want, string(got))
}

func TestUpdate(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	_, err := runSkmWithInput("y\n", "update", "my-skill")
	require.NoError(t, err)

	requireContent(t, "新しい本文\n", skillFile(claudeAgent(t)))
	requireContent(t, "新しい本文\n", skillFile(codexAgent(t)))
}

func TestUpdateRemovesOldFiles(t *testing.T) {
	useTempHome(t)
	skilltest.FakeGh(t, `mkdir "$4/$7"; echo "本文" > "$4/$7/SKILL.md"; echo "古い" > "$4/$7/old.md"`)
	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)
	fakeDownload(t)

	_, err = runSkmWithInput("y\n", "update", "my-skill")
	require.NoError(t, err)

	require.NoFileExists(t, filepath.Join(claudeAgent(t).SkillsDir, "my-skill", "old.md"))
}

func TestUpdateRecordsHash(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	_, err := runSkmWithInput("y\n", "update", "my-skill")
	require.NoError(t, err)

	hash, err := skill.Hash(filepath.Join(claudeAgent(t).SkillsDir, "my-skill"))
	require.NoError(t, err)
	record := loadCatalog(t).Skills["my-skill"]
	require.Equal(t, hash, record.ContentHash)
	require.Equal(t, "owner/repo", record.Source.Repo)
}

func TestUpdateCanceled(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	_, err := runSkmWithInput("n\n", "update", "my-skill")
	require.NoError(t, err)

	requireContent(t, "本文\n", skillFile(claudeAgent(t)))
}

func TestUpdateKeepsEdited(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	require.NoError(t, os.WriteFile(skillFile(codexAgent(t)), []byte("手元で直した"), 0o644))

	_, err := runSkmWithInput("y\n", "update", "my-skill")
	require.NoError(t, err)

	requireContent(t, "本文\n", skillFile(claudeAgent(t)))
	requireContent(t, "手元で直した", skillFile(codexAgent(t)))
}

func TestUpdateForce(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	require.NoError(t, os.WriteFile(skillFile(codexAgent(t)), []byte("手元で直した"), 0o644))

	_, err := runSkmWithInput("y\n", "update", "--force", "my-skill")
	require.NoError(t, err)

	requireContent(t, "新しい本文\n", skillFile(claudeAgent(t)))
	requireContent(t, "新しい本文\n", skillFile(codexAgent(t)))
}

func TestUpdateWithoutName(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	_, err := runSkmWithInput("y\n", "update")
	require.Error(t, err)

	requireContent(t, "本文\n", skillFile(claudeAgent(t)))
}

func TestUpdateAfterPartialFailure(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	require.NoError(t, os.WriteFile(skillFile(claudeAgent(t)), []byte("新しい本文\n"), 0o644))

	_, err := runSkmWithInput("y\n", "update", "my-skill")
	require.NoError(t, err)

	requireContent(t, "新しい本文\n", skillFile(codexAgent(t)))
}

func TestUpdateUnknownSource(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkm("update", "my-skill")

	require.ErrorContains(t, err, "入手元がわかりません")
}

func TestUpdateMessage(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	out, err := runSkmWithInput("y\n", "update", "my-skill")

	require.NoError(t, err)
	require.Equal(t, `my-skill: 新しい版があります
更新しますか？ [y/N] my-skill を更新しました（claude-code、codex）
`, out)
}

func TestUpdateMessageEdited(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	require.NoError(t, os.WriteFile(skillFile(claudeAgent(t)), []byte("手元で直した"), 0o644))

	out, err := runSkm("update", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill: 新しい版がありますが、手元で直しているので、そのままにします\n", out)
}

func TestUpdateMessageLatest(t *testing.T) {
	useTempHome(t)
	fakeDownload(t)
	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	out, err := runSkm("update", "my-skill")

	require.NoError(t, err)
	require.Equal(t, "my-skill: 最新です\n", out)
}
