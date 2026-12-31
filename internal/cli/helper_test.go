package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/shioya86/skills-manager/internal/agent"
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
	i := slices.IndexFunc(all, func(a agent.Agent) bool { return a.ID == id })
	require.NotEqual(t, -1, i)

	return all[i]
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

// runSkm は、ターミナルで skm を実行するのと同じことをし、表示された文を返す。
// 例：runSkm("disable", "my-skill") は、skm disable my-skill と同じ。
func runSkm(args ...string) (string, error) {
	var out bytes.Buffer
	root := NewRootCommand()
	root.SetOut(&out)
	root.SetArgs(args)
	err := root.Execute()

	return out.String(), err
}
