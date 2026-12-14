# CLI リファレンス

[クイックスタート](../README.ja.md) · [English](cli.md)

## 設定

非対話設定では新しいプロファイル名を使ってください。同名の設定は確認なしで上書きされます。シェル履歴に秘密情報を直接残さないでください。

```bash
logvalet configure --init-profile work --init-space myspace --init-api-key "${BACKLOG_API_KEY:?}"
logvalet user me --profile work
```

既定の保存先は `~/.config/logvalet/config.toml`（設定）と `~/.config/logvalet/tokens.json`（認証情報）です。

## Zsh 補完

```bash
alias lv=logvalet
eval "$(logvalet completion zsh --short)"
```

## コマンド一覧

| コマンド | 説明 |
|---------|------|
| `configure` | 対話的な設定初期化 |
| `completion zsh` | シェル補完スクリプト生成 |
| `search <KEYWORD>` | 課題・ドキュメント・Wiki をキーワードで横断検索 |
| `digest` | 課題・プロジェクト・ユーザー・チーム・スペースのダイジェスト生成 |
| `issue get <KEY>` | 課題の取得 |
| `issue list` | 課題一覧（フィルタ付き） |
| `issue create` | 課題の作成 |
| `issue update <KEY>` | 課題の更新 |
| `issue comment list <KEY>` | コメント一覧 |
| `issue comment add <KEY>` | コメントの追加 |
| `issue comment update <KEY> <ID>` | コメントの更新 |
| `issue attachment upload <KEY> <FILES>...` | 添付ファイルの追加 |
| `issue attachment list <KEY>` | 添付ファイル一覧 |
| `issue attachment download <KEY> <ID>` | 添付ファイルのダウンロード |
| `issue attachment delete <KEY> <ID>` | 添付ファイルの削除 |
| `issue related list <KEY>` | 関連課題一覧 |
| `issue related add <KEY> <TARGET-ISSUE-ID>` | 関連課題の追加 |
| `issue related remove <KEY> <RELATED-ISSUE-ID>` | 関連付けの解除 |
| `issue context <KEY>` | 課題の判断材料を一括取得（詳細・コメント・分析シグナル・関連課題） |
| `issue stale` | プロジェクトの停滞課題を検出 |
| `project get <KEY>` | プロジェクトの取得 |
| `project list` | プロジェクト一覧 |
| `project blockers <KEY>` | プロジェクトのブロッカー検出（停滞・未アサイン・期限超過） |
| `project health <KEY>` | プロジェクト健全性の統合ビュー |
| `project conventions init` | 規約ファイルを生成 |
| `project conventions validate` | 規約を検証 |
| `project conventions show` | 現在の規約を表示 |
| `project apply` | 規約を反映 |
| `user workload <KEY>` | ユーザー負荷状況の分析 |
| `activity changes --project KEY` | カーソルを使って課題の差分を取得 |
| `activity list` | アクティビティ一覧 |
| `user me` | 認証中のユーザーを確認 |
| `user list` | スペースユーザー一覧 |
| `user get <ID>` | ユーザーの取得 |
| `user activity <ID>` | ユーザーアクティビティ |
| `document get <ID>` | ドキュメントの取得 |
| `document list` | プロジェクト内ドキュメント一覧 |
| `document tree` | ドキュメントツリー |
| `document create` | ドキュメントの作成 |
| `meta status <KEY>` | プロジェクトステータス一覧 |
| `meta category <KEY>` | プロジェクトカテゴリ一覧 |
| `meta version <KEY>` | プロジェクトバージョン一覧 |
| `meta custom-field <KEY>` | カスタムフィールド一覧 |
| `team list` | チーム一覧 |
| `team project <KEY>` | プロジェクトのチーム一覧 |
| `space info` | スペース情報の表示 |
| `space disk-usage` | ディスク使用量の表示 |
| `shared-file list` | プロジェクトの共有ファイル一覧 |
| `shared-file download <FILE-ID>` | 共有ファイルのダウンロード |
| `star add` | スター追加（課題、コメント、Wiki等） |
| `watching list <USER-ID>` | ウォッチ一覧取得（`me` 対応） |
| `watching count <USER-ID>` | ウォッチ件数取得 |
| `watching get <WATCHING-ID>` | ウォッチ詳細取得 |
| `watching add <ISSUE-ID-OR-KEY>` | ウォッチ追加 |
| `watching update <WATCHING-ID>` | ウォッチのメモ更新 |
| `watching delete <WATCHING-ID>` | ウォッチ削除 |
| `watching mark-as-read <WATCHING-ID>` | ウォッチ既読化 |
| `version` | バージョンを表示 |

