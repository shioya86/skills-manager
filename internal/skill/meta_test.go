package skill

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseMeta(t *testing.T) {
	data := []byte("---\nname: my-skill\ndescription: 説明です\n---\n\n# 本文\n")

	got, err := ParseMeta(data)
	require.NoError(t, err)
	require.Equal(t, Meta{Name: "my-skill", Description: "説明です"}, got)
}

func TestParseMetaUnclosedHeader(t *testing.T) {
	_, err := ParseMeta([]byte("---\nname: my-skill\n"))
	require.ErrorContains(t, err, "閉じられていません")
}

func TestParseMetaInvalidYAML(t *testing.T) {
	_, err := ParseMeta([]byte("---\ndescription: Use when: x\n---\n"))
	require.ErrorContains(t, err, "解析できません")
}

func TestParseMetaWithoutHeader(t *testing.T) {
	_, err := ParseMeta([]byte("# 本文だけ\n"))
	require.Error(t, err)
}
