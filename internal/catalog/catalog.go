// Package catalog は、スキルの台帳（catalog.json）の形と規則を持つ。
package catalog

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
)

// FormatVersion は、この版の skm が読み書きできる台帳の形の番号。
const FormatVersion = 1

// Kind はスキルの種類。
type Kind string

const (
	KindOwn      Kind = "own"      // 自作。本体を保管庫の Git に入れる
	KindExternal Kind = "external" // 外部。入手元と版だけを記録する
	KindUnknown  Kind = "unknown"  // 入手元不明。更新と再現の対象にしない
)

// Catalog は台帳の全体。Skills のキーはスキルの名前。
type Catalog struct {
	Version int              `json:"version"`
	Skills  map[string]Skill `json:"skills"`
}

// Skill は台帳の 1 件。有効か退避中かは端末ごとに違うため、ここには持たない。
type Skill struct {
	Kind           Kind    `json:"kind"`
	Source         *Source `json:"source,omitempty"`
	ContentHash    string  `json:"contentHash,omitempty"`
	Pinned         bool    `json:"pinned,omitempty"`
	PreviousCommit string  `json:"previousCommit,omitempty"`
	ForkedFrom     *Fork   `json:"forkedFrom,omitempty"`
}

// Source は外部のスキルの入手元。Ref は更新を追う先、Commit はいま入っている版。
type Source struct {
	Repo   string `json:"repo"`
	Path   string `json:"path"`
	Ref    string `json:"ref"`
	Commit string `json:"commit"`
}

// Fork は、コピーして自作にしたスキルのコピー元。
type Fork struct {
	Name   string `json:"name"`
	Repo   string `json:"repo"`
	Path   string `json:"path"`
	Commit string `json:"commit"`
}

// New は空の台帳を作る。
func New() *Catalog {
	return &Catalog{Version: FormatVersion, Skills: map[string]Skill{}}
}

// Add は、スキルを台帳に足す。同じ名前がすでにあれば、変えずにエラーを返す。
func (c *Catalog) Add(name string, s Skill) error {
	if _, ok := c.Skills[name]; ok {
		return fmt.Errorf("スキル %s は、すでに管理に入っています", name)
	}

	c.Skills[name] = s
	return nil
}

// Load は台帳を読む。知らない項目があれば、書き戻すときに失わないようエラーにする。
func Load(path string) (*Catalog, error) {
	data, err := os.ReadFile(path)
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
		c.Skills = map[string]Skill{}
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

// Save は台帳を書く。途中で失敗しても元の台帳が壊れないよう、別の名前で書いてから置き換える。
func (c *Catalog) Save(path string) error {
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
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

func (s Skill) validate() error {
	switch s.Kind {
	case KindExternal:
		if s.Source == nil || s.Source.Repo == "" || s.Source.Path == "" || s.Source.Ref == "" || s.Source.Commit == "" {
			return errors.New("外部のスキルには、入手元の repo、path、ref、commit が要ります")
		}
		if s.ContentHash == "" {
			return errors.New("外部のスキルには contentHash が要ります")
		}
	case KindOwn, KindUnknown:
		if s.Source != nil || s.Pinned || s.PreviousCommit != "" {
			return errors.New("source、pinned、previousCommit は、外部のスキルだけが持てます")
		}
	default:
		return fmt.Errorf("種類 %q は使えません（own、external、unknown のどれか）", s.Kind)
	}
	if s.ForkedFrom != nil && s.Kind != KindOwn {
		return errors.New("forkedFrom は、自作のスキルだけが持てます")
	}
	return nil
}