`activity changes` の使い方は[差分取得と再開](../README.ja.md#課題の差分を取得する)を参照。各課題には `issue_key`、`url`、`activity_ids`、`comments`、`changed_fields` を含みます。

## 分析例

```bash
# 課題のコンテキストを一括取得（related_issues もデフォルトで含む）
logvalet issue context PROJ-123

# 関連課題の取得をスキップ（API 呼び出しを減らす）
logvalet issue context PROJ-123 --no-include-related-issues

# 7日以上更新のない停滞課題を検出
logvalet issue stale -k PROJ --days 7

# コメントを含むブロッカー検出
logvalet project blockers PROJ --days 14 --include-comments

# 完了済みステータスを除いたユーザー負荷分析
logvalet user workload PROJ --exclude-status "完了,却下"

# プロジェクト健全性の統合レポート
logvalet project health PROJ --days 7
```

## プロジェクトの運用規約

変更前に[運用ガイド](conventions-guide.md)を確認してください。

```bash
logvalet project conventions init --from-project PROJ --out conventions.yaml
logvalet project conventions validate --file conventions.yaml
logvalet project apply --file conventions.yaml --dry-run
logvalet project conventions show --project PROJ
logvalet issue create --project-key PROJ --summary "Fix login" --engagement "Example" --dry-run
```

## AI ワークフローコマンド

| コマンド | 説明 |
|---------|------|
| `issue triage-materials <KEY>` | 課題のトリアージ材料を構造化して取得（属性・履歴・類似課題統計・関連課題） |
| `digest weekly -k <PROJECT>` | 週次活動集約（完了・開始・ブロック中の課題） |
| `digest daily -k <PROJECT>` | 日次活動スナップショット |

### 設計方針

logvalet は **deterministic な材料** を提供します。LLM による判断（優先度提案・コメント下書き等）は SKILL 側が担います。

### 利用例

```bash
# 課題のトリアージ材料を取得（related_issues もデフォルトで含む）
logvalet issue triage-materials PROJ-123

# 関連課題の取得をスキップ
logvalet issue triage-materials PROJ-123 --no-include-related-issues

# プロジェクトの週次活動ダイジェスト
logvalet digest weekly -k PROJ

# 日次活動スナップショット
logvalet digest daily -k PROJ
```

## AI インテリジェンスコマンド

| コマンド | 説明 |
|---------|------|
| `issue timeline <KEY>` | 課題のコメント・更新履歴を時系列で取得（意思決定ログの材料） |
| `activity stats` | アクティビティ統計（タイプ別・アクター別・時間帯別・パターン）を集計 |

### 設計方針

logvalet は **deterministic な材料** を提供します。LLM による判断（意思決定の抽出・異常の解釈・リスク評価）は SKILL 側が担います。

### 利用例

```bash
# 意思決定ログ抽出用に課題のタイムラインを取得
logvalet issue timeline PROJ-123

# 特定期間のタイムライン取得
logvalet issue timeline PROJ-123 --since 2026-01-01 --until 2026-03-31

# プロジェクトのアクティビティ統計を取得
logvalet activity stats --scope project -k PROJ

# 期間指定・上位件数指定でアクティビティ統計を取得
logvalet activity stats --scope project -k PROJ --since 2026-01-01T00:00:00Z --until 2026-03-31T23:59:59Z --top-n 10
```

---

## グローバルフラグ

```text
--profile, -p <name>     使用するプロファイル
--format, -f <format>    出力フォーマット: json（デフォルト）, yaml, md, gantt
--pretty                 JSON の整形出力
--config, -c <path>      設定ファイルパス
--api-key <key>          Backlog API キー
--access-token <token>   OAuth アクセストークン
--base-url <url>         Backlog ベース URL
--space, -s <space>      スペースキー
--verbose, -v            詳細出力
--no-color               カラー出力を無効化
```

## 課題のフィルタリング

担当者・ステータス・期限日で課題を絞り込みます:

```bash
# 自分の未完了課題を一覧
logvalet issue list --assignee me --status open -k PROJECT_KEY

# 特定ユーザーの課題を一覧
logvalet issue list --assignee "田中太郎" -k PROJECT_KEY

# チームメンバーの課題を一覧（チーム名または部分一致で指定）
logvalet issue list --assignee "Team A" --status not-closed --due-date this-week

# 期限超過の課題を確認
logvalet issue list --assignee me --due-date overdue -k PROJECT_KEY

# 今日が期限の課題を確認
logvalet issue list --assignee me --due-date today -k PROJECT_KEY

# ステータス名で絞り込み
logvalet issue list --status "未対応,処理中" -k PROJECT_KEY

# ステータスIDで絞り込み
logvalet issue list --status 1

# 全体の完了以外の課題を一覧（プロジェクトキー不要）
logvalet issue list --status not-closed

# 今月が期限の課題を一覧
logvalet issue list --due-date this-month

# 今週が期限の課題を期限順に表示
logvalet issue list --due-date this-week --sort dueDate --order asc

# 特定期間の課題を一覧
logvalet issue list --due-date 2026-03-01:2026-03-31

# 指定日以降が期限の課題を一覧
logvalet issue list --due-date 2026-03-20:

# 指定日までが期限の課題を一覧
logvalet issue list --due-date :2026-03-31

# 複合条件：自分の完了以外の課題を期限順に表示
logvalet issue list --assignee me --status not-closed --sort dueDate --order asc

# 開始日で絞り込み（今月開始の課題）
logvalet issue list --start-date this-month

# 開始日の範囲で絞り込み
logvalet issue list --start-date 2026-03-01:2026-03-31

# --start-date と --due-date を同時指定（AND 条件）
logvalet issue list --start-date this-month --due-date this-month

# 親課題で絞り込み（複数指定可）
logvalet issue list --parent-issue-id 123 --parent-issue-id 456
```

| フラグ | 指定値 | 説明 |
|--------|--------|------|
| `--assignee` | `me`、ユーザーID、ユーザー名、またはチーム名 | 担当者で絞り込み。チーム名（部分一致可）を指定するとチームメンバー全員の課題を表示 |
| `--status` | `open`、`not-closed`、ステータス名（カンマ区切り可）、ステータスID | ステータスで絞り込み。`open` は完了以外。`not-closed` も完了以外（プロジェクトキー不要）。名前/`open` は `-k` 必須 |
| `--due-date` | `today`、`overdue`、`this-week`、`this-month`、`YYYY-MM-DD`、`YYYY-MM-DD:YYYY-MM-DD` | 期限日で絞り込み。日付範囲は開端記法に対応（`:YYYY-MM-DD` または `YYYY-MM-DD:`） |
| `--start-date` | `today`、`this-week`、`this-month`、`YYYY-MM-DD`、`YYYY-MM-DD:YYYY-MM-DD` | 開始日で絞り込み。日付範囲は開端記法に対応。`--due-date` との同時指定可（AND 結合）。 |
| `--parent-issue-id` | 課題ID | 親課題IDで絞り込み。複数指定可。 |
| `--sort` | `dueDate`、`created`、`updated`、`priority`、`status`、`assignee` | 結果のソート対象フィールド |
| `--order` | `asc`、`desc` | ソート順序。デフォルト: `desc` |

注: `--due-date` または `--start-date` 指定時は自動ページング機能で全件取得されます（上限10,000件）。

## ダイジェストコマンド

`digest` コマンドは、期間指定で Backlog データの安定した構造化サマリーを生成します。プロジェクト・ユーザー・チーム・課題でフィルタ可能で、LLM エージェント向けに最適化されたコンパクト機械可読形式で出力されます。

### 利用例

```bash
# 単一課題のコンテキスト付きダイジェスト
logvalet digest unified --issue PROJ-123 --since this-week

# プロジェクト + ユーザーの今月の実績
logvalet digest unified --project PROJ --user "Alice" --since this-month

# 複数プロジェクト + 複数ユーザー
logvalet digest unified --project PROJ --project OPS --user "Alice" --user "Bob" --since this-month

# チームの今週の実績
logvalet digest unified --team 173843 --since this-week

# スペース全体の今月ダイジェスト
logvalet digest unified --since this-month

# カスタム期間
logvalet digest unified --project PROJ --user me --since 2026-03-01 --until 2026-03-31
```

### フラグ

| フラグ | 指定値 | 説明 |
|--------|--------|------|
| `--issue` | 課題キー（例: `PROJ-123`） | 単一課題のダイジェスト。複数指定可。 |
| `--project` | プロジェクトキー（例: `PROJ`） | プロジェクトで絞り込み。複数指定可。 |
| `--user` | `me`、ユーザーID、またはユーザー名 | ユーザーの活動で絞り込み。複数指定可。 |
| `--team` | チームID | チームメンバーの活動で絞り込み。複数指定可。 |
| `--since` | `today`、`this-week`、`this-month`、`YYYY-MM-DD` | 期間開始（必須）。課題は `updatedSince` でフィルタ。 |
| `--until` | `today`、`this-week`、`this-month`、`YYYY-MM-DD` | 期間終了（オプション）。課題は `updatedUntil` でフィルタ。 |
| `--start-date` | `today`、`this-week`、`this-month`、`YYYY-MM-DD` | 課題の開始日（スケジュール）で絞り込み。`--since`/`--until` とは独立。 |
| `--due-date` | `today`、`this-week`、`this-month`、`YYYY-MM-DD` | 課題の期限日（スケジュール）で絞り込み。`--since`/`--until` とは独立。 |

### 補足

- フィルタを指定しない場合、スペース全体の期間別サマリーを生成します
- `--since`/`--until` は更新日時（`updatedSince`/`updatedUntil`）で絞り込みます
- `--start-date`/`--due-date` はスケジュール日付で絞り込み、更新日ウィンドウとは独立して動作します
- ダイジェスト出力には概要統計・主要課題・アクティビティパターンが含まれます

### スケジュール日付フィルタを使ったダイジェスト

```bash
# 今月開始の課題のダイジェスト
logvalet digest unified --project PROJ --since this-month --start-date this-month

# 今週が期限の課題のダイジェスト
logvalet digest unified --project PROJ --since this-month --due-date this-week

# スケジュール日付のみで絞り込み（更新日ウィンドウ不要）
logvalet digest unified --project PROJ --since 2026-03-01 --start-date 2026-03-01 --due-date 2026-03-31
```

## 出力

デフォルト出力は JSON です。`--format` で変更できます:

| フォーマット | 説明 |
|------------|------|
| `json` | 機械可読 JSON（デフォルト） |
| `yaml` | YAML 出力 |
| `md` | リッチ Markdown — 配列はテーブル形式、単体オブジェクトはキー・値リスト形式 |
| `gantt` | Issue 専用 Gantt テーブル — 日付列・経過/残り日数・Backlog URL 付き |

```bash
# Markdown テーブル出力（汎用）
lv issue list --due-date this-month --format md

# YAML 出力
lv issue get PROJ-123 --format yaml
```

### Gantt フォーマット

`--format gantt` を `issue list` と組み合わせると、日付付き Gantt テーブルを生成します。各行に課題キー・件名・開始日/期限日・経過日数・残り日数・Backlog の直接 URL が表示されます。開始日または期限日が設定されていない課題はスキップされ、stderr に警告が出力されます。

```bash
# 今月が期限の課題を Gantt テーブルで表示
logvalet issue list --due-date this-month --format gantt

# プロジェクトで絞り込んだ Gantt テーブル
logvalet issue list -k PROJ --start-date this-month --format gantt
```

## 添付ファイル

課題の添付ファイルを管理します:

```bash
# 課題の添付ファイル一覧を表示
logvalet issue attachment list PROJ-123

# 添付ファイルをダウンロード
logvalet issue attachment download PROJ-123 12345 --output ./file.pdf

# 添付ファイルを削除（--dry-run で確認）
logvalet issue attachment delete PROJ-123 12345 --dry-run
```

## 関連課題

Backlog 公式 API: [一覧](https://developer.nulab.com/ja/docs/backlog/api/2/get-list-of-related-issues/)・[追加](https://developer.nulab.com/ja/docs/backlog/api/2/add-related-issue/)・[解除](https://developer.nulab.com/ja/docs/backlog/api/2/remove-related-issue/)。解除には関連先の課題 ID を指定します。リンク固有の ID ではありません。

```bash
# 課題の関連課題一覧を表示
logvalet issue related list PROJ-123

# 関連課題を追加（target-issue-id は課題キーではなく数値の課題 ID）
logvalet issue related add PROJ-123 456789 --dry-run

# 関連付けを解除（related-issue-id は「related list」が返す関連先の課題 ID）
logvalet issue related remove PROJ-123 789012 --dry-run
```

## 共有ファイル

プロジェクト内の共有ファイルを管理します:

```bash
# プロジェクトの共有ファイル一覧を表示
logvalet shared-file list --project-key PROJ

# 特定ディレクトリ内のファイルを一覧
logvalet shared-file list --project-key PROJ --path "/docs/technical"

# 共有ファイルをダウンロード
logvalet shared-file download --project-key PROJ 12345 --output ./file.pdf
```

## スター

課題・コメント・Wiki・プルリクエストにスターを追加します:

```bash
# 課題にスターを追加
logvalet star add --issue-id 12345

# コメントにスターを追加
logvalet star add --comment-id 67890

# Wiki ページにスターを追加
logvalet star add --wiki-id 123

# プルリクエストにスターを追加（後方互換のため --pr-id も alias として受け付けます）
logvalet star add --pull-request-id 456

# プルリクエストコメントにスターを追加
logvalet star add --pr-comment-id 789
```

## ウォッチ

課題のウォッチを管理 — 担当ではなくても気にかけている課題を追跡:

```bash
# 自分のウォッチ一覧（"me" は認証ユーザーに自動解決）
logvalet watching list me

# ウォッチ件数
logvalet watching count me

# ウォッチ詳細
logvalet watching get 2997876

# 課題をウォッチに追加
logvalet watching add PROJ-123 --note "依存先の課題"

# ウォッチのメモを更新
logvalet watching update 2997876 --note "更新されたメモ"

# ウォッチを削除
logvalet watching delete 2997876

# 既読にする
logvalet watching mark-as-read 2997876
```

## 安全性

書き込み操作は `--dry-run` でリクエストペイロードを確認してから実行できます:

```bash
lv issue create --project-key PROJ --summary "バグ修正" --issue-type "Bug" --dry-run
lv issue comment add PROJ-123 --content-file ./comment.md --dry-run
lv issue attachment delete PROJ-123 12345 --dry-run
```

## Claude Code スキル

logvalet の Claude Code スキル（PM ワークフロー・プロジェクト健全性・リスク分析・アクティビティ分析・課題トリアージ・定期ダイジェストをカバーする 14 スキル）は [`youyo/claude-plugins`](https://github.com/youyo/claude-plugins) マーケットプレース経由で配布しています。

### インストール

```bash
# Claude Code 内で
/plugin marketplace add youyo/claude-plugins
/plugin install logvalet@youyo
```

CLI バイナリは別途インストールが必要です（[インストール](../README.ja.md#インストール)参照）。

### 利用可能なスキル

| スキル | 説明 |
|--------|------|
| `logvalet:logvalet` | PM メタモデルハブ：全スキル一覧・ワークフロー・はじめかたガイド |
| `logvalet:report` | レポート生成・分析（プロジェクト健全性統合対応） |
| `logvalet:my-week` | 週次サマリーとタスク管理（停滞・期限超過シグナル対応） |
| `logvalet:my-next` | 次のタスク・優先順位管理（負荷状況コンテキスト対応） |
| `logvalet:issue-create` | 課題作成ワークフロー（テンプレート付き） |
| `logvalet:health` | プロジェクト健全性チェック（停滞課題・ブロッカー・ユーザー負荷） |
| `logvalet:context` | 課題コンテキスト分析（詳細・コメント・分析シグナル） |
| `logvalet:triage` | トリアージワークフロー：triage-materials をもとに LLM が優先度・担当者を提案 |
| `logvalet:draft` | 課題コンテキストをもとに LLM がコメント下書きを生成 |
| `logvalet:digest-periodic` | 週次・日次ダイジェストの LLM サマリー生成 |
| `logvalet:spec-to-issues` | spec.md を Backlog 課題に分解（SKILL 完結、CLI 不要） |
| `logvalet:decisions` | 課題タイムライン履歴から意思決定ログを抽出・要約 |
| `logvalet:intelligence` | アクティビティ統計を分析して偏り・異常・リスクを検出 |
| `logvalet:risk` | プロジェクトの統合リスク評価・推奨アクションを生成 |

### 旧インストールからの移行

`npx skills add youyo/logvalet` や `/plugin install logvalet@<旧>` で導入していた場合は、先に旧版をアンインストールしてから上記の `claude-plugins` マーケットプレース経由で再インストールしてください。スキルは本リポジトリから直接配布しなくなりました — 本リポジトリは CLI バイナリに集中します。
