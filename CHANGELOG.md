# Changelog

## v0.41.0 (2026-12-14)

### Breaking Changes

- Logvalet を CLI 専用に変更し、HTTP / stdio の MCP サーバーを削除。MCP を利用する場合は
  別サービスの Logbutler に移行してください。CLI の認証は引き続き利用できます。

### 追加

- Backlog のプロジェクトの直近の活動から差分を取得する `lv activity changes` を追加。
  初回は `lv activity changes --project OPS --init` でカーソルを取得し、次回は
  `lv activity changes --project OPS --cursor TOKEN` の `TOKEN` に前回のカーソルを指定します。
  カーソルは呼び出し側で保存するため、Logvalet に DB は不要です。過去の全履歴の再取得は保証しません。
- `lv activity changes` の初期化と差分取得を CLI の E2E テストに追加。

## v0.40.1 (2026-12-14)

- Go を 1.26.12 に更新。
- MCP Go SDK を 1.9.1 に更新し、Kong などの依存も更新。
- ローカルの Backlog スタブを使う MCP HTTP の E2E テストを GitHub Actions に追加。

## v0.40.0 (2026-09-11)

### Breaking Changes

- **multi-space 機能を全削除**。複数 Backlog スペースは今後 Cloudflare MCP Server Portals に
  スペース毎に MCP サーバーを登録して扱うため、logvalet 内での複数スペース管理を撤去した。
  `config.toml` のプロファイル切替（`LOGVALET_PROFILE`、単一スペースの切替）は従来どおり使用できる。
- **CLI フラグの廃止**: `--spaces` / `--all-spaces`（および `LOGVALET_SPACES` /
  `LOGVALET_ALL_SPACES`）を削除。指定すると移行先を案内して fail-fast する。
  `lv spaces` サブコマンド群（`list` / `add` / `connect` / `use` / `remove` / `verify`）も削除した。
  単一スペース向けの `lv space info` / `disk-usage` / `digest` は存続する。
- **環境変数の廃止**: `LOGVALET_SPACE_STORE_TYPE` / `LOGVALET_SPACE_STORE_PATH` /
  `LOGVALET_SPACE_STORE_DYNAMODB_TABLE` / `LOGVALET_SPACE_STORE_DYNAMODB_REGION` を削除。
  設定されていると `lv mcp` 起動時に fail-fast する。
- **MCP ツールの削除**: space registry 系5ツール（`logvalet_space_list` / `logvalet_space_use` /
  `logvalet_space_verify` / `logvalet_space_connect_url` / `logvalet_space_disconnect`）を削除。
  ツール総数は 76 から 71 になった。`logvalet_space_info` / `logvalet_space_digest` /
  `logvalet_space_disk_usage` は Backlog `/api/v2/space` 系のラッパーのため存続する。
- **MCP ツールスキーマの変更**: 残る全 71 ツールから `spaces` / `all_spaces` パラメータを削除した。
  全ツールの入力スキーマが変わるため、claude.ai 側では Settings > Connectors で
  コネクタを切断→再接続する必要がある（`/mcp` の再読み込みでは不十分）。
- **呼び出し元認証の廃止**: `lv mcp`（HTTP）から `--auth-mode` を削除し、単一構成
  （呼び出し元を認証せず、Backlog 資格情報は `Authorization: Bearer` passthrough）に一本化した。
  `--auth-mode` / `LOGVALET_MCP_AUTH_MODE`、`--auth-api-key` / `LOGVALET_MCP_API_KEY`、
  `--bearer-token` / `LOGVALET_MCP_BEARER_TOKEN` は指定すると fail-fast する。
  `none` を明示した場合も同様に fail-fast する（値による分岐を残さない）。
  共有鍵ヘッダー `X-Logvalet-Api-Key` と識別ヘッダー `X-Logvalet-Identity-Issuer` /
  `X-Logvalet-Identity-Subject` の処理も削除した。呼び出し元の認証・認可・監査・
  tool 許可リストは Cloudflare MCP Server Portals 等の前段に委ねる。
  - **影響**: 静的 Bearer トークンで保護する構成（Claude Tag 向けの
    `LOGVALET_MCP_AUTH_MODE=bearer`）は v0.40 で設定自体が fail-fast する。
    なお v0.36 時点でもこの構成は既に動作していない。apikey の受理ヘッダーは
    `X-Logvalet-Api-Key` のみで、`Authorization` は Backlog passthrough 専用に予約
    されていたため、静的 Bearer トークンは Backlog へ転送されて 401 になっていた。
    該当デプロイは Portals 前段へ移行すること。
