// Package codex は、Codex の設定ファイルを読み書きする。
package codex

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/shioya86/skills-manager/internal/skill"
)

const fileName = "config.toml"

// Settings は、Codex の設定ファイル（config.toml）の中身。
// スキルをオフにすると、次のようになる。
//
//	model = "…"
//
//	[[skills.config]]
//	path = "/Users/me/.agents/skills/skill-a/SKILL.md"
//	enabled = false
//
//	[[skills.config]]
//	path = "/Users/me/.agents/skills/skill-b/SKILL.md"
//	enabled = false
//
// https://developers.openai.com/codex/skills
type Settings struct {
	// text は、ファイル全体。TOML として書き直すとコメントが消えるため、文字のまま持つ。
	text string
}

// Load は、configDir の設定ファイルを読む。まだなければ、空の設定を返す。
func Load(configDir string) (*Settings, error) {
	path := filePath(configDir)
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Settings{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Codex の設定を読めません: %w", err)
	}

	s := &Settings{text: string(data)}
	if _, err := s.skillsConfig(); err != nil {
		return nil, fmt.Errorf("Codex の設定 %s を読み取れません: %w", path, err)
	}
	return s, nil
}

// IsDisabled は、スキルがオフになっているかを返す。
func (s *Settings) IsDisabled(sk skill.Skill) bool {
	rules, _ := s.skillsConfig() // 読めることは、Load と Save で確かめる。
	disabled := false
	for _, r := range rules {
		if r.matches(sk) {
			disabled = !r.Enabled // 同じスキルの指定がいくつもあれば、最後のものが効く。
		}
	}
	return disabled
}

// Disable は、スキルをオフにする。
func (s *Settings) Disable(sk skill.Skill) {
	if !s.IsDisabled(sk) {
		s.text += ruleText(sk, false)
	}
}

// Enable は、オフになっているスキルをオンに戻す。
func (s *Settings) Enable(sk skill.Skill) {
	s.text = strings.Replace(s.text, ruleText(sk, false), "", 1)
	if s.IsDisabled(sk) {
		s.text += ruleText(sk, true)
	}
}

// Save は、configDir の設定ファイルを書く。
func (s *Settings) Save(configDir string) error {
	if _, err := s.skillsConfig(); err != nil {
		return fmt.Errorf("Codex の設定を書き換えられません: %w", err)
	}

	// 途中で失敗しても元の設定が残るよう、別の名前で書いてから入れ替える。
	path := filePath(configDir)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(s.text), 0o600); err != nil {
		return fmt.Errorf("Codex の設定を書けません: %w", err)
	}
	// 失敗すると .tmp が残るが、次の保存で上書きされる。
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("Codex の設定を書けません: %w", err)
	}
	return nil
}

// rule は、スキルのオン、オフの指定（[[skills.config]]）。スキルは、名前か SKILL.md の場所で指す。
type rule struct {
	Name    string
	Path    string
	Enabled bool
}

func (r rule) matches(sk skill.Skill) bool {
	if r.Path != "" {
		return realPath(r.Path) == realPath(skillFile(sk))
	}
	// Codex での名前は、SKILL.md の name。なければフォルダの名前になる。
	if sk.Meta.Name != "" {
		return r.Name == sk.Meta.Name
	}
	return r.Name == sk.Name
}

func skillFile(sk skill.Skill) string {
	return filepath.Join(sk.Path, "SKILL.md")
}

// realPath は、リンクをたどった先の場所を返す。Codex も、たどった先で比べる。
func realPath(path string) string {
	real, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path // もうないスキルの指定は、書かれた場所のまま比べる。
	}
	return real
}

func (s *Settings) skillsConfig() ([]rule, error) {
	var file struct {
		Skills struct {
			Config []rule
		}
	}
	err := toml.Unmarshal([]byte(s.text), &file)
	return file.Skills.Config, err
}

// ruleText は、設定ファイルに足す指定を返す。名前はほかのスキルと重なることがあるため、場所で指す。
func ruleText(sk skill.Skill, enabled bool) string {
	return fmt.Sprintf("\n[[skills.config]]\npath = %q\nenabled = %t\n", skillFile(sk), enabled)
}

func filePath(configDir string) string {
	return filepath.Join(configDir, fileName)
}
