package skill

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Scan は、dir の直下にあるスキル（SKILL.md を入れたフォルダ）の名前を返す。
// フォルダへのリンクもスキルとして扱う。スキルや dir がなければ、空のスライスを返す。
func Scan(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return []string{}, nil
		}
		return nil, err
	}

	names := []string{}
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name(), "SKILL.md")
		_, err = os.Stat(path)

		if err != nil {
			continue
		}

		names = append(names, entry.Name())
	}

	return names, nil
}
