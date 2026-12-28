package skill

import (
	"bytes"
	"errors"
	"fmt"
	"os"

	"go.yaml.in/yaml/v3"
)

// Skill は、フォルダで見つかったスキル 1 つ分の情報。
// Name はフォルダの名前、Path はそのフォルダの場所。
// MetaErr は、SKILL.md から Meta を読めなかった理由で、読めたときは nil。
type Skill struct {
	Name    string
	Path    string
	Meta    Meta
	MetaErr error
}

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

// readMeta は、path にある SKILL.md を読み、Meta を返す。
func readMeta(path string) (Meta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Meta{}, err
	}

	return ParseMeta(data)
}
