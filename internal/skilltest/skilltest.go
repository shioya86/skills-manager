package skilltest

import (
	"os"
	"path/filepath"
	"testing"
)

// AddSkill は dir の下に、content を SKILL.md に持つスキルを作る。
func AddSkill(t *testing.T, dir, name, content string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)

	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// UseFakeRemote は、GitHub につながず、name のスキルだけがあるように見せる。
// gh の代わりに、同じ引数を受け取る小さなスクリプトを使わせる。
func UseFakeRemote(t *testing.T, name string) {
	t.Helper()
	script := `#!/bin/sh
# gh skill install --dir <dir> -- <repo> <skill>
dir=$4
skill=$7
echo "Using ref main" >&2
if [ "$skill" != "` + name + `" ]; then
	echo "skill \"$skill\" not found" >&2
	exit 1
fi
mkdir -p "$dir/$skill"
echo "本文" > "$dir/$skill/SKILL.md"
`
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
}
