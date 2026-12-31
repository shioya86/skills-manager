package skill

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Copy は、src の中身を dst に写す。dst がすでにあれば、何も変えずにエラーを返す。
// 途中で失敗したときは、写しかけの dst を消す。
func Copy(src, dst string) error {
	want, err := Hash(src)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	// 上書きして中身を失わないよう、dst がすでにあれば止める。
	if err := os.Mkdir(dst, 0o755); err != nil {
		return err
	}

	if err := copyFiles(src, dst, want); err != nil {
		return errors.Join(err, os.RemoveAll(dst))
	}

	return nil
}

func copyFiles(src, dst, want string) error {
	// 実行権限も写す。
	// https://pkg.go.dev/os#CopyFS
	if err := os.CopyFS(dst, os.DirFS(src)); err != nil {
		return err
	}

	got, err := Hash(dst)
	if err != nil {
		return err
	}
	if got != want {
		return fmt.Errorf("%s を %s に正しくコピーできませんでした", src, dst)
	}

	return nil
}
