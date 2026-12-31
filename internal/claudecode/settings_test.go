package claudecode

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const original = `{
  "tui": "fullscreen",
  "hooks": {
    "Stop": [
      {
        "command": "make && echo <done>",
        "timeout": 10
      }
    ]
  }
}
`

func newConfigDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "settings.json"), []byte(content), 0o644))

	return dir
}

func read(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	require.NoError(t, err)

	return string(data)
}

func TestDisableAndEnable(t *testing.T) {
	dir := newConfigDir(t, original)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save(dir))
	disabled := strings.Replace(original, "{\n", "{\n  \"skillOverrides\": {\n    \"my-skill\": \"off\"\n  },\n", 1)
	require.Equal(t, disabled, read(t, dir))

	s, err = Load(dir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.False(t, s.IsDisabled("other"))

	s.Enable("my-skill")
	require.False(t, s.IsDisabled("my-skill"))
	require.NoError(t, s.Save(dir))
	require.Equal(t, original, read(t, dir), "ほかの設定が変わった")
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
