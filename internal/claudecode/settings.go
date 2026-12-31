// Package claudecode は、Claude Code の設定ファイルを読み書きする。
package claudecode

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const (
	fileName = "settings.json"
	off      = "off"
)

// Settings は、Claude Code の設定ファイル（settings.json）の中身。
// スキルをオフにすると、次のようになる。
//
//	{
//	  "skillOverrides": {
//	    "skill-a": "off",
//	    "skill-b": "off"
//	  },
//	  "hooks": { … }
//	}
//
// https://code.claude.com/docs/en/skills#override-skill-visibility-from-settings
type Settings struct {
	SkillOverrides map[string]string `json:"skillOverrides,omitempty"`
	// Others は、ほかのすべての設定。embed を付けると、上にない項目がここに入る。
	// https://pkg.go.dev/encoding/json/v2
	Others jsontext.Value `json:",embed"`
}

// Path は、設定ファイルの場所を返す。
func Path(configDir string) string {
	return filepath.Join(configDir, fileName)
}

// Load は、configDir の設定ファイルを読む。まだなければ、空の設定を返す。
func Load(configDir string) (*Settings, error) {
	path := Path(configDir)
	s := &Settings{}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Claude Code の設定を読めません: %w", err)
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, fmt.Errorf("Claude Code の設定 %s を読み取れません: %w", path, err)
	}

	return s, nil
}

// IsDisabled は、スキルがオフになっているかを返す。
func (s *Settings) IsDisabled(skill string) bool {
	return s.SkillOverrides[skill] == off
}

// Disable は、スキルをオフにする。
func (s *Settings) Disable(skill string) {
	if s.SkillOverrides == nil {
		s.SkillOverrides = map[string]string{}
	}
	s.SkillOverrides[skill] = off
}

// Enable は、オフになっているスキルをオンに戻す。
func (s *Settings) Enable(skill string) {
	if s.IsDisabled(skill) {
		delete(s.SkillOverrides, skill)
	}
}

// Save は、configDir の設定ファイルを書く。
func (s *Settings) Save(configDir string) error {
	// Deterministic は、マップの順番を固定する。ないと、保存するたびに並びが変わることがある。
	data, err := json.Marshal(s, json.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return err
	}

	// 途中で失敗しても元の設定が残るよう、別の名前で書いてから入れ替える。
	path := Path(configDir)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("Claude Code の設定を書けません: %w", err)
	}
	// 失敗すると .tmp が残るが、次の保存で上書きされる。
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("Claude Code の設定を書けません: %w", err)
	}
	return nil
}
