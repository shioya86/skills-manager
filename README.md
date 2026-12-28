# skm

AI エージェントのスキル（`SKILL.md` を入れたフォルダ）を、パッケージ管理のように扱うコマンドラインの道具である。

開発中で、いまは `skm --help` と `skm --version` だけが動く。

## ビルド

```sh
go build -o bin/skm ./cmd/skm
go test ./...
```
