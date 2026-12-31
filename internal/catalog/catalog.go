// Package catalog は、スキルの台帳（catalog.json）の形と規則を持つ。
package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
)

// FormatVersion は、この版の skm が読み書きできる台帳の形の番号。
const FormatVersion = 1

// Catalog は台帳の全体。Skills のキーはスキルの名前。
type Catalog struct {
	Version int                     `json:"version"`
	Skills  map[string]ManagedSkill `json:"skills"`
}

// ManagedSkill は台帳の 1 件。スキルの本体ではなく、管理のための記録だけを持つ。
// 有効か退避中かは端末ごとに違うため、ここには持たない。
type ManagedSkill struct {
	Source      *Source `json:"source,omitempty"`
	ContentHash string  `json:"contentHash,omitempty"`
}

// Source は外部のスキルの入手元。Repo は owner/repo の形。
type Source struct {
	Repo string `json:"repo"`
}

// New は空の台帳を作る。
func New() *Catalog {
	return &Catalog{Version: FormatVersion, Skills: map[string]ManagedSkill{}}
}

// Add は、スキルを台帳に足す。source は入手元で、不明なら nil。同じ名前がすでにあれば、エラーを返す。
func (c *Catalog) Add(name string, source *Source, hash string) error {
	if _, ok := c.Skills[name]; ok {
		return fmt.Errorf("スキル %s は、すでに管理に入っています", name)
	}

	c.Skills[name] = ManagedSkill{Source: source, ContentHash: hash}
	return nil
}

// Remove は、スキルを台帳から外す。台帳になければ、何もしない。
func (c *Catalog) Remove(name string) {
	delete(c.Skills, name)
}

// filePath は、台帳の場所を返す。
func filePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".skm", "catalog.json"), nil
}

// Load は台帳を読む。まだなければ、空の台帳を返す。知らない項目があれば、書き戻すときに失わないようエラーにする。
func Load() (*Catalog, error) {
	path, err := filePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return New(), nil
	}
	if err != nil {
		return nil, fmt.Errorf("台帳を読めません: %w", err)
	}
	// 形の番号を先に確かめ、新しい形の台帳には「skm が古い」と伝える。
	var head struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(data, &head); err != nil {
		return nil, fmt.Errorf("台帳 %s の JSON を読み取れません: %w", path, err)
	}
	if head.Version > FormatVersion {
		return nil, fmt.Errorf("台帳の形（%d）が、この skm の対応する形（%d）より新しいです。skm を更新してください", head.Version, FormatVersion)
	}
	var c Catalog
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil {
		return nil, fmt.Errorf("台帳 %s の形が正しくありません: %w", path, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("台帳 %s の終わりに余分な内容があります", path)
	}
	if c.Skills == nil {
		c.Skills = map[string]ManagedSkill{}
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Save は台帳を書く。途中で失敗しても元の台帳が壊れないよう、別の名前で書いてから置き換える。
func (c *Catalog) Save() error {
	path, err := filePath()
	if err != nil {
		return err
	}
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("台帳を書けません: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".catalog-*.json")
	if err != nil {
		return fmt.Errorf("台帳を書けません: %w", err)
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(append(data, '\n'))
	if err := errors.Join(err, tmp.Chmod(0o644), tmp.Sync(), tmp.Close()); err != nil {
		return fmt.Errorf("台帳を書けません: %w", err)
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return fmt.Errorf("台帳を書けません: %w", err)
	}
	return nil
}

// Agent Skills の仕様に合わせる。名前はフォルダ名にもなるため、「..」や「/」も通さない。
var namePattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const maxNameLength = 64

// Validate は台帳の規則を確かめる。
func (c *Catalog) Validate() error {
	if c.Version != FormatVersion {
		return fmt.Errorf("台帳の形の番号が正しくありません: %d", c.Version)
	}
	var errs []error
	for name, s := range c.Skills {
		if len(name) > maxNameLength || !namePattern.MatchString(name) {
			errs = append(errs, fmt.Errorf("スキルの名前 %q は使えません（英小文字、数字、ハイフンで %d 文字以内）", name, maxNameLength))
		}
		if err := s.validate(); err != nil {
			errs = append(errs, fmt.Errorf("スキル %s: %w", name, err))
		}
	}
	return errors.Join(errs...)
}

func (s ManagedSkill) validate() error {
	if s.Source == nil {
		return nil
	}

	if s.Source.Repo == "" {
		return errors.New("入手元には repo が要ります")
	}
	if s.ContentHash == "" {
		return errors.New("入手元のあるスキルには contentHash が要ります")
	}
	return nil
}
