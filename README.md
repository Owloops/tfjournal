<div align="center">

<img src="assets/tfjournal.svg" width="72" alt="tfjournal"/>

# tfjournal

tfjournal is a command-line tool that records Terraform runs with git context, timing and resource-level events, so you can browse, search and audit your infrastructure changes from the terminal or a web UI.

[![Latest Release](https://img.shields.io/github/v/release/Owloops/tfjournal?style=flat-square&color=3B82F6)](https://github.com/Owloops/tfjournal/releases/latest)
[![Go Reference](https://img.shields.io/badge/reference-3B82F6?style=flat-square&logo=go&logoColor=white)](https://pkg.go.dev/github.com/Owloops/tfjournal)
[![License: MIT](https://img.shields.io/badge/license-MIT-3B82F6?style=flat-square)](LICENSE)

<img src="assets/demo.gif" alt="tfjournal demo" width="700"/>

</div>

## Features

<table width="100%">
  <tr>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/history.svg?color=%233B82F6" width="20" height="20">&nbsp; Run recording</h3>
      <p align="center">Wraps <code>terraform</code>, <code>tofu</code> and <code>terragrunt</code> commands and captures output, timing, exit codes and changes.</p>
      <br>
    </td>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/git-branch.svg?color=%233B82F6" width="20" height="20">&nbsp; Git and CI context</h3>
      <p align="center">Every run carries its commit, branch, dirty state, author and CI provider, so a change is always traceable to a person and a commit.</p>
      <br>
    </td>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/chart-gantt.svg?color=%233B82F6" width="20" height="20">&nbsp; Resource timeline</h3>
      <p align="center">Parses resource-level events and shows which resources took the longest, in a table or as a Gantt chart.</p>
      <br>
    </td>
  </tr>
  <tr>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/search.svg?color=%233B82F6" width="20" height="20">&nbsp; Search and filters</h3>
      <p align="center">Filter by status, action, user, branch or time, and search runs by workspace, commit or resource address.</p>
      <br>
    </td>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/layout-dashboard.svg?color=%233B82F6" width="20" height="20">&nbsp; TUI and web UI</h3>
      <p align="center">An interactive terminal dashboard, plain-text and JSON output, and a web UI with mouse support for the same data.</p>
      <br>
    </td>
    <td width="33%" valign="top" align="center">
      <br>
      <h3 align="center"><img src="https://api.iconify.design/lucide/cloud-upload.svg?color=%233B82F6" width="20" height="20">&nbsp; Shared history</h3>
      <p align="center">Optional S3 backend with per-team prefixes, so a whole team sees the same run history across machines.</p>
      <br>
    </td>
  </tr>
</table>

<img src="assets/dividers/table-of-contents.svg" alt="" width="100%"/>

## Table of Contents

- [Installation](#installation)
- [Usage](#usage)
  - [Options](#options)
  - [Examples](#examples)
- [Web UI](#web-ui)
- [S3 Backend](#s3-backend)
  - [Team Usage](#team-usage)
- [Data](#data)
  - [Storage Location](#storage-location)
  - [CI Detection](#ci-detection)
- [CLI Reference](#cli-reference)
- [Keyboard Shortcuts](#keyboard-shortcuts)
- [Community](#community)

<img src="assets/dividers/installation.svg" alt="" width="100%"/>

## Installation

```bash
# macOS and Linux, Homebrew
brew install Owloops/tap/tfjournal

# Linux and macOS, install script picks the right release asset
curl -sSL https://raw.githubusercontent.com/Owloops/tfjournal/main/install.sh | bash

# Any platform with Go 1.27 or newer
go install github.com/Owloops/tfjournal@latest

# From source
git clone https://github.com/Owloops/tfjournal.git
cd tfjournal
make build
```

### Package files

Every release ships native Linux packages plus executables for macOS and Windows. Grab them from the [latest release](https://github.com/Owloops/tfjournal/releases/latest):

| Platform | File |
|---|---|
| Debian, Ubuntu | `tfjournal_<version>_linux_amd64.deb`, `dpkg -i` |
| Fedora, RHEL, openSUSE | `tfjournal_<version>_linux_amd64.rpm`, `rpm -i` or `zypper install` |
| Alpine, Arch | `tfjournal_<version>_linux_amd64.apk`, `tfjournal_<version>_linux_amd64.pkg.tar.zst` |
| macOS | `tfjournal_Darwin_arm64`, `tfjournal_Darwin_x86_64` |
| Windows | `tfjournal_Windows_x86_64.exe`, move it somewhere on your `PATH` |

The install script handles the correct asset, architecture and `PATH` for you, which is why it is the shortest path on Linux and macOS.

<img src="assets/dividers/usage.svg" alt="" width="100%"/>

## Usage

Put `tfjournal --` in front of any Terraform command. The command runs unchanged and a run is recorded afterwards.

```bash
# Record a run
tfjournal -- terraform apply

# Works with OpenTofu and Terragrunt
tfjournal -- tofu plan
tfjournal -- terragrunt apply

# Name the workspace yourself when it cannot be detected
tfjournal -w prod -- terraform plan

# Browse the history
tfjournal

# List and inspect runs
tfjournal list
tfjournal show run_20260127T161654_7b953db4
```

### Shell Aliases

```bash
alias tf='tfjournal -- terraform'
alias tofu='tfjournal -- tofu'
alias tg='tfjournal -- terragrunt'
```

### Options

**`tfjournal [flags] -- <command>`**

- `-w, --workspace`: Workspace name, otherwise derived from the Terraform workspace or the repository path

**`tfjournal [flags]`** (TUI) and **`tfjournal list`** share the same filters:

- `--since`: Only runs newer than a duration, such as `7d` or `24h`
- `--status`: `success` or `failed`
- `--user`, `--branch`, `--program`: Filter by author, git branch or program
- `--has-changes`: Only runs that changed something
- `-n, --limit`: Maximum number of runs (TUI default: 100, `list` default: 20)

**`tfjournal list`** additionally accepts:

- `[workspace-pattern]`: Workspace name or glob, such as `prod/%`
- `--action`: `plan`, `apply`, `destroy`, `import` or `taint`
- `--json`: JSON output

### Examples

```bash
# Open the TUI on the last week of failed applies
tfjournal --since 7d --status failed

# What changed in production lately
tfjournal list 'prod/%' --since 30d --has-changes

# Runs by one person on a branch
tfjournal list --user alice --branch feat/api-scaling

# Machine-readable output
tfjournal list --json
tfjournal show run_20260127T161654_7b953db4 --json

# The captured output of a run
tfjournal show run_20260127T161654_7b953db4 --output
```

<img src="assets/dividers/web-ui.svg" alt="" width="100%"/>

## Web UI

```bash
tfjournal serve
```

Opens at <http://localhost:8080>. Same features as the TUI with mouse support.

<img src="assets/web.png" alt="tfjournal web ui" width="800"/>

### Configuration

| Env var | Flag | Default | Description |
|---------|------|---------|-------------|
| `TFJOURNAL_PORT` | `--port, -p` | `8080` | Port to listen on |
| `TFJOURNAL_BIND` | `--bind, -b` | `127.0.0.1` | Address to bind to |
| `TFJOURNAL_USERNAME` | - | - | Basic auth username |
| `TFJOURNAL_PASSWORD` | - | - | Basic auth password |

Enable basic auth when exposing beyond localhost:

```bash
TFJOURNAL_USERNAME=admin TFJOURNAL_PASSWORD=secret tfjournal serve --bind 0.0.0.0
```

<img src="assets/dividers/storage.svg" alt="" width="100%"/>

## S3 Backend

Set a bucket to share run history across machines. Writes go to local storage first, then upload to S3 in the background; the TUI loads local runs immediately and fetches S3 runs in the background.

```bash
export TFJOURNAL_S3_BUCKET=my-tfjournal
export TFJOURNAL_S3_REGION=us-east-1
export TFJOURNAL_S3_PREFIX=team-a  # optional
export AWS_PROFILE=my-profile      # optional, uses default credentials if not set
```

Without `TFJOURNAL_S3_BUCKET`, tfjournal uses local storage only.

### Team Usage

Share a single S3 bucket across teams using different prefixes. Each team sees only its own runs.

```bash
# Team A
export TFJOURNAL_S3_PREFIX=team-a

# Team B
export TFJOURNAL_S3_PREFIX=team-b
```

Within a team, filter by author with `tfjournal list --user alice` or search by name in the TUI.

<img src="assets/dividers/data.svg" alt="" width="100%"/>

## Data

Each run records:

```json
{
  "id": "run_20260127T161654_7b953db4",
  "workspace": "prod/app/api",
  "timestamp": "2026-01-27T16:16:54Z",
  "duration_ms": 154000,
  "status": "success",
  "exit_code": 0,
  "program": "terraform",
  "command": ["terraform", "apply"],
  "user": "alice",
  "git": {
    "commit": "1bf5499",
    "branch": "main",
    "dirty": false
  },
  "ci": {
    "provider": "github-actions",
    "actor": "alice"
  },
  "changes": { "add": 3, "change": 0, "destroy": 0 },
  "resources": [
    {
      "address": "aws_lambda_function.api",
      "action": "create",
      "duration_ms": 11000,
      "status": "success"
    }
  ]
}
```

### Storage Location

```
~/.local/share/tfjournal/
├── runs/
│   └── 2026/01/27/run_20260127T161654_7b953db4.json
└── outputs/
    └── 2026/01/27/run_20260127T161654_7b953db4.txt
```

Override with `TFJOURNAL_STORAGE_PATH`, or `XDG_DATA_HOME` for the parent directory.

### CI Detection

| Provider | Detection | Actor |
|----------|-----------|-------|
| GitHub Actions | `GITHUB_ACTIONS=true` | `GITHUB_ACTOR` |
| GitLab CI | `GITLAB_CI=true` | `GITLAB_USER_LOGIN` |

<img src="assets/dividers/cli.svg" alt="" width="100%"/>

## CLI Reference

### `tfjournal list [workspace-pattern] [flags]`

```text
Flags:
  --since string     Filter by time (7d, 24h)
  --user string      Filter by user
  --status string    Filter by status (success, failed)
  --program string   Filter by program (terraform, tofu, terragrunt)
  --action string    Filter by action (plan, apply, destroy, import, taint)
  --branch string    Filter by git branch
  --has-changes      Only runs with actual changes
  -n, --limit int    Max runs (default: 20)
  --json             JSON output
```

### `tfjournal show <run-id> [flags]`

```text
Flags:
  --output   Show captured output
  --json     JSON output
```

### `tfjournal serve [flags]`

```text
Flags:
  -p, --port int    Port (default: 8080, TFJOURNAL_PORT)
  -b, --bind string Bind address (default: 127.0.0.1, TFJOURNAL_BIND)
```

### `tfjournal completion bash|zsh|fish|powershell`

Generate shell completions.

<img src="assets/dividers/shortcuts.svg" alt="" width="100%"/>

## Keyboard Shortcuts

In the TUI:

| Keys | Action |
|---|---|
| <kbd>↑</kbd> <kbd>↓</kbd> or <kbd>j</kbd> <kbd>k</kbd> | Move through runs |
| <kbd>Enter</kbd> | Open the content pane, <kbd>Esc</kbd> returns to the list |
| <kbd>d</kbd> <kbd>e</kbd> <kbd>t</kbd> <kbd>o</kbd> | Details, Events, Timeline and Output views |
| <kbd>g</kbd> / <kbd>G</kbd> | First or last run; in Output, top or bottom of the log |
| <kbd>PgUp</kbd> / <kbd>PgDn</kbd> | Page through the captured output |
| <kbd>/</kbd> | Search, <kbd>Esc</kbd> to leave search |
| <kbd>s</kbd> | Sync local runs to S3 (when the S3 backend is configured) |
| <kbd>?</kbd> | Show or hide the key hints |
| <kbd>q</kbd> <kbd>Ctrl</kbd>+<kbd>c</kbd> | Quit |

<img src="assets/dividers/community.svg" alt="" width="100%"/>

## Community

Contributions are welcome. The TUI runs on [termui](https://github.com/gizak/termui) and [tcell](https://github.com/gdamore/tcell), which the [Owloops fork](https://github.com/Owloops/termui) keeps on a maintained terminal layer.

The demo above is recorded with [vhs](https://github.com/charmbracelet/vhs) from invented data. Run `./assets/demo.sh` to rebuild the binary, a fake `terraform`, a fake git repository and a fake run history in a temporary directory, then re-record `assets/demo.gif` without touching your own history.

<br>

<div align="center">

<sub>Built with&nbsp;<sub><img src="https://api.iconify.design/ph/heart-fill.svg?color=%233B82F6" width="14" height="14" alt="love"></sub>&nbsp;by <a href="https://owloops.com">Owloops</a></sub>

</div>

## License

[MIT](LICENSE)

---

> [!NOTE]
> This project was built with assistance from LLMs. Human review and guidance provided where needed.
