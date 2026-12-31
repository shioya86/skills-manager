package cli

import (
	"path/filepath"
	"testing"

	"github.com/shioya86/skills-manager/internal/catalog"
	"github.com/shioya86/skills-manager/internal/skill"
	"github.com/stretchr/testify/require"
)

func TestAdopt(t *testing.T) {
	home := useTempHome(t)
	claude := claudeAgent(t).SkillsDir
	addClaudeSkill(t, "first", "本文")
	addClaudeSkill(t, "second", "本文")
	hash, err := skill.Hash(filepath.Join(claude, "first"))
	require.NoError(t, err)

	out, err := runSkm("adopt", "first")
	require.NoError(t, err)
	require.Equal(t, "first を管理に入れました\n", out)
	_, err = runSkm("adopt", "second")
	require.NoError(t, err)

	c, err := catalog.Load(filepath.Join(home, ".skm", "catalog.json"))
	require.NoError(t, err)
	require.Len(t, c.Skills, 2)
	require.Equal(t, hash, c.Skills["first"].ContentHash)
	after, err := skill.Hash(filepath.Join(claude, "first"))
	require.NoError(t, err)
	require.Equal(t, hash, after, "スキルの中身が変わった")
}

func TestAdoptShownInList(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	before, err := runSkm("list")
	require.NoError(t, err)
	require.Regexp(t, `my-skill +- +yes +-`, before)

	_, err = runSkm("adopt", "my-skill")
	require.NoError(t, err)

	after, err := runSkm("list")
	require.NoError(t, err)
	require.Regexp(t, `my-skill +yes +yes +-`, after)
}

func TestAdoptTwice(t *testing.T) {
	useTempHome(t)
	addClaudeSkill(t, "my-skill", "本文")

	_, err := runSkm("adopt", "my-skill")
	require.NoError(t, err)
	_, err = runSkm("adopt", "my-skill")
	require.ErrorContains(t, err, "すでに")
}

func TestAdoptDifferentContent(t *testing.T) {
	home := useTempHome(t)
	addClaudeSkill(t, "my-skill", "こちら")
	addCodexSkill(t, "my-skill", "あちら")

	_, err := runSkm("adopt", "my-skill")

	require.ErrorContains(t, err, "違います")
	require.NoFileExists(t, filepath.Join(home, ".skm", "catalog.json"))
}

func TestAdoptNotFound(t *testing.T) {
	useTempHome(t)

	_, err := runSkm("adopt", "my-skill")

	require.ErrorContains(t, err, "見つかりません")
}
