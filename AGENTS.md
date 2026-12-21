# AGENTS.md

このリポジトリで作業するエージェントへの指示。

## プロジェクト概要

`logvalet` は Backlog 向けの LLM-first CLIです。Backlog REST API の薄いラッパーではなく、Claude Code や Codex などのエージェントが扱いやすい、安定したコンパクトな JSON digest を返すことを主目的にしています。

- モジュール: `github.com/youyo/logvalet`（リポジトリ: `github.com/youyo/logvalet`）
- バイナリ: `logvalet`
- 推奨エイリアス: `lv`
- 設定ファイル: `~/.config/logvalet/config.toml`
- トークンストア: `~/.config/logvalet/tokens.json`

実エントリポイントは `cmd/logvalet/main.go`、Kong の root command 定義は `internal/cli/root.go`。CLI 実行経路は `internal/cli/runner.go` で config → credentials → Backlog client → renderer を組み立てる。Backlog API は `internal/backlog.Client` interface 越しに扱う。分析ロジックは `internal/analysis/`。

## 技術スタック

- Go 1.26.12（mise で管理）
- CLI: Kong
- OAuth / 認証: `internal/credentials`
- リリース: GoReleaser, GitHub Actions, Homebrew tap
- 配布: GitHub Releases + Homebrew tap (`youyo/homebrew-tap`)

## 主要ディレクトリ

- `cmd/logvalet`: CLI エントリポイント。
- `internal/cli`: Kong のサブコマンド定義と実行処理。
- `internal/app`: アプリケーション共通（exit code 等）。
- `internal/backlog`: Backlog API クライアント、リクエストオプション、mock client。
- `internal/config`: config.toml ローダー。
- `internal/conventions`: 運用規約（スキーマ / 検証 / 差分計画 / 適用）。
- `internal/domain`: Backlog API レスポンスに対応するドメイン型。
- `internal/digest`: issue / project / document / activity などの agent-friendly digest 生成。
- `internal/analysis`: stale issue、blocker、health、workload、timeline、triage などの決定論的分析。
- `internal/credentials`: API key / OAuth credential 解決と token 管理。
- `internal/render`: JSON / YAML / Markdown / gantt renderer。stdout は機械可読結果用。
- `internal/version`: バージョン情報（GoReleaser ldflags）。
- `internal/e2e`: 実 API を使う E2E（build tag: e2e）。
- `e2e`: CLI の E2E（Node.js。ローカルの Backlog スタブを使う）。
- `docs/specs`: 仕様・設計メモ。実装とズレている可能性があるため、コードを最終確認する。
- `plans`: ロードマップとマイルストーン別の実装計画（「ロードマップ」節を参照）。
- `skills`: エージェント向けスキル定義（SKILL.md）。

## 設計仕様

詳細な設計仕様は以下を参照:

- `docs/specs/logvalet_full_design_spec_with_architecture.md` — 完全な設計仕様書
- `docs/specs/logvalet_SKILL.md` — スキル定義
- `docs/conventions-guide.md` — 運用規約（conventions）導入ガイド
- `docs/adr/` — 設計判断の記録（ADR）

規約導入済みプロジェクトでは、作業前に `logvalet project conventions show --project KEY` で運用規約と用語集を読む（`skills/logvalet/SKILL.md` 参照）。

## ロードマップ

- `plans/` にロードマップとマイルストーン計画がある。`plans/logvalet-roadmap.md`（最初の MVP。完了し roadmap-v2 に移行済み）、`plans/logvalet-roadmap-v2.md`、`plans/logvalet-roadmap-v3.md`、機能別の `plans/*-roadmap.md`（backlog-oauth / document-search / linear-conventions / mcp-2026-07-28 / multi-space / reliability）。各マイルストーンの詳細計画は主に `plans/logvalet-m{NN}-{slug}.md`（NN は一意でない）。自動命名のファイルも混在する。
- 各ロードマップのステータスは冒頭の表で確認する。古い計画が実装と食い違うことがあるため、コードとテストを優先する。

## 開発コマンド

Go は `go.mod` / `mise.toml` ともに `1.26.12`。

- Build: `mise run build`（実体: `go build -o logvalet ./cmd/logvalet/`）
- Unit test: `mise run test`（実体: `go test ./...`）
- Vet: `mise run vet`（実体: `go vet ./...`）
- Full local check: `mise run lint`（`mise run vet` → `mise run test`）
- Focused test: `go test ./internal/<pkg>/... -run TestName`
- CLI E2E: `cd e2e && npm ci --ignore-scripts && npm test`（ローカルの Backlog スタブを使用）
- Live Backlog E2E: `go test -tags e2e ./internal/e2e/` with `LOGVALET_E2E_API_KEY`, `LOGVALET_E2E_SPACE`, `LOGVALET_E2E_PROJECT_KEY`; `LOGVALET_E2E_ISSUE_KEY` は任意。
- PR CI では vet・build・test・CLI E2E を実行。完了前にローカルで `mise run lint` を必ず実行する。

代表的な利用例:

```bash
logvalet configure --init-profile work --init-space myspace --init-api-key YOUR_API_KEY
logvalet user me
logvalet issue get PROJ-123
logvalet issue list -k PROJ --status not-closed
logvalet digest --issue PROJ-123
```

## CLI の主な機能面

