package remote

import (
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestDownloadCallsGh(t *testing.T) {
	// 渡された引数を、そのままエラーに出させる。
	skilltest.FakeGh(t, `echo "$@" >&2; exit 1`)

	err := Download("owner/repo", "my-skill", "/dir")

	require.ErrorContains(t, err, "skill install --dir /dir -- owner/repo my-skill")
}

func TestDownloadFailed(t *testing.T) {
	skilltest.FakeGh(t, `echo "途中の案内" >&2; echo "失敗の理由" >&2; exit 1`)

	err := Download("owner/repo", "my-skill", t.TempDir())

	require.EqualError(t, err, "失敗の理由: exit status 1")
}

func TestDownloadInvalidArguments(t *testing.T) {
	require.ErrorContains(t, Download("repo", "my-skill", t.TempDir()), "owner/repo")
	require.ErrorContains(t, Download("owner/repo", "skills/my-skill", t.TempDir()), "名前だけ")
	require.ErrorContains(t, Download("owner/repo", "my-skill@v1", t.TempDir()), "名前だけ")
}

func TestDownloadWithoutCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	err := Download("owner/repo", "my-skill", t.TempDir())

	require.ErrorContains(t, err, "https://cli.github.com")
}
