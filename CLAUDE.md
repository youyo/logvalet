@AGENTS.md

# Claude Code 固有の補足

## スキル（Claude Code プラグイン）

`skills/` の SKILL.md は、Claude Code プラグインのスキルとして `youyo/claude-plugins` マーケットプレイスから配布される（このリポジトリからは配布しない）。スキル名は `logvalet:<ディレクトリ名>`。代表例:

- `logvalet:logvalet` — コア操作（issue, project, digest, user, team）
- `logvalet:report` — レポート生成・分析
- `logvalet:my-week` — 週次サマリー・タスク管理
- `logvalet:my-next` — 次のタスク・優先順位
- `logvalet:issue-create` — 課題作成ワークフロー
- ほか（context / decisions / digest-periodic / document-search / draft / health / intelligence / risk / spec-to-issues / triage）。一覧は `skills/` を見る

インストール:

```
/plugin marketplace add youyo/claude-plugins
/plugin install logvalet@youyo
```
