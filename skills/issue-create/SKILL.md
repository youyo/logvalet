---
name: logvalet:issue-create
description: >
  Create a Backlog issue interactively: gather project, type, summary, description, priority,
  assignee, and other fields via questions, preview with dry-run, then submit.
  Use this skill whenever the user wants to create, register, file, or add a new Backlog issue,
  ticket, task, or bug report.
  TRIGGER when: user says "課題作成", "issue作成", "チケット作成", "タスク登録",
  "backlogに課題を作って", "バックログに登録", "新しいissue", "create issue",
  "file a ticket", "make a task", "backlog.com に課題追加",
  "課題を作りたい", "issueを立てたい", "チケットを切って", "タスクを作って",
  "バグ報告を登録", "新規課題", "register an issue", "open a ticket",
  "add a task to backlog", "課題追加", "バックログに追加".
  DO NOT TRIGGER when: user wants to update an existing issue (use logvalet CLI directly)
  or wants to bulk-create issues from a spec (use spec-to-issues).
---

# logvalet-issue-create

Backlog 課題をインタラクティブに作成する。不足情報は質問で補完し、dry-run でプレビューしてから実行する。

> For full logvalet CLI documentation, see the `logvalet` skill.

---

## Workflow

### Step 1: Identify project

If `project-key` is provided by the user, use it directly.

If not provided, list available projects:

```bash
lv project list -f md
```

Then ask the user to select a project using AskUserQuestion.

### Step 1.5: Check the project's operating conventions

Read the conventions before asking for fields. If the project has adopted them,
the questions you ask change.

```bash
lv project conventions show --project PROJECT_KEY
```

If `adopted` is `false`, skip this step entirely and proceed as usual.

If `adopted` is `true`:

- Ask which **engagement**（案件）the issue belongs to, using `conventions.engagements[].name`
  as the choices. Do not ask for `--category` and `--parent-issue-id` separately —
  `--engagement NAME` sets both.
- When suggesting a priority, use the meanings written in `conventions.priority`,
  not a generic interpretation. In particular, 低 usually means "execution is not
  guaranteed", so do not default to it just because the issue seems minor.
- If the user cannot name an engagement, say so plainly: an issue with no engagement
  shows up in `project health` as a 溜まり（`no_engagement`）.

### Step 2: Gather required fields

**Required:**
- `--project-key` — from Step 1
- `--summary` — the issue title
- `--engagement` — when the project has adopted conventions（Step 1.5）

If `summary` is not provided, ask for it.

### Step 3: Gather optional fields

Ask about optional fields **in a single question** (not one-by-one). Present them as a checklist. The user can skip any or all.

Optional fields:
- `--description` — issue body text
- `--assignee` — numeric user ID (use `lv user list -f md` if needed)
- `--priority` — name or ID (default: "normal"). Use the exact Backlog priority name or its numeric ID.
- `--due-date` — YYYY-MM-DD format
- `--start-date` — YYYY-MM-DD format
- `--issue-type` — project issue type name or ID; omit to use the default. Statuses are not issue types.
- `--category` — name or ID, multiple allowed (use `lv meta category PROJECT_KEY` if needed)
- `--milestone` — name or ID, multiple allowed (use `lv meta version PROJECT_KEY` if needed)
- `--parent-issue-id` — parent issue ID for sub-tasks

### Step 4: Resolve metadata (if needed)

If the user needs to see available options for category, milestone, or assignee:

```bash
lv meta category PROJECT_KEY -f md
lv meta version PROJECT_KEY -f md
lv user list -f md
```

Run these only when the user explicitly asks or is unsure about available values.

### Step 5: Dry-run preview

**ALWAYS** run with `--dry-run` first:

```bash
lv issue create --project-key PROJ --summary "..." \
  [--description "..."] [--assignee USER_ID] [--priority PRIORITY_ID] \
  [--due-date YYYY-MM-DD] [--issue-type "タスク"] \
  [--category "カテゴリ名"] [--milestone "マイルストーン名"] \
  --dry-run
```

Show the dry-run output to the user and ask for confirmation.

### Step 6: Execute

After user confirms, run the same command **without** `--dry-run`:

```bash
lv issue create --project-key PROJ --summary "..." \
  [--description "..."] [--assignee USER_ID] [--priority PRIORITY_ID] \
  [--due-date YYYY-MM-DD] [--issue-type "タスク"] \
  [--category "カテゴリ名"] [--milestone "マイルストーン名"]
```

### Step 7: Report result

Display:
- Created issue key (e.g., `PROJ-456`)
- Issue URL (construct from base_url in config)
- Summary of what was created

---

## Important rules

- **Always dry-run first** — never create without preview
- **Name resolution is automatic** — you can pass names (e.g., `--priority "高"`) instead of IDs; logvalet resolves them
- **--description vs --description-file** — mutually exclusive. Use `--description` for short text, `--description-file` for long content (write to a temp file first)
- **Multiple values** — `--category` and `--milestone` accept multiple `--category A --category B` flags
- **Assignee** — accepts numeric user ID or user name string

---

## Alternative: Spec-to-Issues workflow

If the user wants to create **multiple issues at once** from a spec file or requirements document, use the `logvalet-spec-to-issues` skill instead.

**When to switch:**
- User provides a spec file (e.g., `spec.md`, `requirements.md`)
- User wants to decompose a feature into many tasks
- User says "仕様書から課題を作って", "spec to issues", "仕様分解", etc.

**How to switch:**

Tell the user:

> 複数の課題をまとめて作成する場合は `logvalet-spec-to-issues` スキルを使います。spec ファイルのパスを教えてください。

The `logvalet-spec-to-issues` skill handles:
- spec analysis and decomposition
- granularity guidance (1–3 days per issue)
- parent/child structure (epic → task)
- bulk dry-run and sequential creation

---

## Anti-patterns

- Do NOT create an issue without showing the dry-run output first
- Do NOT ask optional fields one-by-one — batch them in a single question
- Do NOT guess project-key — always confirm with the user or list projects
- Do NOT use this skill for bulk creation from a spec — use `logvalet-spec-to-issues` instead
