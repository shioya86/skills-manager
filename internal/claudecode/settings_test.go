package claudecode

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const original = `{
  "hooks": {
    "Stop": [
      {
        "z": "make && echo <done>",
        "a": 12345678901234567890
      }
    ]
  },
  "tui": "fullscreen"
}
`

func newFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))

	return path
}

func read(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(data)
}

func TestDisableAndEnable(t *testing.T) {
	path := newFile(t, original)

	s, err := Load(path)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save())

	s, err = Load(path)
	require.NoError(t, err)
	require.True(t, s.Disabled("my-skill"))
	require.False(t, s.Disabled("other"))

	s.Enable("my-skill")
	require.NoError(t, s.Save())
	require.Equal(t, original, read(t, path), "ほかの設定が変わった")
}

func TestEnableKeepsOtherOverrides(t *testing.T) {
	path := newFile(t, `{"skillOverrides":{"a":"name-only","b":"off"}}`)

	s, err := Load(path)
	require.NoError(t, err)
	s.Enable("a")
	s.Enable("b")
	require.NoError(t, s.Save())

	require.JSONEq(t, `{"skillOverrides":{"a":"name-only"}}`, read(t, path))
}

func TestLoadMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")

	s, err := Load(path)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save())

	require.JSONEq(t, `{"skillOverrides":{"my-skill":"off"}}`, read(t, path))
}

func TestLoadBrokenFile(t *testing.T) {
	for name, content := range map[string]string{
		"JSON でない":             `{"tui":`,
		"skillOverrides の形が違う": `{"skillOverrides":["a"]}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Load(newFile(t, content))
			require.ErrorContains(t, err, "読み取れません")
		})
	}
}