- **内蔵 OAuth ハンドラの廃止**: `lv mcp` の OAuth コールバック
  （`/oauth/backlog/authorize` / `/callback` / `/status` / `/disconnect`）と
  state JWT・トークンストアを削除した。`LOGVALET_MCP_BACKLOG_CLIENT_ID` /
  `_SECRET` / `_REDIRECT_URL`、`LOGVALET_MCP_OAUTH_STATE_SECRET` は指定すると fail-fast する。
  Backlog OAuth トークンの取得・更新・保管は前段（Portals）の責務になった。
  なお本経路は v0.36 時点で既に本番から到達不能（`BuildOAuthDeps` の呼び出し元が無い）だった。
- **MCP の認可導線の削除**: ツール結果の `_meta.authorization_required` /
  `_meta.authorization_url` と MRTR (SEP-2322) による Backlog 再認可 elicitation を削除した。
  この導線は `ServerConfig.AuthorizationURL` を設定する本番経路が無く、到達不能だった。

### Removed

- `internal/space` パッケージ（store / resolver / executor / scope / normalize）を削除。
- multi-space 専用の OAuth 経路（`space_connect_url` → nonce store → callback での
  スペース登録）と bootstrap_token を削除。`lv auth login` と CLI/stdio の OAuth は影響を受けない。
- 本番から未参照になった `provider.OAuthProvider.CloneWithBaseURL` を削除。
- OAuth state JWT のクレーム `flow` / `base_url` / `alias` と `auth.GenerateStateWithSpaceInfo`
  を削除（multi-space 登録フロー専用だったため）。
- `internal/auth` の OAuth 実装（state JWT / TokenManager / provider / tokenstore）を削除。
  残るのは Bearer passthrough と関連エラーのみ。`internal/transport/http` の OAuth ハンドラも削除した。
- 依存から AWS SDK for Go v2、`golang.org/x/crypto`、`github.com/golang-jwt/jwt/v5`、
  `modernc.org/sqlite` を削除。
  （前回の「`modernc.org/sqlite` は tokenstore が使用するため存続」という記述を訂正する。
  tokenstore 自体が本番未到達のデッドコードだったため、依存ごと削除した）

## v0.39.0 (2026-09-03)

運用規約（conventions）機能を追加。Linear の「曖昧さを許さない構造」を Backlog の語彙に
翻訳した規約を、宣言的ファイルから冪等に適用し、その規約を AI に読ませる（ADR:
[0005](docs/adr/0005-conventions-source-of-truth-in-rule-issue.md) /
[0006](docs/adr/0006-linear-project-mapping-to-category-and-parent-issue.md)、
導入ガイド: [docs/conventions-guide.md](docs/conventions-guide.md)）。

規約を導入していないプロジェクトの挙動は変わらない。

### Added
- feat(cli): `lv project conventions init` — 全項目にコメント付きの `conventions.yaml`
  スケルトンを生成（`--from-project KEY` で既存プロジェクトのカテゴリ・種別・状態を起点にする）
- feat(cli): `lv project conventions validate` — オフラインで 25 ルールを検証。
  error は常に exit 2、warning は `--strict` のときだけ exit 2
- feat(cli): `lv project conventions show` — 規約課題から運用規約と用語集を読み出す
- feat(cli): `lv project apply` — 規約を Backlog へ冪等に差分適用。`--dry-run` は
  書き込みを一切せず差分計画を表示、`--create` はプロジェクトごと作成
- feat(cli/mcp): `issue create` / `issue update` に `--engagement`（MCP は `engagement`）を追加。
  案件名 1 つで案件カテゴリと案件親課題の両方を設定する
