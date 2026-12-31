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
	want.Skills["my-review"] = ManagedSkill{}
	want.Skills["git-commit"] = ManagedSkill{
		Source:      &Source{Repo: "owner/repo", Path: "skills/git-commit", Ref: "main", Commit: "abc"},
		ContentHash: "sha256:00", Pinned: true, PreviousCommit: "def",
	}
	want.Skills["my-commit"] = ManagedSkill{
		ForkedFrom: &Fork{Name: "git-commit", Repo: "owner/repo", Path: "skills/git-commit", Commit: "abc"},
	}
	want.Skills["found"] = ManagedSkill{ContentHash: "sha256:11"}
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
		"新しい形":     {`{"version":2,"skills":{},"modes":{}}`, "skm を更新"},
		"番号なし":     {`{"skills":{}}`, "形の番号"},
		"知らない項目":   {`{"version":1,"skills":{},"x":1}`, "unknown field"},
		"余分な内容":    {`{"version":1,"skills":{}} {}`, "JSON"},
		"入手元が不足":   {`{"version":1,"skills":{"a":{"contentHash":"h","source":{"repo":"r","path":"p","ref":"m"}}}}`, "commit が要ります"},
		"ハッシュなし":   {`{"version":1,"skills":{"a":{"source":{"repo":"r","path":"p","ref":"m","commit":"c"}}}}`, "contentHash が要ります"},
		"外へ出る名前":   {`{"version":1,"skills":{"../a":{}}}`, "名前"},
		"入手元なしで固定": {`{"version":1,"skills":{"a":{"pinned":true}}}`, "入手元のあるスキルだけ"},
		"入手元とコピー元": {`{"version":1,"skills":{"a":{"contentHash":"h","source":{"repo":"r","path":"p","ref":"m","commit":"c"},"forkedFrom":{"name":"b","repo":"r","path":"p","commit":"c"}}}}`, "入手元のないスキルだけ"},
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
	bad.Skills["a"] = ManagedSkill{Source: &Source{}}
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
	source := &Source{Repo: "owner/repo"}

	require.NoError(t, c.Add("my-skill", source, "前"))
	require.ErrorContains(t, c.Add("my-skill", nil, "後"), "すでに")

	require.Equal(t, map[string]ManagedSkill{
		"my-skill": {Source: source, ContentHash: "前"},
	}, c.Skills)
}

func TestUpdatable(t *testing.T) {
	require.True(t, ManagedSkill{Source: &Source{}}.Updatable())
	require.False(t, ManagedSkill{}.Updatable())
}
