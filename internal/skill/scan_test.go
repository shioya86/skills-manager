package skill

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func addSkill(t *testing.T, dir, name, content string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)

	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func names(skills []Skill) []string {
	results := []string{}
	for _, s := range skills {
		results = append(results, s.Name)
	}
	return results
}

func addNonSkill(t *testing.T, dir, name string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)

	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestScan(t *testing.T) {
	dir := t.TempDir()

	addSkill(t, dir, "my-skill", "")
	addNonSkill(t, dir, "non-skill")

	got, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"my-skill"}

	require.Equal(t, want, names(got))
}

func TestScanFollowsSymlink(t *testing.T) {
	store := t.TempDir()
	dir := t.TempDir()

	// スキル本体の作成
	addSkill(t, store, "linked", "")

	// スキルの管理Dirにリンクの作成
	err := os.Symlink(filepath.Join(store, "linked"), filepath.Join(dir, "linked"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"linked"}

	require.Equal(t, want, names(got))
}

func TestScanMissingDir(t *testing.T) {
	got, err := Scan(filepath.Join(t.TempDir(), "none"))

	if err != nil {
		t.Fatal(err)
	}

	want := []Skill{}

	require.Equal(t, want, got)
}

func TestScanNoSkills(t *testing.T) {
	dir := t.TempDir()
	addNonSkill(t, dir, "non-skill")

	got, err := Scan(dir)

	require.NoError(t, err)
	require.Equal(t, []Skill{}, got)
}

func TestScanReadsMeta(t *testing.T) {
	dir := t.TempDir()
	addSkill(t, dir, "my-skill", "---\nname: my-skill\ndescription: 説明です\n---\n")

	got, err := Scan(dir)
	require.NoError(t, err)
	require.Len(t, got, 1)

	require.Equal(t, filepath.Join(dir, "my-skill"), got[0].Path)
	require.Equal(t, "説明です", got[0].Meta.Description)
	require.NoError(t, got[0].MetaErr)
}

func TestScanKeepsBrokenSkill(t *testing.T) {
	dir := t.TempDir()
	addSkill(t, dir, "broken", "# 先頭がない\n")
	addSkill(t, dir, "good", "---\nname: good\ndescription: 読める\n---\n")

	got, err := Scan(dir)
	require.NoError(t, err)
	require.Equal(t, []string{"broken", "good"}, names(got))
	require.Error(t, got[0].MetaErr)
	require.NoError(t, got[1].MetaErr)
}