- feat(mcp): `logvalet_project_conventions` ツールを追加（読み出しのみ。ツール総数 75 → 76）
- feat(analysis): `lv project health` の出力に `ambiguities` を追加。案件不明の課題・
  Lead 不在の案件・クローズ候補など 7 種を検知し `health_score` の減点要因にする
  （1 件 2 点、上限 20 点）
- feat(backlog): 書き込み API を追加 — `CreateProject` / `AddCategory` / `UpdateCategory` /
  `AddIssueType` / `UpdateIssueType` / `AddStatus` / `UpdateStatus`、および `ListProjectUsers`
- docs: 導入ガイド（新規 / 既存プロジェクト）、README の Operating Conventions 節、
  スキル（`logvalet` / `issue-create` / `health`）への規約参照

### Changed
- `ListProjectIssueTypes` の戻り値を `[]domain.IDName` → `[]domain.IssueType` に変更。
  MCP `logvalet_meta_issue_types` の出力に `color` / `templateSummary` /
  `templateDescription` が増える（既存キーは不変で後方互換）

### 設計方針
- 規約の正本は Backlog 上の**規約課題**（種別「規約」の課題 1 件）。MCP サーバーは
  stateless で複数ユーザーから使われるため、ローカルの `conventions.yaml` は
  apply の入力に留める
- `apply` は MCP に出さない。一括更新には人の承認を挟む
- `apply` はトランザクションではない。部分失敗は exit 8 で報告し、ロールバックせず
  再実行で回復させる。同名リソースが複数あるときは書き込み前に停止する
- Lead 未設定の案件は親課題を作らずスキップする（カテゴリは作る）

## v0.38.1 (2026-09-02)

依存モジュールの定期更新のみ（Dependabot #64〜#67）。機能変更・破壊的変更なし。

### Changed
- chore(deps): 直接依存を更新 — kong v1.16.1 / aws-sdk-go-v2 v1.43.7 系 /
  golang.org/x/crypto v0.55.0 / modernc.org/sqlite v1.57.0（間接依存も追随）

## v0.38.0 (2026-07-31)

関連課題を digest 系サーフェス（issue context / triage-materials）に統合（ADR:
[0004](docs/adr/0004-related-issues-scope-limited-to-digest-surfaces.md)）。破壊的変更なし。

### Added
- feat(analysis): `lv issue context` / `lv issue triage-materials` の出力に `related_issues` を追加
  （軽量射影 `RelatedIssueRef`。取得失敗時は課題本体を失敗させず warnings に degrade）
- feat(cli): 両コマンドに `--include-related-issues`（default: true、`--no-include-related-issues` で
  除外可）を追加
- feat(mcp): `logvalet_issue_context` / `logvalet_issue_triage_materials` に `include_related_issues`
  パラメータ（boolean、既定 true）を追加
- 設計方針: 関連課題の統合は抽象度の高い digest 系サーフェスに限定し、API と 1:1 の thin wrapper
  （`issue get` / `issue related list`）は現状維持（ADR 0004）

## v0.37.0 (2026-07-31)

Backlog 関連課題（related issues）対応（issue #63、ADR:
[0003](docs/adr/0003-related-issues-unpublished-api-direct-use.md)）。破壊的変更なし。

### Added
- feat(backlog): Client に `ListRelatedIssues` / `AddRelatedIssue` / `DeleteRelatedIssue` を追加
  （未公開 API `/api/v2/issues/:issueIdOrKey/relatedIssues` を直接利用。204/空 body 応答にも対応）
- feat(domain): `RelatedIssue` モデルを追加（Issue + `type`。未知の関係種別も許容する防御的パース）
- feat(cli): `lv issue related list|add|remove` サブコマンドを追加（add/remove は `--dry-run` 対応）
- feat(mcp): MCP ツール `logvalet_issue_related_list` / `_add` / `_delete` を追加（計 72→75 ツール）
- docs: README en/ja・設計仕様書・スキル定義を同期（未公開 API である旨を明記）。MCP ツールの
  annotation 分類表をコード実数（Read-only 59 / Write 非冪等 4 / Write 冪等 8 / Destructive 4）に是正
## v0.36.1 (2026-07-31)

v0.36.0 の docs/CLI サーフェス追随漏れを修正（issue #62）。破壊的変更なし。

