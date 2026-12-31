# skills-manager

AI エージェントのスキル（`SKILL.md` を入れたフォルダ）を、パッケージ管理のように扱うコマンドラインの道具である。
コマンドの名前は `skm` である。

開発中である。いまは、次の命令が動く。

| 命令 | 内容 |
|---|---|
| `skm list` | 入っているスキルと、管理に入っているか、どの AI エージェントに置かれているかを一覧にする。オフのものは `off` と出る |
| `skm info <スキル名>` | スキルの場所と説明を、エージェントごとに表示する |
| `skm adopt <スキル名>` | 今あるスキルを管理に入れる。`~/.skm/catalog.json` に記録するだけで、スキルのフォルダは変えない |
| `skm disable <スキル名>` | Claude Code で、スキルをオフにする。`~/.claude/settings.json` の `skillOverrides` に書くだけで、スキルのフォルダは変えない |
| `skm enable <スキル名>` | オフにしたスキルを、オンに戻す |

対応するエージェントは Claude Code と Codex で、設定のフォルダ（`~/.claude`、`~/.codex`）があるものだけを対象にする。

## ビルド

```sh
go build -o bin/skm ./cmd/skm
go test ./...
```
