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
	// os.DirFS は、dir を一番上とみなす入れ物を返す。中のファイルは "SKILL.md" のような相対パスで指す。
	// dir 自体がリンクのときは、リンク先のフォルダを一番上とみなす。
	fsys := os.DirFS(dir)

	// sha256.New は、書き込まれた内容からハッシュを計算する入れ物を返す。結果は最後に Sum で取り出す。
	total := sha256.New()

	// fs.WalkDir は、"."（一番上）から名前の順にたどり、ファイルやフォルダを見つけるたびに、渡した関数を呼ぶ。
	//   path: 見つけたものの相対パス
	//   d:    見つけたものの名前や種類
	//   err:  フォルダを読めなかったときなどの理由
	// 渡した関数が nil を返すと次へ進み、エラーを返すとそこで止まって、WalkDir がそのエラーを返す。
	// 見つけたものは返さないため、結果は外の total にためる。
	// 名前の似た filepath.WalkDir は、渡したフォルダ自体がリンクだと中に入らないため、使わない。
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

		// Fprintf は、画面ではなく、1 つ目の引数（ここでは total）に書き込む。
		_, err = fmt.Fprintf(total, "%s  %s\n", sum, path)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("%s のハッシュを計算できません: %w", dir, err)
	}

	// Sum は計算結果をバイト列で返す。引数は結果の前に付けるもので、要らないため nil を渡す。
	return "sha256:" + hex.EncodeToString(total.Sum(nil)), nil
}

func hashFile(fsys fs.FS, path string) (string, error) {
	f, err := fsys.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	// io.Copy は、f を少しずつ読んで h に書き込む。大きいファイルでも、全体をメモリに載せずに済む。
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