### Fixed
- docs(readme): README en/ja の MCP 節を v0.36.0 の実装と全面同期（2コマンド構成、認証2軸、
  space store env リファレンス、ツール数72への更新）
- fix(mise): `mise` タスクを新仕様に追随（`mcp:start` を stdio 起動に修正）
- docs(specs): `agentcore-deployment` / specs 内の環境変数名を実装に合わせて修正
- refactor: 未配線のデッドコード `ValidateSpaceStoreConfig` を削除（挙動変更なし）

## v0.36.0 (2026-07-30)

MCP 2026-07-28 (stateless) 対応と認証モデルの再設計（AgentCore Gateway/Identity への委譲）。
複数の破壊的変更を含む（issue #52、ADR: [0001](docs/adr/0001-mcp-sdk-official-go-sdk.md),
[0002](docs/adr/0002-auth-none-apikey-gateway-delegation.md)）。

### Breaking Changes

- **MCP プロトコル**: MCP SDK を `github.com/mark3labs/mcp-go` から公式
  `github.com/modelcontextprotocol/go-sdk` へ一本化。MCP 2026-07-28 (stateless) に対応
  （`Stateless=true`、`server/discover`、per-request `_meta`、MRTR による Backlog 再認可導線、
  非冪等ツールの冪等キー対応）。
- **認証モデル**: 認証を `none` | `apikey`（`X-Logvalet-Api-Key` 等の共有鍵、`Authorization:
  Bearer` は `apikey` の別名として存続）の2値に縮退。個々のユーザー認証・認可は AgentCore
  Gateway（Entra ID JWT inbound）に委譲し、logvalet は Gateway が付与する identity ヘッダー
  （apikey 検証を通過したリクエストでのみ信用）からユーザーを識別する。Backlog API 呼び出しは
  Gateway（AgentCore Identity）が注入する `Authorization: Bearer <backlog-token>` をそのまま
  転送する passthrough 方式に変更（Backlog OAuth のトークン管理は logvalet から AgentCore
  Identity へ完全移管）。
- **削除されたフラグ・環境変数**（計14個。起動時に「Gateway に委譲されました」と案内する
  fail-fast エラーになる）:
  `--auth`, `--external-url`, `--oidc-issuer`, `--oidc-client-id`, `--oidc-client-secret`,
  `--cookie-secret`, `--allowed-domains`, `--allowed-emails`, `--signing-key`,
  `--idproxy-store*`（5個）。`--auth-mode=oidc` はエラーになる。
- **tokenstore の DynamoDB バックエンド削除**: `--token-store=dynamodb`,
  `--token-store-dynamodb-table`, `--token-store-dynamodb-region`（環境変数
  `LOGVALET_MCP_TOKEN_STORE_DYNAMODB_TABLE` / `LOGVALET_MCP_TOKEN_STORE_DYNAMODB_REGION`）を
  削除。`--token-store` は memory/sqlite のみ受け付ける。tokenstore は CLI/stdio（ローカル
  利用）専用となり、HTTP モードでは使用しない（Backlog credential は Bearer passthrough 経由）。
- **HTTP モードのストア要件変更**: `LOGVALET_SPACE_STORE_TYPE` 未設定（space store の
  memory 既定）は警告からエラーへ格上げ。stdio モードは memory 既定を維持。
- **依存関係**: `go.mod` から `github.com/mark3labs/mcp-go`, `github.com/youyo/idproxy`
  および派生依存（`coreos/go-oidc`, `gorilla/securecookie`, `redis/go-redis`）を削除し、
  `github.com/modelcontextprotocol/go-sdk` を追加。

### 移行手順

AgentCore Gateway の構築（Terraform・実機検証）は本リポジトリのスコープ外。構築者は
`docs/specs/agentcore-gateway-builder-guide.md` を参照し、別リポジトリで Gateway/Identity の
構築を行うこと。

## [0.30.0] - 2026-06-11

Backlog ドキュメントのキーワード横断検索を CLI / MCP / Skill の全層に追加。

