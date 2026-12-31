package skill

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// Hash は、dir の中身全体を表すハッシュを返す。
// 実行権限と .DS_Store の違いは無視する。dir の中にリンクがあれば、エラーを返す。
func Hash(dir string) (string, error) {
	// dir を一番上とみなす。dir がリンクなら、リンク先の中を見る。
	// https://pkg.go.dev/os#DirFS
	fsys := os.DirFS(dir)
	list := ""

	// ファイルやフォルダを見つけるたびに、渡した関数を呼ぶ。
	// filepath.WalkDir は、dir がリンクだと中に入らないため使わない。
	// https://pkg.go.dev/io/fs#WalkDir
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// .DS_Store は Finder で開くだけで作られ、中身が違うと誤って判定される。
		if d.IsDir() || d.Name() == ".DS_Store" {
			return nil
		}
		// リンクは、フォルダを移すと切れることがある。
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s は普通のファイルではありません", path)
		}

		sum, err := hashFile(fsys, path)
		if err != nil {
			return err
		}

		list += sum + "  " + path + "\n"
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("%s のハッシュを計算できません: %w", dir, err)
	}

	total := sha256.Sum256([]byte(list))
	return "sha256:" + hex.EncodeToString(total[:]), nil
}

func hashFile(fsys fs.FS, path string) (string, error) {
	f, err := fsys.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
