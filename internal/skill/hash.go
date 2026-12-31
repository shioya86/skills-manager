package skill

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
)

// Hash は、dir の中身全体を表すハッシュを "sha256:…" の形で返す。
// 中のファイルの相対パスと中身が同じなら、どこに置いたフォルダでも同じ値になる。
// macOS が作る .DS_Store は数えない。中にリンクなどがあれば、エラーを返す。
func Hash(dir string) (string, error) {
	// filepath.WalkDir は dir 自体がリンクだと中に入らないため、os.DirFS を使う。
	fsys := os.DirFS(dir)
	total := sha256.New()

	// WalkDir は名前の順にたどるため、同じ中身なら書き込む順番も同じになる。
	err := fs.WalkDir(fsys, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() == ".DS_Store" {
			return nil
		}
		if !d.Type().IsRegular() {
			return fmt.Errorf("%s は普通のファイルではありません", path)
		}

		sum, err := hashFile(fsys, path)
		if err != nil {
			return err
		}

		_, err = fmt.Fprintf(total, "%s  %s\n", sum, path)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("%s のハッシュを計算できません: %w", dir, err)
	}

	return "sha256:" + hex.EncodeToString(total.Sum(nil)), nil
}

// hashFile は、ファイル 1 つの中身の SHA-256 を 16 進で返す。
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