### Added
- feat(backlog): `SearchDocuments(ctx, opt)` メソッドを `Client` interface と `HTTPClient` に追加（`GET /api/v2/documents`、keyword/projectId[]/sort/order/offset/count 対応）
- feat(digest): `DocumentSearchBuilder` を追加。`[]domain.Document` → `DigestEnvelope`。スニペット抽出（`[]rune` ベース・ケースインセンシティブ・複数語対応）、verbosity モード（snippet/meta/full）
- feat(digest): `DocumentSearchDetail` に `url` フィールドを追加。`ListProjects` で `projectId → projectKey` を解決し `{baseURL}/document/{projectKey}/{id}` 形式の URL を構築
- feat(cli): `lv document search <keyword>` コマンドを追加（`--project`・`--detail`・`--count`・`--offset`・`--sort`・`--order`）
- feat(mcp): `logvalet_document_search` MCP ツールを追加（`RegisterWithSpaces`・read-only）
- feat(skills): `logvalet:document-search` スキルを追加（`logvalet/skills/` と `claude-plugins` の両リポジトリに配置）

### Fixed
- fix(digest): `possibly_more` のハードコード `>= 100` を廃止。`DocumentSearchOptions.RequestedCount` を導入し `len(docs) >= requestedCount` に変更（`--count 50` 時の偽陰性バグを修正）
- fix(cli): `lv document search` の `--project-keys` を `--project` に修正（スキル記述との整合）

### Changed
- feat(digest): `DocumentSearchDigest` に `next_offset` フィールドを追加（`possibly_more=true` のとき `offset + len(docs)` を設定。ページネーション利便性向上）

## [0.29.3] - 2026-06-03

OAuth token refresh の baseURL 二重スラッシュ問題を修正。

### Fixed
- fix(auth): token refresh で `baseURL` の末尾スラッシュが原因で二重スラッシュ（`//`）が発生する問題を修正

### Tests
- test(auth): `RefreshToken` テストのデータレースをチャネル同期で解消

## [0.29.2] - 2026-05-30

`logvalet_user_activity` MCP ツールの日付フィルタ不具合を修正。

### Fixed
- fix(mcp): `logvalet_user_activity` で `since`/`until` を指定しても対象期間のデータが返らない問題を修正
  - ハンドラが1回しか API を呼ばなかったため、最新20件が全て指定期間外だと0件になっていた
  - `internal/backlog.FetchUserActivities` 共通ページネーション関数を追加し、`since` より古いデータに到達するまで `maxId` カーソルでページネーション
- fix(mcp): `until=YYYY-MM-DD` 指定時に当日の活動が除外される問題を修正
  - `parseDateStr` が `T00:00:00Z`（深夜0時）を返すため当日全件が `After(midnight)` として除外されていた
  - `until` を end-of-day（`T23:59:59`）として扱うよう変更
- refactor(cli): `fetchUserActivities` を削除し `backlog.FetchUserActivities` を直接使用するよう変更

## [0.29.1] - 2026-05-29

マルチスペース OAuth の独立した 2 バグを修正。

### Fixed
- fix(mcp): OAuth callback で `SpaceRegistration` のタイムスタンプ（`created_at`/`updated_at`/`last_verified_at`）が未設定のまま保存され、本番 DynamoDB 経路で `logvalet_space_list` の値がゼロ値（`0001-01-01T00:00:00Z`）になっていた問題を修正
  - handler 側で `updated_at`/`last_verified_at` を現在時刻に設定し、`created_at` は既存レコードが非ゼロなら保持（`IsZero` ガード）。既存のゼロ値レコードも次回再認証で自己修復する
- fix(auth): 非プライマリスペース（megumilog 等）の OAuth アクセストークンのリフレッシュが常にデフォルト（heptagon）の token エンドポイントを叩いて失敗していた問題を修正（#14）
  - `TokenRefresher.RefreshToken` / `OAuthProvider.RefreshToken` / `TokenManager.GetValidToken` に `baseURL` 引数を追加（空ならデフォルトにフォールバック）
  - `SpaceAwareClientFactory` が `reg.BaseURL` を伝播し、スペースごとに正しい token エンドポイントを使用

## [0.29.0] - 2026-05-21

