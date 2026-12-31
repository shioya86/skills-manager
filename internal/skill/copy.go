package skill

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Copy は、src の中身を dst に写す。途中で失敗したときは、写しかけの dst を消す。
// 書き込みと削除は、自分で作った dst の中だけで行う。dst の親は、なければ作り、失敗しても消さない。
// dst がすでにあるときと、dst が src の中にあるときは、何も変えずにエラーを返す。
func Copy(src, dst string) error {
	inside, err := isInside(src, dst)
	if err != nil {
		return err
	}
	if inside {
		return fmt.Errorf("コピー先 %s が、コピー元 %s の中にあります", dst, src)
	}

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

// isInside は、path が dir 自体か、その中にあるかを返す。path はまだなくてもよい。
func isInside(dir, path string) (bool, error) {
	dir, err := realPath(dir)
	if err != nil {
		return false, err
	}

	path, err = filepath.Abs(path)
	if err != nil {
		return false, err
	}
	// まだない部分はリンクをたどれないため、すでにある親までさかのぼって比べる。
	real, err := realPath(path)
	for errors.Is(err, fs.ErrNotExist) {
		path = filepath.Dir(path)
		real, err = realPath(path)
	}
	if err != nil {
		return false, err
	}

	rel, err := filepath.Rel(dir, real)
	if err != nil {
		return false, err
	}

	return filepath.IsLocal(rel), nil
}

// realPath は、途中のリンクをすべてたどった、実際の場所を返す。
func realPath(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}

	return filepath.EvalSymlinks(path)
}
