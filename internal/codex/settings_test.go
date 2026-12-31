package codex

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

const enabledFile = `# 自分のメモ
model = "some-model"

[tools]
web_search = true # 検索を使う
`

const disabledFile = `# 自分のメモ
model = "some-model"

[tools]
web_search = true # 検索を使う

[[skills.config]]
name = "my-skill"
enabled = false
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
	require.Equal(t, "/config/config.toml", filePath("/config"))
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