multi-space 呼び出し時に `AnalysisEnvelope` の `result.space` / `result.base_url` メタデータがスタートアップ設定値（heptagon）のままになっていた問題を修正（M22 secondary）。
`callWithSpaceClient` で `SpaceRegistration` を context に注入し、各 builder call site で `spaceInfoFromContext` を介して正しい space/baseURL を取得するよう変更。
`logvalet_my_tasks spaces=["megumilog"]` 時に `result.space == "megumilog"`、`result.base_url == "https://megumilog.backlog.jp"` が返るようになった。

### Fixed
- fix(mcp): multi-space 呼び出し時に `AnalysisEnvelope.Space`/`BaseURL` が常にスタートアップ設定値になっていた問題を修正（M22 secondary）
  - `callWithSpaceClient` / fan-out クロージャで `SpaceRegistration` を context に注入
  - `tools_analysis.go`（12箇所）・`tools_space.go`・`tools_activity.go`・`tools_document.go` の builder call site を `spaceInfoFromContext` 経由に変更
- fix(mcp): `callWithSpaceClient` / fan-out で `r.spaceFactory == nil` の場合に panic していた問題を修正（nil guard 追加）
- fix(test): `my_tasks_test.go` の `callCount` データレースを `sync/atomic.Int32` で修正

### Added
- test(mcp): `spaceInfoFromContext` の単体テスト（T1: fallback / reg-in-context / empty-reg）
- test(mcp): `callWithSpaceClient` / fan-out の context 注入テスト（T2〜T3）
- test(mcp): `MyTasksBuilder` / `ProjectHealthBuilder` の envelope メタデータ回帰テスト（T4）
- test(mcp): digest builder 3種（SpaceDigest / ActivityDigest / DocumentDigest）の envelope メタデータ回帰テスト（TD-1〜TD-3）
- test(mcp): single-space / resolver=nil 時の backward compat テスト（T5）

### Changed
- feat(mcp): `spaceInfoFromContext` が不完全な reg（Alias or BaseURL 空）を検出した場合 `slog.Warn` でログ出力

## [0.28.0] - 2026-05-21

`spaces=["megumilog"]` 指定時に megumilog の API を呼ぶよう修正（M22）。
`cli/mcp.go` の OAuth モードで `SpaceClientFactory` が `oauthDeps.Factory`（heptagon 固定）をラップしており `reg.BaseURL`/`reg.Tenant` を無視していた根本バグを修正。
`auth.NewSpaceAwareClientFactory` に置き換えることで各スペースの正しい baseURL にルーティングされるようになった。

### Fixed
- fix(cli): OAuth モードの `SpaceClientFactory` が `reg.BaseURL`/`reg.Tenant` を無視して常に heptagon クライアントを返していた問題を修正
  - `oauthDeps.Factory(ctx)` を `auth.NewSpaceAwareClientFactory(oauthDeps.TokenManager, nil)` に置き換え
  - `spaces=["megumilog"]` 指定時に megumilog の API が正しく呼ばれるようになった

### Added
- test(auth): `TestSpaceAwareClientFactory_OAuth_RoutesToRegBaseURL` を追加（マルチスペースルーティングの回帰防止）

## [0.27.0] - 2026-05-21

`RegisterWithSpaces` / `RegisterWithSpacesWrite` の InputSchema に `spaces` / `all_spaces` パラメータを自動注入（M21）。
Claude.ai 等 MCP クライアントが InputSchema 未宣言パラメータを送信しない仕様に対応。
これにより `logvalet_my_tasks spaces=["megumilog"]` のように fan-out 先スペースを明示指定できるようになった。

### Added
- feat(mcp): `RegisterWithSpaces` が tool.InputSchema.Properties に `spaces`（配列型）と `all_spaces`（ブール型）を自動注入
- feat(mcp): `RegisterWithSpacesWrite` が tool.InputSchema.Properties に `spaces`（配列型）を自動注入
- feat(mcp): `injectSpaceParams` / `injectSpaceParamWrite` ヘルパー追加

## [0.26.0] - 2026-05-21

`logvalet_space_use` で設定したデフォルトスペースが全ツールに反映されるようになった（M20）。
これまで `spaces` パラメータを省略すると起動時設定スペースが使われていたが、DynamoDB UserPreference を参照するよう修正。

