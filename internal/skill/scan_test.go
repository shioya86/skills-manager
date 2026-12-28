package skill

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func addSkill(t *testing.T, dir, name string) {
	t.Helper()
	skillDir := filepath.Join(dir, name)

	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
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

	addSkill(t, dir, "my-skill")
	addNonSkill(t, dir, "non-skill")

	got, err := Scan(dir)
	if err != nil {
		t.Fatal(err)
	}

	want := []string{"my-skill"}

	require.Equal(t, want, got)
}

func TestScanFollowsSymlink(t *testing.T) {
	store := t.TempDir()
	dir := t.TempDir()

	// スキル本体の作成
	addSkill(t, store, "linked")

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

	require.Equal(t, want, got)
}

func TestScanMissingDir(t *testing.T) {
	got, err := Scan(filepath.Join(t.TempDir(), "none"))

	if err != nil {
		t.Fatal(err)
	}

	want := []string{}

	require.Equal(t, want, got)
}

func TestScanNoSkills(t *testing.T) {
	dir := t.TempDir()
	addNonSkill(t, dir, "non-skill")

	got, err := Scan(dir)

	require.NoError(t, err)
	require.Equal(t, []string{}, got)
}
