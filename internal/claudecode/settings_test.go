package claudecode

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const enabledFile = `{
  "tui": "fullscreen",
  "env": {
    "MESSAGE": "a && b <c>"
  }
}
`

const disabledFile = `{
  "skillOverrides": {
    "my-skill": "off"
  },
  "tui": "fullscreen",
  "env": {
    "MESSAGE": "a && b <c>"
  }
}
`

func newConfigDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filePath(dir), []byte(content), 0o644))

	return dir
}

func read(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filePath(dir))
	require.NoError(t, err)

	return string(data)
}

// ファイル名を間違えても気付けるよう、ここだけは文字で確かめる。
func TestFilePath(t *testing.T) {
	require.Equal(t, "/config/settings.json", filePath("/config"))
}

func TestDisable(t *testing.T) {
	dir := newConfigDir(t, enabledFile)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save(dir))

	require.Equal(t, disabledFile, read(t, dir))
}

func TestEnable(t *testing.T) {
	dir := newConfigDir(t, disabledFile)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Enable("my-skill")
	require.NoError(t, s.Save(dir))

	require.Equal(t, enabledFile, read(t, dir))
}

func TestIsDisabled(t *testing.T) {
	s, err := Load(newConfigDir(t, disabledFile))
	require.NoError(t, err)

	require.True(t, s.IsDisabled("my-skill"))
	require.False(t, s.IsDisabled("other"))
}

func TestEnableKeepsOtherOverrides(t *testing.T) {
	dir := newConfigDir(t, `{"skillOverrides":{"a":"name-only","b":"off"}}`)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Enable("a")
	s.Enable("b")
	require.NoError(t, s.Save(dir))

	require.JSONEq(t, `{"skillOverrides":{"a":"name-only"}}`, read(t, dir))
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save(dir))

	require.JSONEq(t, `{"skillOverrides":{"my-skill":"off"}}`, read(t, dir))
}

func TestLoadBrokenFile(t *testing.T) {
	_, err := Load(newConfigDir(t, `{"tui":`))

	require.ErrorContains(t, err, "読み取れません")
}
