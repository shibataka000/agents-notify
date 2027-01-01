# agents-notify

コーディングエージェント (Claude Code, Codex, GitHub Copilot CLI) が入力待ちになった際に、デスクトップ通知を表示するコマンドです。

## インストール

リポジトリをクローンしたディレクトリで実行します。

```console
go install .
```

`agents-notify` は `$(go env GOPATH)/bin` に配置されます。このディレクトリに `PATH` を通してください。

## 使い方

| コマンド | 入力 | 対象イベント |
|---|---|---|
| `agents-notify claude` | 標準入力の JSON | `Notification`, `Stop` |
| `agents-notify codex '<json>'` | 引数 (`notify`) | `agent-turn-complete` |
| `agents-notify codex` | 標準入力の JSON (フック) | `PermissionRequest` |
| `agents-notify copilot` | 標準入力の JSON | `Notification`, `Stop` |

通知の本文には、エージェントの最終応答、通知メッセージ、承認対象のツールなどを最大 200 文字で表示します。これらがイベントに含まれない場合は定型文を表示します。GitHub Copilot CLI の `Stop` は応答本文を含まないため、常に定型文です。

## 設定

### Claude Code

`~/.claude/settings.json`

```json
{
  "hooks": {
    "Notification": [
      {
        "hooks": [{ "type": "command", "command": "agents-notify claude" }]
      }
    ],
    "Stop": [
      {
        "hooks": [{ "type": "command", "command": "agents-notify claude" }]
      }
    ]
  }
}
```

### Codex

ターンの完了は `notify` で通知します。`~/.codex/config.toml`

```toml
notify = ["agents-notify", "codex"]
```

承認待ちは `PermissionRequest` フックで通知します。`~/.codex/hooks.json`

```json
{
  "hooks": {
    "PermissionRequest": [
      {
        "hooks": [{ "type": "command", "command": "agents-notify codex" }]
      }
    ]
  }
}
```

- フックは、Codex の `/hooks` で信頼するまで実行されません。
- `approvals_reviewer = "auto_review"` を設定している場合、自動で承認される要求でも通知される可能性があります。

### GitHub Copilot CLI

`~/.copilot/hooks/notify-send.json`

```json
{
  "version": 1,
  "hooks": {
    "Notification": [{ "type": "command", "bash": "agents-notify copilot" }],
    "Stop": [{ "type": "command", "bash": "agents-notify copilot" }]
  }
}
```

イベント名は `Notification` と `Stop` のように PascalCase で指定してください。`agentStop` などの camelCase で指定すると、入力にイベント名が含まれず、通知に失敗することがあります。

## 開発

```console
go test ./...
```
