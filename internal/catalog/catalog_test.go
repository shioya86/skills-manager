package catalog

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSaveAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	want := New()
	want.Skills["my-review"] = Skill{Kind: KindOwn}
	want.Skills["git-commit"] = Skill{
		Kind:        KindExternal,
		Source:      &Source{Repo: "owner/repo", Path: "skills/git-commit", Ref: "main", Commit: "abc"},
		ContentHash: "sha256:00", Pinned: true, PreviousCommit: "def",
	}
	want.Skills["my-commit"] = Skill{
		Kind:       KindOwn,
		ForkedFrom: &Fork{Name: "git-commit", Repo: "owner/repo", Path: "skills/git-commit", Commit: "abc"},
	}
	want.Skills["found"] = Skill{Kind: KindUnknown, ContentHash: "sha256:11"}
	for range 2 { // 2 回目は上書き
		if err := want.Save(path); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(path)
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
		"新しい形":    {`{"version":2,"skills":{},"modes":{}}`, "skm を更新"},
		"番号なし":    {`{"skills":{}}`, "形の番号"},
		"知らない項目":  {`{"version":1,"skills":{},"x":1}`, "unknown field"},
		"余分な内容":   {`{"version":1,"skills":{}} {}`, "JSON"},
		"入手元なし":   {`{"version":1,"skills":{"a":{"kind":"external","contentHash":"h"}}}`, "入手元"},
		"知らない種類":  {`{"version":1,"skills":{"a":{"kind":"other"}}}`, "種類"},
		"外へ出る名前":  {`{"version":1,"skills":{"../a":{"kind":"own"}}}`, "名前"},
		"自作に入手元":  {`{"version":1,"skills":{"a":{"kind":"own","source":{"repo":"r","path":"p","ref":"m","commit":"c"}}}}`, "外部のスキルだけ"},
		"外部にコピー元": {`{"version":1,"skills":{"a":{"kind":"unknown","forkedFrom":{"name":"b","repo":"r","path":"p","commit":"c"}}}}`, "自作のスキルだけ"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "catalog.json")
			if err := os.WriteFile(path, []byte(c.json), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Load(path)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want に %q を含む", err, c.want)
			}
		})
	}
}

func TestSaveKeepsFileWhenInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog.json")
	if err := New().Save(path); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(path)
	bad := New()
	bad.Skills["a"] = Skill{Kind: KindExternal}
	if err := bad.Save(path); err == nil {
		t.Fatal("規則に合わない台帳を書けてしまった")
	}
	after, _ := os.ReadFile(path)
	if string(before) != string(after) {
		t.Error("元の台帳が変わった")
	}
}

func TestAdd(t *testing.T) {
	c := New()
	first := Skill{Kind: KindOwn}

	require.NoError(t, c.Add("my-skill", first))
	require.ErrorContains(t, c.Add("my-skill", Skill{Kind: KindUnknown}), "すでに")

	require.Equal(t, map[string]Skill{"my-skill": first}, c.Skills)
}
