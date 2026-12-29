package skill

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Scan は、dir の直下にあるスキル（SKILL.md を入れたフォルダ）を返す。
// フォルダへのリンクもスキルとして扱う。スキルや dir がなければ、空のスライスを返す。
// SKILL.md を読めないスキルも除かず、理由を MetaErr に入れて返す。
func Scan(dir string) ([]Skill, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []Skill{}, nil
		}
		return nil, err
	}

	skills := []Skill{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name(), "SKILL.md")
		_, err = os.Stat(path)

		if err != nil {
			continue
		}

		meta, err := readMeta(path)
		skills = append(skills, Skill{
			Name:    entry.Name(),
			Path:    filepath.Join(dir, entry.Name()),
			Meta:    meta,
			MetaErr: err,
		})
	}

	return skills, nil
}
