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
)

const fileName = "config.toml"

// Settings は、Codex の設定ファイル（config.toml）の中身。
// スキルをオフにすると、次のようになる。
//
//	model = "…"
//
//	[[skills.config]]
//	name = "skill-a"
//	enabled = false
//
//	[[skills.config]]
//	name = "skill-b"
//	enabled = false
//
// https://developers.openai.com/codex/skills
type Settings struct {
	// text は、ファイル全体。TOML として書き直すとコメントが消えるため、文字のまま持つ。
	text string
}

// Path は、設定ファイルの場所を返す。
func Path(configDir string) string {
	return filepath.Join(configDir, fileName)
}

// Load は、configDir の設定ファイルを読む。まだなければ、空の設定を返す。
func Load(configDir string) (*Settings, error) {
	path := Path(configDir)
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
func (s *Settings) IsDisabled(skill string) bool {
	rules, _ := s.skillsConfig() // 読めることは、Load と Save で確かめる。
	disabled := false
	for _, r := range rules {
		if r.matches(skill) {
			disabled = !r.Enabled // 同じスキルの指定がいくつもあれば、最後のものが効く。
		}
	}
	return disabled
}

// Disable は、スキルをオフにする。
func (s *Settings) Disable(skill string) {
	if !s.IsDisabled(skill) {
		s.text += ruleText(skill, false)
	}
}

// Enable は、オフになっているスキルをオンに戻す。
func (s *Settings) Enable(skill string) {
	s.text = strings.Replace(s.text, ruleText(skill, false), "", 1)
	if s.IsDisabled(skill) {
		s.text += ruleText(skill, true)
	}
}

// Save は、configDir の設定ファイルを書く。
func (s *Settings) Save(configDir string) error {
	if _, err := s.skillsConfig(); err != nil {
		return fmt.Errorf("Codex の設定を書き換えられません: %w", err)
	}

	// 途中で失敗しても元の設定が残るよう、別の名前で書いてから入れ替える。
	path := Path(configDir)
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

func (r rule) matches(skill string) bool {
	return r.Name == skill || filepath.Base(filepath.Dir(r.Path)) == skill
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

func ruleText(skill string, enabled bool) string {
	return fmt.Sprintf("\n[[skills.config]]\nname = %q\nenabled = %t\n", skill, enabled)
}