### Fixed
- fix(mcp): `RegisterWithSpaces` / `RegisterWithSpacesWrite` が `spaces` 未指定時に DynamoDB UserPreference を無視していた問題を修正
  - `logvalet_space_use megumilog` 後に `logvalet_my_tasks` を呼ぶと heptagon のデータが返っていたバグを解消
  - 解決優先順位: DynamoDB preference → 単一 enabled space → default client fallback

### Added
- feat(mcp): `callWithSpaceClient` ヘルパー追加（spaceFactory 経由クライアント生成 + needsAuthorization ハンドリング）

## [0.25.0] - 2026-05-20

Multi-space Backlog OAuth の baseURL 動的切り替え修正（M19）。`logvalet_space_connect_url` で生成した URL で OAuth を完走すると、指定した Backlog スペース（megumilog 等）のトークンが正しく保存されるようになった。

### Fixed
- fix(http): `MultiSpaceOAuthHandler` が常に heptagon.backlog.com へ OAuth リクエストしていた問題を修正（`CloneWithBaseURL` を使ってターゲットスペースの URL でプロバイダーをクローン）

### Added
- feat(auth/provider): `OAuthProvider` インターフェースに `CloneWithBaseURL(baseURL string) OAuthProvider` を追加
- feat(auth/provider): `BacklogOAuthProvider.CloneWithBaseURL` 実装（別スペースの baseURL で動作するシャローコピーを返す。`space.DeriveInitialTenant` でスペース名も更新）

### Refactor
- refactor(test): `TestHandleCallback_UsesStateBaseURL` に `CloneWithBaseURL` が targetBaseURL で呼ばれたことを検証する assertion を追加
- refactor(security): `spaceConnectURL` の `NormalizeBaseURL` 付近に SSRF 許可リスト実装 TODO コメントを追加

## [0.24.0] - 2026-05-20

Multi-space Backlog OAuth フロー（M18）リリース。`logvalet_space_connect_url` で生成した URL からブラウザ OAuth フローを完走し、複数の Backlog スペースを登録できるようになった。

### Added
- feat(auth): bootstrap_token 生成・検証・HKDF 鍵派生（`GenerateBootstrapToken`, `ValidateBootstrapToken`, `DeriveBootstrapKey`）
- feat(http): `MultiSpaceOAuthHandler.HandleAuthorize` に bootstrap_token 検証を統合
- feat(auth): `StateClaims.Flow` フィールド追加 + callback dispatcher（multi/single フロー振り分け）
- feat(auth): state JWT に Typ/Aud/Iss フィールドを追加（H1 backward compat 維持）
- feat(mcp): `spaceConnectURL` に bootstrap_token 統合（NonceStore.Store + jti one-time 管理）
- feat(cli): `GET /oauth/backlog/multi/authorize` を topMux に直登録（idproxy ラップ外）
- feat(cli): `LOGVALET_SPACE_STORE_TYPE=memory` + auth モード起動時に replay detection 制約警告を出力

### Fixed
- fix(space): DynamoDB `Consume` の ConditionExpression に `AND expires_at > :now` を追加（TTL 遅延期間中の期限切れ jti replay を防止）

### Refactor
- refactor(auth): `hashValue` のハッシュ長を 8→16 バイトに拡張
- refactor(cli): `InstallOAuthRoutes` を 2-arg に変更（multiSpaceHandler 引数撤去）

## [0.16.0] - 2026-04-23

CLI/MCP パラメータ統一リリース。MCP ツールを CLI と同等以上の機能セットに拡張し、命名・型の不整合を解消。
詳細は `plans/playful-dreaming-peacock.md` および M01〜M04 の各マイルストーン計画を参照。

### Added
- feat(mcp): 新規ツール 14 種を追加（CLI/MCP フィーチャーパリティ達成、M02）
  - `logvalet_user_me`, `logvalet_user_activity`
  - `logvalet_digest_unified`, `logvalet_activity_digest`, `logvalet_document_digest`, `logvalet_space_digest`
  - `logvalet_document_tree`
  - `logvalet_space_disk_usage`
  - `logvalet_meta_version`, `logvalet_meta_custom_field`
  - `logvalet_team_project`
  - `logvalet_issue_attachment_delete`, `logvalet_issue_attachment_download`
  - `logvalet_shared_file_download`
  - バイナリダウンロード系ツール (`issue_attachment_download`, `shared_file_download`) は base64 エンコードで返却。Backlog HTTP クライアント層で `Content-Length > 20MB` を早期エラーとして弾く