- Issue: get/list/create/update/comment/attachment/context/stale/triage-materials/timeline。
- Project: get/list/blockers/health。
- Digest: issue/project/user/team/space、daily、weekly、unified。
- User/Team/Activity: user lookup、activity list/stats、team list。
- Document: get/list/tree/digest/create/search。
- Wiki: list/get/count/tags/history/stars/attachments/shared files。
- Shared file: list/get/download。
- Watchings: list/count/get/add/update/delete/mark-as-read。
- Space: info / disk-usage / digest（単一スペース。multi-space は v0.40 で削除）。

## Backlog API クライアントの現状

中心インターフェースは `internal/backlog/client.go` の `Client` です。実 HTTP 実装は `internal/backlog/http_client.go`、テスト用 mock は `internal/backlog/mock_client.go` です。

実装済みの主な API:

- Users: myself/list/get/user activities。
- Issues: get/list/create/update/comments/attachments。
- Projects/meta: project get/list/activities/status/category/version/custom fields/issue types/priorities。
- Space: info/disk usage/activities。
- Documents: get/list/tree/search/create/attachments。
- Teams。
- Shared files。
- Wikis。
- Stars。
- Watchings。

## Backlog 検索 API の実装状況

検索として明確に実装済みなのは以下です。

- Document search: `Client.SearchDocuments`, CLI `logvalet document search`。
  - Backlog API は `GET /api/v2/documents` に `keyword`, `projectId[]`, `sort`, `order`, `offset`, `count` を付与。
  - Digest は `internal/digest/document_search.go` で snippet/meta/full を生成。
- Wiki keyword filter: `Client.ListWikis` の `ListWikisOptions.Keyword`, CLI `logvalet wiki list PROJECT --keyword`。
  - Backlog API は `GET /api/v2/wikis?projectIdOrKey=...&keyword=...`。

課題検索については注意が必要です。

- Backlog 公式 API の `GET /api/v2/issues` には `keyword` パラメータがあり、課題のキーワード検索自体は API として存在する。
- `Client.ListIssues` は `GET /api/v2/issues` を呼び、`ListIssuesOptions.Keyword` を `keyword` query parameter として送出する。
- CLI `issue list` は project / assignee / status / keyword / due date / start date / updated date / sort / order / count / offset のフィルタに対応する。
- 専用の `SearchIssues`, `IssueSearch`, `logvalet_issue_search` は存在せず、課題単体の keyword 検索は既存 list API の拡張として扱う。

スペース全体を単一エンドポイントで横断検索する Backlog API は、公式 API 一覧上は確認できていない。logvalet では `logvalet search <keyword>` として、issue `keyword`、document `keyword`、wiki `keyword` の個別 API を呼び分け、統合 digest を返す。

## 会話・作業スタイル

- ユーザー向けの会話は日本語。コミットメッセージも日本語。
- TDD 前提: 変更前に失敗する/不足を示すテストを書き、Green 後に refactor する。Backlog API は mock client / httptest ベースでテストする。
- テスト方針:
  - Backlog API テストは **モックのみ**（interface ベースの Client でモック実装を使用）
  - Golden test を digest 出力に活用
  - `go test ./...` が常にパスする状態を維持
- 全コミットが Conventional Commits（`type(scope): 日本語`）。`plans/*.md` を含むコミットは追加で `Plan: plans/<file>.md` フッターを付ける。

## 出力・エラー契約

- stdout は機械可読な結果専用。デフォルト format は JSON。警告・ログ・診断は stderr。
- エラーも stdout に JSON envelope として出す。
- 対応 renderer は `json`, `yaml`, `md`, `markdown`, `gantt`。`text` format はない。
- JSON キーは `snake_case`、Go struct field は `CamelCase` + 明示的 JSON tag。
- エラーは JSON エンベロープ形式で stdout に出力（spec §9）。

Exit codes（正は `internal/app/exitcode.go`）:

```
0  success
1  generic error
2  argument / validation error
3  authentication error
4  permission error
5  resource not found
6  API error
7  digest generation failed
8  partial failure
10 configuration error
```

## 設定・認証の落とし穴

- 設定ファイルは XDG 対応で `~/.config/logvalet/config.toml`、token store は `~/.config/logvalet/tokens.json`。
- 一般設定は概ね CLI flags > env > config > default だが、profile 固有の `space` / `base_url` は CLI flags > profile config > env > default。
- 認証情報の実装上の優先順位は CLI flags > `tokens.json` の `authRef` > env。env が profile token を上書きすると思い込まない。
- Write 系には `--dry-run` / `LOGVALET_DRY_RUN` がある。Backlog に書く変更ではまず dry-run を検討する。
- multi-space は v0.40 で削除。スペースごとに `--profile` を切り替える。`--spaces` / `--all-spaces` は指定すると fail-fast する。

## リリース

- Release は `v*` tag push で `.github/workflows/release.yml` → GoReleaser。GoReleaser hook は `go mod tidy` と `go test ./...` を実行する。
- GitHub Actions は pinact 管理。workflow を編集したら SHA pinning を崩さない。

## ドキュメントの読み方

- 実行可能な source of truth は `mise.toml`, `go.mod`, `.goreleaser.yaml`, `.github/workflows/*`, 実コード。
- README や docs には古い記述が混じることがある。迷ったら実コードと `README.md` を優先する。
- 仕様書や README よりも実装とテストを優先して確認する。特にロードマップ上の未実装項目が docs に残っていることがある。
