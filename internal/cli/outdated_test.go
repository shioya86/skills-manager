package cli

import (
	"os"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestOutdated(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)

	out, err := runSkm("outdated")

	require.NoError(t, err)
	require.Equal(t, "my-skill: 新しい版があります\n", out)
}

func TestOutdatedChangesNothing(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	before := loadCatalog(t)

	_, err := runSkm("outdated")
	require.NoError(t, err)

	requireContent(t, "本文\n", skillFile(claudeAgent(t)))
	require.Equal(t, before, loadCatalog(t))
}

func TestOutdatedEdited(t *testing.T) {
	useTempHome(t)
	addFromGitHub(t)
	require.NoError(t, os.WriteFile(skillFile(claudeAgent(t)), []byte("手元で直した"), 0o644))

	out, err := runSkm("outdated")

	require.NoError(t, err)
	require.Equal(t, "my-skill: 新しい版がありますが、手元で直しています\n", out)
}

func TestOutdatedLatest(t *testing.T) {
	useTempHome(t)
	fakeDownload(t)
	_, err := runSkm("add", "owner/repo", "my-skill")
	require.NoError(t, err)

	out, err := runSkm("outdated")

	require.NoError(t, err)
	require.Equal(t, "my-skill: 最新です\n", out)
}

func TestOutdatedContinuesAfterFailure(t *testing.T) {
	useTempHome(t)
	fakeDownload(t)
	for _, name := range []string{"broken", "my-skill"} {
		_, err := runSkm("add", "owner/repo", name)
		require.NoError(t, err)
	}
	// broken だけ失敗させる。$4 は置き場所、$7 はスキルの名前。
	skilltest.FakeGh(t, `if [ "$7" = broken ]; then echo "失敗の理由" >&2; exit 1; fi
mkdir "$4/$7"; echo "本文" > "$4/$7/SKILL.md"`)

	out, err := runSkm("outdated")

	require.ErrorContains(t, err, "1 件")
	require.Equal(t, "broken: 調べられません（失敗の理由: exit status 1）\nmy-skill: 最新です\n", out)
}

func TestOutdatedSkipsUnknownSource(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	out, err := runSkm("outdated")

	require.NoError(t, err)
	require.Equal(t, "skm add で入れたスキルはありません\n", out)
}
