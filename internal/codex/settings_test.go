package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const original = `# 自分のメモ
model = "some-model"

[tools]
web_search = true # 検索を使う
`

func newConfigDir(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "config.toml"), []byte(content), 0o644))

	return dir
}

func read(t *testing.T, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, "config.toml"))
	require.NoError(t, err)

	return string(data)
}

func TestDisableAndEnable(t *testing.T) {
	dir := newConfigDir(t, original)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save(dir))
	require.Equal(t, original+"\n[[skills.config]]\nname = \"my-skill\"\nenabled = false\n", read(t, dir))

	s, err = Load(dir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	require.False(t, s.IsDisabled("other"))

	s.Enable("my-skill")
	require.NoError(t, s.Save(dir))
	require.Equal(t, original, read(t, dir), "ほかの設定が変わった")
}

func TestEnableRuleWrittenByOthers(t *testing.T) {
	dir := newConfigDir(t, "[[skills.config]]\npath = \"/skills/my-skill/SKILL.md\"\nenabled = false\n")

	s, err := Load(dir)
	require.NoError(t, err)
	require.True(t, s.IsDisabled("my-skill"))
	s.Enable("my-skill")
	require.NoError(t, s.Save(dir))

	s, err = Load(dir)
	require.NoError(t, err)
	require.False(t, s.IsDisabled("my-skill"))
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")
	require.NoError(t, s.Save(dir))

	require.Contains(t, read(t, dir), `name = "my-skill"`)
}

func TestLoadBrokenFile(t *testing.T) {
	_, err := Load(newConfigDir(t, "model ="))

	require.ErrorContains(t, err, "読み取れません")
}

func TestSaveKeepsFileWhenRuleCannotBeAdded(t *testing.T) {
	inline := "[skills]\nconfig = []\n" // この書き方の後ろには、[[skills.config]] を足せない。
	dir := newConfigDir(t, inline)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable("my-skill")

	require.ErrorContains(t, s.Save(dir), "書き換えられません")
	require.Equal(t, inline, read(t, dir))
}
