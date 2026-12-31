package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/skilltest"
	"github.com/stretchr/testify/require"
)

// newHome は、Claude Code と Codex を使っている利用者のホームフォルダを作り、skm にそこを見させる。
func newHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.Mkdir(filepath.Join(home, ".claude"), 0o755))
	require.NoError(t, os.Mkdir(filepath.Join(home, ".codex"), 0o755))

	return home
}

// addClaudeSkill は、Claude Code のスキルの置き場所に、content を SKILL.md に持つスキルを作る。
func addClaudeSkill(t *testing.T, home, name, content string) {
	t.Helper()
	skilltest.AddSkill(t, filepath.Join(home, ".claude", "skills"), name, content)
}

// addCodexSkill は、Codex のスキルの置き場所に、content を SKILL.md に持つスキルを作る。
func addCodexSkill(t *testing.T, home, name, content string) {
	t.Helper()
	skilltest.AddSkill(t, filepath.Join(home, ".agents", "skills"), name, content)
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
