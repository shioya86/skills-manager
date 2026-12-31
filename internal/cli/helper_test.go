package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

// useTempHome は、HOME を一時フォルダに変え、Claude Code と Codex を使っている状態にする。
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.Mkdir(claudeAgent(t).ConfigDir, 0o755))
	require.NoError(t, os.Mkdir(codexAgent(t).ConfigDir, 0o755))

	return home
}

func claudeAgent(t *testing.T) agent.Agent {
	t.Helper()
	return findAgent(t, agent.IDClaudeCode)
}

func codexAgent(t *testing.T) agent.Agent {
	t.Helper()
	return findAgent(t, agent.IDCodex)
}

func findAgent(t *testing.T, id string) agent.Agent {
	t.Helper()
	all, err := agent.All()
	require.NoError(t, err)
	for _, a := range all {
		if a.ID == id {
			return a
		}
	}
	require.Fail(t, "エージェントがない", id)

	return agent.Agent{}
}

// addClaudeSkill は、Claude Code のスキルの置き場所に、content を SKILL.md に持つスキルを作る。
func addClaudeSkill(t *testing.T, name, content string) skill.Skill {
	t.Helper()
	dir := claudeAgent(t).SkillsDir
	skilltest.AddSkill(t, dir, name, content)

	return skill.Skill{Name: name, Path: filepath.Join(dir, name)}
}

// addCodexSkill は、Codex のスキルの置き場所に、content を SKILL.md に持つスキルを作る。
func addCodexSkill(t *testing.T, name, content string) skill.Skill {
	t.Helper()
	dir := codexAgent(t).SkillsDir
	skilltest.AddSkill(t, dir, name, content)

	return skill.Skill{Name: name, Path: filepath.Join(dir, name)}
}

// breakCodexSettings は、Codex の設定ファイルを、読めない中身にする。
func breakCodexSettings(t *testing.T) {
	t.Helper()
	path := filepath.Join(codexAgent(t).ConfigDir, "config.toml")
	require.NoError(t, os.WriteFile(path, []byte("model ="), 0o644))
}

// fakeDownload は、GitHub につながずに、どのスキルもダウンロードできるようにする。
func fakeDownload(t *testing.T) {
	t.Helper()
	// $4 は置き場所、$7 はスキルの名前。
	skilltest.FakeGh(t, `mkdir "$4/$7"; echo "本文" > "$4/$7/SKILL.md"`)
}

// loadCatalog は、保存された台帳を読む。
func loadCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	path, err := catalogPath()
	require.NoError(t, err)
	c, err := catalog.Load(path)
	require.NoError(t, err)

	return c
}

// breakCatalog は、台帳を、読めない中身にする。
func breakCatalog(t *testing.T) {
	t.Helper()
	path, err := catalogPath()
	require.NoError(t, err)
	require.NoError(t, os.Mkdir(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("{"), 0o644))
}

// runSkm は、ターミナルで skm を実行するのと同じことをし、表示された文を返す。
// 例：runSkm("disable", "my-skill") は、skm disable my-skill と同じ。
func runSkm(args ...string) (string, error) {
	return runSkmWithInput("", args...)
}

// runSkmWithInput は、runSkm と同じことをし、質問には input と答える。
func runSkmWithInput(input string, args ...string) (string, error) {
	var out bytes.Buffer
	root := NewRootCommand()
	root.SetOut(&out)
	root.SetIn(strings.NewReader(input))
	root.SetArgs(args)
	err := root.Execute()

	return out.String(), err
}
