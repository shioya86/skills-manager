// Package claudecode は、Claude Code の設定ファイルを読み書きする。
package claudecode

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

const (
	overridesKey = "skillOverrides"
	off          = "off"
)

// Settings は、Claude Code の設定ファイル（settings.json）の中身。
type Settings map[string]any

// Load は設定ファイルを読む。まだなければ、空の設定を返す。
func Load(path string) (Settings, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Settings{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Claude Code の設定を読めません: %w", err)
	}

	var s Settings
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("Claude Code の設定 %s を読み取れません: %w", path, err)
	}
	return s, nil
}

// Disabled は、スキルがオフになっているかを返す。
func (s Settings) Disabled(skill string) bool {
	return s.overrides()[skill] == off
}

// Disable は、スキルをオフにする。
func (s Settings) Disable(skill string) {
	if s.overrides() == nil {
		s[overridesKey] = map[string]any{}
	}
	s.overrides()[skill] = off
}

// Enable は、オフになっているスキルをオンに戻す。
func (s Settings) Enable(skill string) {
	if s.Disabled(skill) {
		delete(s.overrides(), skill)
	}
	if len(s.overrides()) == 0 {
		delete(s, overridesKey)
	}
}

func (s Settings) overrides() map[string]any {
	overrides, _ := s[overridesKey].(map[string]any)
	return overrides
}

// Save は設定ファイルを書く。
func (s Settings) Save(path string) error {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // 命令の中の && などを、\u0026 に変えないため。
	if err := enc.Encode(s); err != nil {
		return err
	}

	// 途中で失敗しても元の設定が残るよう、別の名前で書いてから入れ替える。
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b.Bytes(), 0o600); err != nil {
		return fmt.Errorf("Claude Code の設定を書けません: %w", err)
	}
	return os.Rename(tmp, path)
}
