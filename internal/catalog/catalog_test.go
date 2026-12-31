package catalog

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// useTempHome は、ホームを一時フォルダに変え、台帳の場所を返す。
func useTempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	return filepath.Join(home, ".skm", "catalog.json")
}

func TestSaveAndLoad(t *testing.T) {
	path := useTempHome(t)
	want := New()
	want.Skills["my-review"] = ManagedSkill{}
	want.Skills["git-commit"] = ManagedSkill{
		Source:      &Source{Repo: "owner/repo"},
		ContentHash: "sha256:00",
	}
	want.Skills["found"] = ManagedSkill{ContentHash: "sha256:11"}
	for range 2 { // 2 回目は上書き
		if err := want.Save(); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
	entries, _ := os.ReadDir(filepath.Dir(path))
	if len(entries) != 1 {
		t.Errorf("一時ファイルが残っている: %v", entries)
	}
}

func TestLoadRejects(t *testing.T) {
	cases := map[string]struct{ json, want string }{
		"新しい形":   {`{"version":2,"skills":{},"modes":{}}`, "skm を更新"},
		"番号なし":   {`{"skills":{}}`, "形の番号"},
		"知らない項目": {`{"version":1,"skills":{},"x":1}`, "unknown field"},
		"余分な内容":  {`{"version":1,"skills":{}} {}`, "JSON"},
		"入手元が不足": {`{"version":1,"skills":{"a":{"contentHash":"h","source":{}}}}`, "repo が要ります"},
		"ハッシュなし": {`{"version":1,"skills":{"a":{"source":{"repo":"r"}}}}`, "contentHash が要ります"},
		"外へ出る名前": {`{"version":1,"skills":{"../a":{}}}`, "名前"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := useTempHome(t)
			require.NoError(t, os.Mkdir(filepath.Dir(path), 0o755))
			if err := os.WriteFile(path, []byte(c.json), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want に %q を含む", err, c.want)
			}
		})
	}
}

func TestSaveKeepsFileWhenInvalid(t *testing.T) {
	path := useTempHome(t)
	if err := New().Save(); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	bad := New()
	bad.Skills["a"] = ManagedSkill{Source: &Source{}}
	if err := bad.Save(); err == nil {
		t.Fatal("規則に合わない台帳を書けてしまった")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("元の台帳が変わった")
	}
}

func TestAdd(t *testing.T) {
	c := New()
	source := &Source{Repo: "owner/repo"}

	require.NoError(t, c.Add("my-skill", source, "前"))
	require.ErrorContains(t, c.Add("my-skill", nil, "後"), "すでに")

	require.Equal(t, map[string]ManagedSkill{
		"my-skill": {Source: source, ContentHash: "前"},
	}, c.Skills)
}

func TestRemove(t *testing.T) {
	c := New()
	require.NoError(t, c.Add("first", nil, "hash"))
	require.NoError(t, c.Add("second", nil, "hash"))

	c.Remove("first")

	require.NotContains(t, c.Skills, "first")
	require.Contains(t, c.Skills, "second")
}
