// Package agent は、skm が対応する AI エージェントと、そのスキルの置き場所を持つ。
package agent

import (
	"os"
	"path/filepath"
)

// エージェントの ID。設定や命令の引数で、エージェントを指すときに使う。
const (
	IDClaudeCode = "claude-code"
	IDCodex      = "codex"
)

// Agent は、スキルを読み込む AI エージェント。
// ConfigDir があれば、この端末で使っているとみなす。SkillsDir は、利用者ごとのスキルの置き場所。
type Agent struct {
	ID        string
	Name      string
	ConfigDir string
	SkillsDir string
}

// ClaudeCode は、Claude Code を返す。home は利用者のホームフォルダ。
func ClaudeCode(home string) Agent {
	return Agent{
		ID:        IDClaudeCode,
		Name:      "Claude Code",
		ConfigDir: filepath.Join(home, ".claude"),
		SkillsDir: filepath.Join(home, ".claude/skills"),
	}
}

// Codex は、Codex を返す。home は利用者のホームフォルダ。
func Codex(home string) Agent {
	return Agent{
		ID:        IDCodex,
		Name:      "Codex",
		ConfigDir: filepath.Join(home, ".codex"),
		SkillsDir: filepath.Join(home, ".agents/skills"),
	}
}

// All は、skm が対応するすべてのエージェントを返す。
func All(home string) []Agent {
	return []Agent{ClaudeCode(home), Codex(home)}
}

// Detect は、この端末で使っているエージェントだけを返す。なければ空のスライスを返す。
func Detect(home string) []Agent {
	agents := []Agent{}
	for _, a := range All(home) {
		if _, err := os.Stat(a.ConfigDir); err != nil {
			continue
		}

		agents = append(agents, a)
	}

	return agents
}
