package skill

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
)

// Hash は、dir の中身全体を表すハッシュを返す。
// 実行権限と .DS_Store の違いは無視する。dir の中にリンクがあれば、エラーを返す。
func Hash(dir string) (string, error) {
	// dir を一番上とみなす。dir がリンクなら、リンク先の中を見る。
	// https://pkg.go.dev/os#DirFS
	fsys := os.DirFS(dir)
	total := sha256.New()

	// ファイルやフォルダを見つけるたびに、渡した関数を呼ぶ。
	// https://pkg.go.dev/io/fs#WalkDir
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		// Finder で開くだけで作られるファイルなので、スキルの中身として数えない。
		if d.Name() == ".DS_Store" {
			return nil
		}
		// リンクは、フォルダを移すと切れることがある。
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s は普通のファイルではありません", path)
		}

		data, err := fs.ReadFile(fsys, path)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(total, "%x  %s\n", sha256.Sum256(data), path)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("%s のハッシュを計算できません: %w", dir, err)
	}

	return "sha256:" + hex.EncodeToString(total.Sum(nil)), nil
}
