# logvalet

[English](README.md) · [CLI リファレンス](docs/cli.ja.md)

[Backlog](https://backlog.com/) の課題・コメント・活動履歴を、スクリプトやコーディングエージェントが扱いやすい JSON にまとめる CLI です。

Logvalet は CLI 専用です。`mcp` と `mcp-stdio` は廃止しました。リモート MCP は独立した認証設定を持つ別サービス [Logbutler](https://github.com/youyo/logbutler) を参照してください。

## インストール

Homebrew または Go でインストールします。

```bash
brew install youyo/tap/logvalet
# または
go install github.com/youyo/logvalet/cmd/logvalet@latest
```

## クイックスタート

`logvalet configure` で対話形式の設定を行います。プロファイル名 `work`、スペース名、ベース URL、API キーを入力します。既存の既定プロファイルは変わらないため、利用する名前を明示します。`OPS` と `OPS-123` は自分のプロジェクトキーと課題キーに置き換えてください。

```bash
logvalet configure
export LOGVALET_PROFILE=work
logvalet user me
logvalet issue context OPS-123
logvalet issue list -k OPS --assignee me --status not-closed
logvalet digest unified --project OPS --user me --since this-week
```

書き込みは `--dry-run` でプレビューし、プロファイルと内容を確認してからフラグを外します。

```bash
logvalet issue create --project-key OPS --summary "Fix login" --dry-run
```

## 課題の差分を取得する

Bash と `jq` が必要です。接続先・アカウント・プロジェクトごとに別のファイルを使います。初回だけ `--init` で最新の活動を起点にします。過去の履歴は返りません。

```bash
set -eo pipefail
export LOGVALET_PROFILE=work
checkpoint=work-OPS.cursor
cursor=$(logvalet activity changes --project OPS --init --format json | jq -er '.next_cursor')
(set -C; printf '%s\n' "$cursor" > "$checkpoint")
```

次回からは同じディレクトリで以下を実行します。ループ内の最初の `jq` を実際の処理に置き換え、成功後にだけカーソルを保存します。変更が空のページでも保存が必要です。

```bash
set -eo pipefail
export LOGVALET_PROFILE=work
checkpoint=work-OPS.cursor
cursor=$(cat "$checkpoint")
while true; do
  page=$(logvalet activity changes --project OPS --cursor "$cursor" --format json)
  jq -c '.changes[]' <<< "$page"
  cursor=$(jq -er '.next_cursor' <<< "$page")
  printf '%s\n' "$cursor" > "$checkpoint.tmp"
  mv "$checkpoint.tmp" "$checkpoint"
  [[ $(jq -r '.has_more' <<< "$page") == true ]] || break
done
```

`--limit` は課題ではなく活動の件数です（1〜98、既定98）。単一課題のイベント（種別1〜4）をページ内で課題ごとにまとめます。一括更新など対象外の活動でもカーソルは進みます。再試行時は `activity_ids` で重複を除いてください。完全な監査ログではありません。

## 詳細

- [コマンド、絞り込み、出力形式、Claude Code スキル](docs/cli.ja.md)
- [プロジェクトの運用規約](docs/conventions-guide.md)

```bash
logvalet --help
logvalet activity changes --help
```

## ライセンス

MIT
