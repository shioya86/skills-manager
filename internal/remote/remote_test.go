package remote

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

func TestDownload(t *testing.T) {
	skilltest.UseFakeRemote(t, "my-skill")
	dir := t.TempDir()

	require.NoError(t, Download("owner/repo", "my-skill", dir))

	require.FileExists(t, filepath.Join(dir, "my-skill", "SKILL.md"))
}

func TestDownloadNotFound(t *testing.T) {
	skilltest.UseFakeRemote(t, "my-skill")

	err := Download("owner/repo", "other", t.TempDir())

	require.ErrorContains(t, err, "not found")
	require.NotContains(t, err.Error(), "Using ref", "途中の案内が混ざっている")
}

func TestDownloadInvalidArguments(t *testing.T) {
	skilltest.UseFakeRemote(t, "my-skill")

	require.ErrorContains(t, Download("repo", "my-skill", t.TempDir()), "owner/repo")
	require.ErrorContains(t, Download("owner/repo", "skills/my-skill", t.TempDir()), "名前だけ")
	require.ErrorContains(t, Download("owner/repo", "my-skill@v1", t.TempDir()), "名前だけ")
}

func TestDownloadWithoutCommand(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	err := Download("owner/repo", "my-skill", t.TempDir())

	require.ErrorContains(t, err, "https://cli.github.com")
}
