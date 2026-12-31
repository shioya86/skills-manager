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

// Settings は、Claude Code の設定ファイル（settings.json）。
type Settings struct {
	path string
	// ほかの項目を壊さないよう、skillOverrides のほかは、読んだままの形で持つ。
	fields    map[string]json.RawMessage
	overrides map[string]string
}

// Load は設定ファイルを読む。まだなければ、空の設定を返す。
func Load(path string) (*Settings, error) {
	s := &Settings{path: path, fields: map[string]json.RawMessage{}, overrides: map[string]string{}}

	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, fmt.Errorf("Claude Code の設定を読めません: %w", err)
	}
	if err := json.Unmarshal(data, &s.fields); err != nil {
		return nil, fmt.Errorf("Claude Code の設定 %s を読み取れません: %w", path, err)
	}
	if raw, ok := s.fields[overridesKey]; ok {
		if err := json.Unmarshal(raw, &s.overrides); err != nil {
			return nil, fmt.Errorf("Claude Code の設定 %s の %s を読み取れません: %w", path, overridesKey, err)
		}
	}

	return s, nil
}

// Disabled は、スキルがオフになっているかを返す。
func (s *Settings) Disabled(skill string) bool {
	return s.overrides[skill] == off
}

// Disable は、スキルをオフにする。
func (s *Settings) Disable(skill string) {
	s.overrides[skill] = off
}

// Enable は、オフになっているスキルをオンに戻す。
func (s *Settings) Enable(skill string) {
	if s.Disabled(skill) {
		delete(s.overrides, skill)
	}
}

// Save は、読んだファイルに書き戻す。
func (s *Settings) Save() error {
	delete(s.fields, overridesKey)
	if len(s.overrides) > 0 {
		raw, err := json.Marshal(s.overrides)
		if err != nil {
			return err
		}
		s.fields[overridesKey] = raw
	}

	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // 命令の中の && などを、\u0026 に変えないため。
	if err := enc.Encode(s.fields); err != nil {
		return err
	}

	// 途中で失敗しても元の設定が残るよう、別の名前で書いてから入れ替える。
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b.Bytes(), 0o600); err != nil {
		return fmt.Errorf("Claude Code の設定を書けません: %w", err)
	}
	return os.Rename(tmp, s.path)
}
