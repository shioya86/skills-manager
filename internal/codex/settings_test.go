package codex

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

var mySkill = skill.Skill{Name: "my-skill", Path: "/skills/my-skill"}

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
path = "/skills/my-skill/SKILL.md"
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
	s.Disable(mySkill)
	require.NoError(t, s.Save(dir))

	require.Equal(t, disabledFile, read(t, dir))
}

func TestEnable(t *testing.T) {
	dir := newConfigDir(t, disabledFile)

	s, err := Load(dir)
	require.NoError(t, err)
	s.Enable(mySkill)
	require.NoError(t, s.Save(dir))

	require.Equal(t, enabledFile, read(t, dir))
}

func TestIsDisabled(t *testing.T) {
	s, err := Load(newConfigDir(t, disabledFile))
	require.NoError(t, err)

	require.True(t, s.IsDisabled(mySkill))
	require.False(t, s.IsDisabled(skill.Skill{Name: "other", Path: "/skills/other"}))
}

func TestIsDisabledSameFolderNameElsewhere(t *testing.T) {
	s, err := Load(newConfigDir(t, "[[skills.config]]\npath = \"/other/my-skill/SKILL.md\"\nenabled = false\n"))
	require.NoError(t, err)

	require.False(t, s.IsDisabled(mySkill))
}

func TestIsDisabledByName(t *testing.T) {
	s, err := Load(newConfigDir(t, "[[skills.config]]\nname = \"real-name\"\nenabled = false\n"))
	require.NoError(t, err)

	require.True(t, s.IsDisabled(skill.Skill{Name: "folder", Meta: skill.Meta{Name: "real-name"}}))
	require.False(t, s.IsDisabled(skill.Skill{Name: "real-name", Meta: skill.Meta{Name: "another"}}))
}

func TestIsDisabledThroughLink(t *testing.T) {
	dir := t.TempDir()
	skilltest.AddSkill(t, dir, "real", "本文")
	require.NoError(t, os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "link")))

	s := &Settings{}
	s.Disable(skill.Skill{Name: "real", Path: filepath.Join(dir, "real")})

	require.True(t, s.IsDisabled(skill.Skill{Name: "link", Path: filepath.Join(dir, "link")}))
}

func TestEnableRuleByName(t *testing.T) {
	s, err := Load(newConfigDir(t, "[[skills.config]]\nname = \"my-skill\"\nenabled = false\n"))
	require.NoError(t, err)
	require.True(t, s.IsDisabled(mySkill))

	s.Enable(mySkill)

	require.False(t, s.IsDisabled(mySkill))
}

func TestLoadMissingFile(t *testing.T) {
	dir := t.TempDir()

	s, err := Load(dir)
	require.NoError(t, err)
	s.Disable(mySkill)
	require.NoError(t, s.Save(dir))

	require.Contains(t, read(t, dir), `path = "/skills/my-skill/SKILL.md"`)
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
	s.Disable(mySkill)

	require.ErrorContains(t, s.Save(dir), "書き換えられません")
	require.Equal(t, inline, read(t, dir))
}
