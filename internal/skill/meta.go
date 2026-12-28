package skill

import (
	"bytes"
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"
)

// Meta は、SKILL.md の先頭（--- で挟んだ YAML）に書かれた情報のうち、skm が使うもの。
type Meta struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// ParseMeta は、SKILL.md の中身から Meta を読み取る。
// 先頭が --- で挟まれていないときと、YAML として読めないときは、エラーを返す。
func ParseMeta(data []byte) (Meta, error) {
	rest, ok := bytes.CutPrefix(data, []byte("---\n"))
	if !ok {
		return Meta{}, errors.New("SKILL.md の先頭に --- がありません")
	}

	header, _, ok := bytes.Cut(rest, []byte("\n---"))
	if !ok {
		return Meta{}, errors.New("SKILL.md の先頭の --- が閉じられていません")
	}

	var meta Meta
	if err := yaml.Unmarshal(header, &meta); err != nil {
		return Meta{}, fmt.Errorf("SKILL.md の先頭が解析できません: %w", err)
	}

	return meta, nil
}
