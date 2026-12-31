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

// FakeGh は、本物の gh の代わりに、シェルスクリプトの script が動くようにする。
func FakeGh(t *testing.T, script string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "gh"), []byte("#!/bin/sh\n"+script), 0o755); err != nil {
		t.Fatal(err)
	}
	// PATH の先頭にあるものが、先に使われる。
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
}