- feat(mcp): 既存 6 ツールにパラメータを追加（M01）
  - `logvalet_issue_create`: `parent_issue_id`, `category_ids`, `version_ids`, `milestone_ids`, `due_date`, `start_date`, `notified_user_ids`
  - `logvalet_issue_update`: `issue_type_id`, `category_ids`, `version_ids`, `milestone_ids`, `due_date`, `start_date`, `notified_user_ids`
  - `logvalet_issue_list`: `start_date`, `updated_since`, `updated_until`
  - `logvalet_issue_comment_add`: `notified_user_ids`
  - `logvalet_activity_list`: `activity_type_ids`, `order`
  - `logvalet_team_list`: `count`, `offset`, `no_members`
- feat(mcp): idproxy v0.3.0 取り込みと `--refresh-token-ttl` / `LOGVALET_MCP_REFRESH_TOKEN_TTL` を追加
  - OAuth 2.1 refresh_token grant が有効化
  - 未指定時は idproxy デフォルトの 30 日が適用される
  - 値は `time.ParseDuration` 互換（例: `720h` = 30 日）

### Changed (BREAKING)
- feat(mcp): **[BREAKING]** `logvalet_issue_list`, `logvalet_issue_comment_list`, `logvalet_document_list`,
  `logvalet_shared_file_list` のページネーションパラメータ `limit` を `count` に統一（M03 C1）
  - 旧パラメータ名 `limit` は削除。`count` のみ受け付ける
  - MCP フレームワークが unknown param を無視するため、`limit` を渡しても暗黙的に無視される（エラーにはならない）
- feat(mcp): **[BREAKING]** `logvalet_document_list.project_id`（数値型）を `project_key`（文字列型）に変更（M03 C3）
  - CLI の `--project-key` と整合性を持たせるため。内部で `GetProject` を呼び出し数値 ID に解決する
- feat(mcp): **[BREAKING]** `logvalet_watching_list.user_id` を数値型から文字列型に変更（M03 C2）
  - `"me"`（GetMyself で解決）または `"12345"` のような数値文字列で指定する
  - 数値型（JSON の number）を渡した場合は型不一致として扱われる

### Changed
- feat(cli): `star add --pr-id` フラグを `--pull-request-id` に改名（M03 C4、`--pr-id` は alias として維持）
- chore(deps): `github.com/youyo/idproxy` を v0.2.2 から v0.3.1 に更新（OAuth 2.1 refresh_token grant 対応含む）

### Migration Guide

MCP クライアント (Claude Desktop / Claude Code 等) から logvalet MCP サーバーを利用している場合:

- `logvalet_issue_list`, `logvalet_issue_comment_list`, `logvalet_document_list`, `logvalet_shared_file_list` の呼び出しで `limit` を使っていたら `count` に置換する
- `logvalet_document_list` の呼び出しで `project_id: 9999` を使っていたら `project_key: "PROJ"` に置換する
- `logvalet_watching_list` の呼び出しで `user_id: 12345` を使っていたら `user_id: "12345"` に置換（あるいは `"me"`）

CLI 利用者は `--pr-id` → `--pull-request-id` への切り替えが推奨されるが、`--pr-id` は当面 alias として動作する。

## [0.14.0] - 2025-02-19

### Added
- feat(mcp): 全 42 ツールに ToolAnnotations を付与し、読み取り系の自動実行を有効化
  - Read-only 32 件: `*_list`, `*_get`, `*_stats`, `*_health`, `*_digest` 等は `readOnlyHint=true` で確認ダイアログなし
  - Write 非冪等 3 件: `issue_create`, `issue_comment_add`, `document_create` は `idempotentHint=false`
  - Write 冪等 6 件: `issue_update`, `issue_comment_update`, `star_add`, `watching_add/update/mark_as_read` は `idempotentHint=true`
  - Destructive 1 件: `watching_delete` は `destructiveHint=true` で強い確認ダイアログを表示
