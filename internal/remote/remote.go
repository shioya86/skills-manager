// Package remote は、GitHub にあるスキルを扱う。
package remote

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Download は、repo（owner/repo）にあるスキルを、dir の下にダウンロードする。
func Download(repo, skill, dir string) error {
	if strings.Count(repo, "/") != 1 {
		return fmt.Errorf("リポジトリ %q は、owner/repo の形で書いてください", repo)
	}
	// gh は場所や版の指定も受け取るが、入るフォルダの名前と違ってしまう。
	if strings.ContainsAny(skill, "/@") {
		return fmt.Errorf("スキル %q は、名前だけを書いてください", skill)
	}

	// https://cli.github.com/manual/gh_skill_install
	cmd := exec.Command("gh", "skill", "install", "--dir", dir, "--", repo, skill)
	// gh が書くエラーの文を、stderr に溜める。つながないと捨てられる。
	// https://pkg.go.dev/os/exec#Cmd
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	err := cmd.Run()
	if errors.Is(err, exec.ErrNotFound) {
		return errors.New("GitHub CLI（gh）が要ります。https://cli.github.com から入れてください")
	}
	if err != nil {
		return fmt.Errorf("%s: %w", lastLine(stderr.String()), err)
	}
	return nil
}

// lastLine は、最後の行を返す。gh は、途中の案内の後、最後の行に失敗の理由を書く。
func lastLine(s string) string {
	lines := strings.Split(strings.TrimSpace(s), "\n")
	return lines[len(lines)-1]
}
