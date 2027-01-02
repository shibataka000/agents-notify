# agent-notify

コーディングエージェント (Claude Code, Codex, GitHub Copilot) のフックから、デスクトップ通知を表示するコマンドです。

## インストール

リポジトリをクローンしたディレクトリで実行します。

```console
go install .
```

`agent-notify` は `$(go env GOPATH)/bin` に配置されます。このディレクトリに `PATH` を通してください。

## 使い方

| コマンド | 入力 |
|---|---|
| `agent-notify claude` | Claude Code のフックの入力 (標準入力の JSON) |
| `agent-notify codex` | Codex のフックの入力 (標準入力の JSON) |
| `agent-notify copilot` | GitHub Copilot のフックの入力 (標準入力の JSON) |

通知のタイトルはイベント名です。本文には、エージェントの最終応答、通知メッセージ、承認対象のツールの説明やコマンドなど、イベントに応じたフィールドの値を加工せずに表示します。該当する値がないイベント (GitHub Copilot の `Stop` など) では、本文は空です。

> [!WARNING]
> 本文は無害化していません。Windows では、エージェントが出力した文字列が通知の表示処理で PowerShell のコードとして実行される可能性があります。Linux では、本文の `<...>` がマークアップとして解釈されることがあります。

任意のフックイベントに設定できます。以下は入力待ちを通知する設定例です。ただし、次の点に注意してください。

- GitHub Copilot の `PreToolUse` は、コマンドが失敗するとツールの実行が拒否されます。
- Claude Code の `WorktreeCreate` はフックがパスを返す必要があるため、このコマンドを設定しないでください。

## 設定

### Claude Code

`~/.claude/settings.json`

```json
{
  "hooks": {
    "Notification": [
      {
        "hooks": [{ "type": "command", "command": "agent-notify claude" }]
      }
    ],
    "Stop": [
      {
        "hooks": [{ "type": "command", "command": "agent-notify claude" }]
      }
    ]
  }
}
```

### Codex

`~/.codex/hooks.json`

```json
{
  "hooks": {
    "PermissionRequest": [
      {
        "hooks": [{ "type": "command", "command": "agent-notify codex" }]
      }
    ],
    "Stop": [
      {
        "hooks": [{ "type": "command", "command": "agent-notify codex" }]
      }
    ]
  }
}
```

- `notify` には対応していません。`~/.codex/config.toml` に `notify = ["agent-notify", "codex"]` を設定している場合は削除してください。残すとエラーになります。
- フックは、Codex の `/hooks` で信頼するまで実行されません。
- `approvals_reviewer = "auto_review"` を設定している場合、自動で承認される要求でも通知される可能性があります。

### GitHub Copilot

以下の設定例と、前述の `PreToolUse` の注意点は GitHub Copilot CLI を前提としています。

`~/.copilot/hooks/notify-send.json`

```json
{
  "version": 1,
  "hooks": {
    "Notification": [{ "type": "command", "bash": "agent-notify copilot" }],
    "Stop": [{ "type": "command", "bash": "agent-notify copilot" }]
  }
}
```

イベント名は `Notification` と `Stop` のように PascalCase で指定してください。`agentStop` などの camelCase で指定すると、入力にイベント名が含まれず、タイトルと本文が空になることがあります。

## 開発

```console
go test ./...
```
