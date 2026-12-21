# ficha

ficha estimates what your Claude Code sessions cost at Anthropic API list prices. It breaks spend down by message, agent, and model, tracks token usage and context-window fill, and totals usage across a project or across every project on your machine. Live views (`watch` and `breakdown`) update in real time as Claude works.

All figures are calculated from Anthropic's published API rates. If you pay per token, the totals should track closely with your bill aside from a few [unmodeled charges](#what-isnt-modeled). If you're on a Claude subscription, they show what the same work would have cost over the API.

ficha runs offline and read-only. It reads the local transcripts that Claude Code writes to disk, makes no network requests, and writes no files. It is an independent project, not affiliated with or endorsed by Anthropic.

<table>
  <tr>
    <td width="50%" valign="top"><a href="docs/ficha-watch.webp"><img src="docs/ficha-watch.webp" alt="ficha watch, the live session cost dashboard"></a></td>
    <td width="50%" valign="top"><a href="docs/ficha-breakdown.webp"><img src="docs/ficha-breakdown.webp" alt="ficha breakdown, the per-message cost table"></a></td>
  </tr>
  <tr>
    <td valign="top"><em><code>ficha watch</code>: live session dashboard showing cost by token type, cache savings, context-window fill, per-agent and per-model breakdowns, and spend over time.</em></td>
    <td valign="top"><em><code>ficha breakdown</code>: live, scrollable table of every message with its cost, tokens, and agent. Main-conversation and subagent messages interleave chronologically.</em></td>
  </tr>
</table>

## Quick start

1. Install ficha on the machine where Claude Code runs (or inside WSL if Claude Code runs there). On macOS and Linux:

   ```sh
   curl -fsSL https://raw.githubusercontent.com/bardisty/ficha/main/install.sh | sh
   ```

   If the installer prints a `PATH` line, run it and open a new terminal. See [Install](#install) for Windows, mise, and source builds.

2. Move into a directory where you've run Claude Code and inspect its sessions:

   ```sh
   cd ~/code/my-project
   ficha            # latest session: cost, tokens, context, and agents
   ficha list       # all sessions in this project, newest first
   ficha summary    # project-wide totals
   ficha global     # totals across every project
   ```

3. While Claude is working, open a second terminal in the same directory for a live view:

   ```sh
   ficha watch      # live dashboard that follows each new session
   ficha breakdown  # per-message cost, tokens, and agent as replies arrive
   ```

   Press `?` to see keyboard shortcuts and `q` to quit.

If ficha reports that Claude Code has no sessions in that directory, make sure you're running it from the directory where you launched Claude Code rather than a subdirectory. See [Troubleshooting](#troubleshooting) for other first-run issues.

## Install

Install ficha in the same environment where Claude Code runs, because it reads the transcripts stored in that machine's home directory.

ficha supports Linux, macOS, and Windows (all three are tested in CI) and has been verified against Claude Code 2.1 transcripts.

### Install script

**macOS and Linux:**

```sh
curl -fsSL https://raw.githubusercontent.com/bardisty/ficha/main/install.sh | sh
```

**Windows (PowerShell):**

```powershell
irm https://raw.githubusercontent.com/bardisty/ficha/main/install.ps1 | iex
```

The installer downloads the latest binary for your platform, verifies its SHA-256 checksum against `checksums.txt`, and installs it only if the checksum matches:

- **macOS and Linux:** Installs to `~/.local/bin`. The script never edits your shell startup files; if `~/.local/bin` isn't on your `PATH`, it prints the exact line to add.
- **Windows:** Installs to `%LOCALAPPDATA%\Programs\ficha` and adds that folder to your user `PATH` automatically.

Re-run the script anytime to upgrade. To pin a specific release or choose another directory, set `FICHA_VERSION` or `FICHA_INSTALL_DIR`:

```sh
# macOS and Linux
curl -fsSL https://raw.githubusercontent.com/bardisty/ficha/main/install.sh | FICHA_VERSION=v0.87.0 sh
```

```powershell
# Windows (PowerShell)
$env:FICHA_VERSION = 'v0.87.0'
irm https://raw.githubusercontent.com/bardisty/ficha/main/install.ps1 | iex
```

You can inspect [install.sh](install.sh) and [install.ps1](install.ps1) before running them. If you'd rather download binaries manually or verify build provenance attestations, see [Installing by hand](docs/install.md).

### mise

With [mise](https://mise.jdx.dev):

```sh
mise use -g github:bardisty/ficha
```

### From source

Requires Go 1.26.8 or newer:

```sh
go install github.com/bardisty/ficha@latest
```

This installs `ficha` into `$(go env GOPATH)/bin` (usually `~/go/bin`), or `$GOBIN` if set. Make sure that directory is on your `PATH`. To build a specific release instead of the latest, replace `@latest` with a tag from the [releases page](https://github.com/bardisty/ficha/releases), such as `@v0.87.0`.

### WSL

- **Claude Code runs in WSL:** Install and run the Linux build of ficha inside WSL.
- **Claude Code runs on Windows, and you want reports inside WSL:** Pass `CLAUDE_CONFIG_DIR` for that single command:

  ```sh
  CLAUDE_CONFIG_DIR=/mnt/c/Users/<you>/.claude ficha global
  ```

  Don't export `CLAUDE_CONFIG_DIR` in your shell profile, because Claude Code inside WSL reads the same variable and would start storing its own settings and sessions in your Windows directory.

  For single-project commands across WSL, run ficha from a folder with the same name as the Windows project (such as the project folder under `/mnt/c`). It matches the project by name and prints a note confirming the match. Live views (`watch` and `breakdown`) work across the mount too, polling every 2 seconds so new messages or sessions can take up to 2 seconds to appear.

### Upgrading and uninstalling

**Upgrading:** Re-run the install script, or upgrade with `mise upgrade` or `go install github.com/bardisty/ficha@latest`. Check your installed version with `ficha version`.

Because ficha makes no network requests, it never checks for updates on its own. To stay up to date, watch the repository for releases only (**Watch → Custom → Releases**), follow the [releases feed](https://github.com/bardisty/ficha/releases.atom), or run `gh release list -R bardisty/ficha`.

If you have scripts consuming `-f json` or `-f csv`, check the [release notes](https://github.com/bardisty/ficha/releases) before upgrading. Until 1.0, minor releases may rename or remove fields.

**Uninstalling:** ficha writes no config or state files of its own. To remove it cleanly:

1. Delete the `ficha` binary (or run `mise unuse -g github:bardisty/ficha` if you installed with mise).
2. If you installed shell completion, remove the completion file (or remove the `ficha completion` line from each PowerShell `$PROFILE` where you added it).
3. On Windows, remove the `%LOCALAPPDATA%\Programs\ficha` folder and delete it from your user `PATH` in Environment Variables (you can open it with `rundll32 sysdm.cpl,EditEnvironmentVariables`).

## Usage

By default, ficha inspects the project in your current working directory, so run it from the folder where you started Claude Code. To inspect a different project without changing directories, pass `-p <dir>`.

| Command | Description |
| --- | --- |
| `ficha [show]` | Inspect the latest session (or a specific one): cost, tokens, context window, and agents |
| `ficha watch` | Live dashboard for the latest session, automatically following new sessions as they start |
| `ficha breakdown` | Live per-message table with agent, model, cost, and tokens; sort by cost or step through the priciest messages |
| `ficha list` | List this project's sessions (when, length, model, agents, cost, and title); filter with `--since` and `--until` |
| `ficha summary` | Aggregate totals across all sessions in this project |
| `ficha global` | Aggregate totals across every Claude Code project |
| `ficha statusline` | Print a compact summary line for Claude Code's status bar |
| `ficha version` | Print the installed version of ficha |

`show`, `watch`, and `breakdown` accept an optional session ID, a unique prefix of one, or the path to a `.jsonl` transcript file. Passing a transcript path or a full 36-character session ID works from any directory.

```sh
ficha show abc123                 # show the session whose ID starts with abc123
ficha watch abc123                # watch that session without switching to newer ones
ficha list -p ~/code/api          # list sessions for another project
ficha summary --since 7d          # this project's totals over the last 7 days
ficha global --top 5              # the 5 most expensive projects
ficha global --since today        # today's spend across every project
ficha global --since 7d --by-day  # daily totals across every project for the last 7 days
ficha -f json > out.json          # export the latest session as JSON
ficha summary -d -f csv           # export one CSV row per session
ficha show -f csv --messages      # export one CSV row per message
```

ficha can only report sessions whose transcripts are still on disk. Claude Code deletes transcripts older than 30 days by default (see [History stops after 30 days](#history-stops-after-30-days) to keep longer history).

### Live views

`ficha watch` and `ficha breakdown` pair well side by side: session totals and context fill in one terminal, individual messages in the other. Both automatically switch to a new session when one starts (such as after `/clear` or a restart), and wait for the first session if none exists in the project yet. Pass a session ID, a transcript path, or `--no-follow` to stay pinned to one session.

Press `?` in either view to display the key bindings. `breakdown` includes all of `watch`'s shortcuts plus `p` and `s`, and uses `a` differently. On narrow terminals, `breakdown` hides columns one by one starting with `IN`, and lists any hidden columns inside the `?` overlay.

| Key | Does |
| --- | --- |
| `q`, `ctrl+c` | quit |
| `?` | key list on/off; esc closes |
| `j/k`, `up/down` | scroll a line |
| `space/b`, `pgdn/pgup` | scroll a page |
| `d/u`, `ctrl+d/u` | scroll half a page |
| `g/G`, `home/end` | go to the top or bottom |
| `p` | breakdown: next costliest; esc clears |
| `s` | breakdown: sort by cost on/off |
| `a` | breakdown: step through main and agents |
| `a` | watch: show all agents on/off |
| `f` | follow new sessions on/off |
| `n` | switch to the newer session |
| `-` | back to the previous session |
| `r` | reload or retry |
| `ctrl+z` | suspend; needs a shell with job control, so not on Windows |

If you use tmux with `set -g mouse on`, the scroll wheel may freeze both views or do nothing until you add two bindings to `~/.tmux.conf`. See [Scrolling in tmux](#scrolling-in-tmux).

### Flags

These global flags work on every command except `version` and `completion`:

| Flag | Description |
| --- | --- |
| `-v, --verbose` | Print debug details, including each path searched for sessions |
| `--no-color` | Disable colored output (equivalent to setting `NO_COLOR`) |
| `--ascii` | Use plain ASCII characters instead of Unicode box-drawing and symbols |

Command-specific flags:

| Flag | Commands | Description |
| --- | --- | --- |
| `-f, --format <fmt>` | `show`, `list`, `summary`, `global` | Output format: `table` (default), `json`, or `csv` |
| `-p, --project <dir>` | `show`, `watch`, `breakdown`, `list`, `summary` | Project directory to inspect (default: current directory) |
| `--project-dir <name>` | `show`, `watch`, `breakdown`, `list`, `summary` | Exact project folder name under `~/.claude/projects`, used instead of `-p` |
| `--no-follow` | `watch`, `breakdown` | Stay on the starting session instead of following new ones |
| `--messages` | `show` | Include per-message records (`messages` array in JSON, one row per message in CSV) |
| `-d, --details` | `summary` | Include a per-session breakdown |
| `--expand-agents` | `summary` | Include each session's agents (requires `--details`) |
| `-d, --details` | `global` | List every project in the table, adding a cumulative column when sorted by cost |
| `-n, --top <n>` | `global` | Maximum number of projects shown in the table (default: 10) |
| `--sort-by <key>` | `list`, `summary`, `global` | For `list` and `summary --details`: `time` (default, newest first) or `cost`. For `global`: `cost` (default), `sessions`, `name`, or `activity` |
| `--since <when>` | `list`, `summary`, `global` | Count only messages from this point on (e.g., `2026-09-01`, `today`, `yesterday`, `7d`, `12h`) |
| `--until <when>` | `list`, `summary`, `global` | Count only messages before this point; a bare date includes that entire day |
| `--nested` | `list`, `summary` | Include projects in subdirectories at any depth, such as worktrees created by `claude --worktree` |
| `--by-day` | `summary`, `global` | Add a row per local calendar day with messages, newest first (table and JSON; spans all history if `--since` is omitted) |

Running bare `ficha` is shorthand for `ficha show` and accepts `-f`, `-p`, and `--project-dir`. Live views (`watch`, `breakdown`) and `statusline` do not support `-f json` or `-f csv`. Passing a flag that a command doesn't recognize exits with an error; passing a valid flag that has no effect in the current mode (such as `--no-follow` outside live views, `--messages` on table output, or `--by-day` with CSV) prints a warning.

### Color

On macOS and Linux, ficha queries your terminal for its background color and chooses a light or dark palette automatically. Inside `tmux` or `screen`, background detection isn't available so ficha defaults to dark; if you use a light theme there, set `COLORFGBG='0;15'` (quoted so the shell doesn't interpret `;` as a command separator). On Windows, ficha always uses the dark palette.

Color turns off automatically when output is piped or redirected to a file, except for `statusline`, which pipes directly into Claude Code. To keep color when piping to a pager, set `CLICOLOR_FORCE=1`:

```sh
CLICOLOR_FORCE=1 ficha summary | less -R
```

Run `ficha help environment` for the full list of environment variables that control color and paths.

## Shell completion

`ficha completion <shell>` generates completion scripts for bash, zsh, fish, and PowerShell. Completions cover commands, flag values (`-f`, `--sort-by`, `--since`, `--until`, and directories for `-p`), and session IDs. In shells that display descriptions, each session ID includes when it was last active and, when fast to parse, its title and message count.

Each setup below installs only into your home directory. Run it once and open a new shell. For system-wide setup instructions on bash or zsh, run `ficha completion <shell> --help`.

<details>
<summary>bash</summary>

```bash
mkdir -p ~/.local/share/bash-completion/completions
ficha completion bash > ~/.local/share/bash-completion/completions/ficha
```

`bash-completion` v2 loads this file automatically the first time you press Tab after `ficha`. Most desktop Linux installations already have it enabled. You can check by running `type _init_completion` in a new shell. If it isn't found, install `bash-completion` (e.g., `sudo apt-get install bash-completion` on Debian/Ubuntu); if a new shell still doesn't load it, add `. /usr/share/bash-completion/bash_completion` to `~/.bashrc`.

Without `bash-completion` v2, Tab falls back to completing filenames, and `source <(ficha completion bash)` fails with `_get_comp_words_by_ref: command not found`.

On macOS, the built-in bash 3.2 is too old for `bash-completion` v2. Use zsh (the macOS default), or switch your terminal to Homebrew's `bash` alongside `bash-completion@2`.

</details>

<details>
<summary>zsh</summary>

```zsh
mkdir -p ~/.zfunc
ficha completion zsh > ~/.zfunc/_ficha
```

Add `fpath=(~/.zfunc $fpath)` to `~/.zshrc` *above* the line that calls `compinit` (or above the line that sources `oh-my-zsh.sh` if you use Oh My Zsh). If your `~/.zshrc` doesn't initialize completions yet, add `autoload -Uz compinit && compinit` right below the `fpath` line.

If a new shell still doesn't complete `ficha`, clear the stale completion cache with `rm -f ~/.zcompdump*` and open a new shell.

</details>

<details>
<summary>fish</summary>

```fish
mkdir -p ~/.config/fish/completions
ficha completion fish > ~/.config/fish/completions/ficha.fish
```

</details>

<details>
<summary>PowerShell</summary>

Windows PowerShell 5.1 and PowerShell 7 use separate profiles, so run these commands in each one you use:

```powershell
New-Item -ItemType Directory -Force (Split-Path $PROFILE) | Out-Null
Add-Content $PROFILE '', 'ficha completion powershell | Out-String | Invoke-Expression'
```

The leading empty string ensures a newline if your profile doesn't end with one. If PowerShell blocks your profile with a script-execution error, run `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` to allow local scripts.

</details>

Claude Code project folder names begin with `-`, so complete them with an `=` sign: `--project-dir=<Tab>`. Without `=`, your shell treats the leading `-` as another flag.

## Scripting

### JSON and CSV

The `-f` flag selects the output format without filtering the data. Table-only flags like `global --top` never truncate JSON or CSV output.

- **JSON** emits one document per run, ready to pipe straight into `jq`.
- **CSV** emits a single flat table with consistent columns for pandas or spreadsheets, omitting nested structures like per-model breakdowns that only JSON carries.

Key guarantees across machine outputs:

- **No silent drops:** Unreadable input is always counted (`skipped_sessions`, `skipped_agents`, `skipped_lines`, `estimated_cost_messages`) and reported on stderr.
- **Reconciled agent spend:** Main-conversation and agent costs are always broken out separately, so `jq '.parent_cost.total_cost + .agents_cost.total_cost == .total_cost.total_cost'` holds (up to floating-point rounding).
- **Canonical model keys:** Keys in `cost_by_model` are normalized model IDs, so you can sum across sessions without deduplicating dated snapshots or provider prefixes.
- **Clear exit codes:** `0` when a report was produced (even if some input was skipped), `1` when no report could be produced, `2` for invalid CLI arguments, and `130` when a live view receives an external `SIGINT`. See [Exit status](docs/machine-output.md#exit-status) for details.

See [docs/machine-output.md](docs/machine-output.md) for the complete schema reference. Prior to 1.0, minor releases may rename or remove keys. [Compatibility](docs/machine-output.md#compatibility) explains how breaking changes are announced and how to pin a version.

### Claude Code status line and hooks

Claude Code passes `session_id` and `transcript_path` on stdin as JSON to hooks and status-line commands. `show`, `watch`, and `breakdown` accept either value.

`ficha statusline` reads `transcript_path` and the model name from that stdin JSON and prints a compact line showing the active model, context-window fill, recent per-message cost, and the session total (with the agents' share broken out):

```text
Opus 5.5 · ctx 68% · $0.19/msg ▲ · $72.58 (agents $41.45)
```

Enable it in `~/.claude/settings.json`:

```json
{
  "statusLine": {
    "type": "command",
    "command": "ficha statusline"
  }
}
```

- `$0.19/msg` is the average cost of recent messages in the main conversation; `▲` or `▼` appears when that average is more than 20% above or below the session average.
- Segments with nothing to show yet are omitted automatically: context before the first reply, per-message cost before the sixth message, and the agents' share when no agents have run.
- As the session approaches auto-compaction, the context readout shows remaining headroom (`ctx 90%, 67.0K to ~compaction`, then `past ~compaction`).
- Pass `ficha statusline --no-color` if you prefer uncolored output.

### tmux status bar

You can display today's spend for the project in the active tmux pane:

```tmux
set -g status-right '#(cd "#{pane_current_path}" && ficha summary --since today -f json 2>/dev/null | jq ".total_cost.total_cost * 100 | round / 100")'
```

In directories without Claude Code sessions, ficha exits with status 1 and writes nothing to stdout, leaving the segment blank. If it stays blank inside a project directory too, the tmux server probably doesn't have `ficha` or `jq` on its `PATH`. Check `tmux show-environment -g PATH`.

## How pricing works

ficha parses Claude Code's JSONL transcripts and multiplies each message's token counts by the bundled Anthropic API list prices for that model. Prompt caching has separate rates for 5-minute cache writes, 1-hour cache writes, and cache reads. Cache reads are discounted steeply compared to standard input rates:

- **90% off** on most models
- **95% off** on Opus 5.6, Opus 5.5, Sonnet 5.6, and Sonnet 5.5
- **97.5% off** on Fable 5.2, Mythos 5.2, Fable 5.1, and Mythos 5.1

The difference between what those cached tokens would have cost as fresh input and what they cost as cache reads is shown as **Savings**.

Subagents and Claude Code Workflow agents are included in all totals. Workflow agents are grouped under their workflow run, showing the run's name and status from its metadata.

Run `ficha help output` for a full glossary of every term on screen, including cache TTLs, Savings, messages, insights, Context, `~compaction`, spend rate, and the cost trend chart.

### What isn't modeled

- **Legacy long-context premiums:** On models older than Claude 4.6, 1M-context requests exceeding 200K input tokens carry a surcharge. ficha widens the reported context window to 1M, but prices all tokens at the base rate. (Claude 4.6 and later have no 200K surcharge; Haiku 5.5's >100K long-prompt tier *is* modeled.)
- **Fast mode:** Anthropic's fast-mode surcharge isn't modeled.
- **Web search:** Per-search charges billed on top of token usage aren't included.
- **Bedrock and Vertex billing:** ficha recognizes AWS Bedrock and Google Vertex model IDs and prices them at Anthropic's first-party rates. Because each cloud provider sets its own billing terms, treat these totals as approximations.

### Unknown and synthetic models

If a transcript uses a model not yet in ficha's price catalog, ficha falls back to **$3 input / $15 output per million tokens** and prints a stderr warning naming the model so you know the number is a placeholder. Because the context window is unknown too, the Context display shows raw token counts and notes that the window is unknown. See [Warning: unknown model](#warning-unknown-model) for next steps.

Claude Code also logs internal events (such as API errors) under the model name `<synthetic>`. Those lines cost $0 and never trigger a warning.

### Transcript format changes

Claude Code's transcript format is undocumented and can change between releases. Rather than guessing when a line doesn't match what it expects, ficha counts and warns about skipped lines. If skip warnings or `skipped_*` counters suddenly spike after a Claude Code update, please open a bug report.

## Privacy

ficha is strictly read-only. It opens only the transcript files under `~/.claude/projects/` (or `$CLAUDE_CONFIG_DIR/projects/` when set), matching Claude Code's own override so both tools always agree on where sessions live.

It makes no network requests, spawns no subprocesses, and never writes to disk. Nothing in the non-test codebase imports `net/http` or `os/exec` or opens any file for writing.

Because Claude Code transcripts contain your prompts and the code Claude read, treat them as sensitive. Nothing leaves your machine unless you copy and share ficha's output yourself.

## Troubleshooting

### "Claude Code has no sessions for …"

ficha looked in a directory that doesn't match where Claude Code recorded your sessions. Run it from the exact directory where you launched Claude Code (not a subdirectory), or pass that directory with `-p <dir>`. Add `-v` to see every path ficha checked.

If the message ends in `"yet"`, ficha found the project directory, but it currently contains no transcripts. Either Claude Code hasn't written one yet, or it deleted older transcripts after 30 days (see below).

### "no Claude Code data in …"

ficha didn't find any projects where it looked. This usually means ficha is running in a different environment from Claude Code (for example, on the host instead of inside a container or WSL), or `CLAUDE_CONFIG_DIR` points to the wrong folder. See [Install](#install).

### History stops after 30 days

Claude Code automatically deletes transcripts older than 30 days via `cleanupPeriodDays` in `~/.claude/settings.json`. To retain more history, increase it, for example:

```json
{ "cleanupPeriodDays": 365 }
```

Avoid setting it to `0`: current Claude Code versions reject `0`, and older releases had [bugs](https://github.com/anthropics/claude-code/issues/59248) with it. Raising the setting won't restore transcripts that have already been deleted.

### "Warning: unknown model"

Your version of ficha predates that model's pricing and is using fallback rates. The warning prints your current version and links to the releases page.

1. [Upgrade](#upgrading-and-uninstalling) first to see if a newer release already includes the model.
2. If the warning persists, open a [pricing update issue](https://github.com/bardisty/ficha/issues/new?template=pricing_update.yml) with the model ID and published rates, or submit a PR. Adding a model is a single catalog row plus tests (see [CONTRIBUTING.md](CONTRIBUTING.md#adding-a-models-pricing)).

### "Warning: … unparseable line(s) skipped"

Some transcript lines didn't match the schema ficha expects, which usually happens after a Claude Code update. Re-run with `-v` to see the affected sessions, files, and line numbers, then [file a bug](https://github.com/bardisty/ficha/issues/new?template=bug_report.yml) including your `claude --version`.

### Running Claude Code in WSL

Install and run the Linux build of ficha inside WSL. If you instead want to inspect a Windows Claude Code installation from inside WSL, see [WSL](#wsl).

### Scrolling in tmux

ficha intentionally does not capture mouse events so click-and-drag text selection keeps working. Most terminals translate mouse-wheel scrolling into arrow keys for full-screen apps, which scrolls `watch` and `breakdown` as expected. In tmux with `set -g mouse on`, that doesn't happen:

- **tmux 3.5 and older:** Scrolling up enters tmux copy mode: the clock and totals freeze, `[0/0]` appears in the top-right corner, and ficha looks hung until you press `q` or scroll back to the bottom.
- **tmux 3.6 and newer:** The mouse wheel does nothing.

Add these two lines to `~/.tmux.conf` (requires tmux 2.6 or newer) so the scroll wheel sends arrow keys to full-screen apps that don't capture the mouse, without changing tmux's behavior anywhere else:

```tmux
bind -n WheelUpPane if -Ft= '#{||:#{mouse_any_flag},#{pane_in_mode}}' 'send -M' "if -Ft= '#{alternate_on}' 'send -t= -N 3 Up' 'copy-mode -et='"
bind -n WheelDownPane if -Ft= '#{||:#{mouse_any_flag},#{pane_in_mode}}' 'send -M' "if -Ft= '#{alternate_on}' 'send -t= -N 3 Down'"
```

Reload your config inside tmux with `tmux source-file ~/.tmux.conf`. The `-t=` flag targets the pane under the cursor; without it, tmux prior to 3.0a sends scroll commands to the focused pane instead, which is often the wrong half of a `watch`/`breakdown` split.

### Colors are hard to read on a light background in tmux or screen

ficha can't query the terminal background inside tmux or screen and defaults to its dark palette. Run `export COLORFGBG='0;15'` first (see [Color](#color)).

### Garbled box-drawing characters

If frames render as characters like `lqqqk` and `x`, something between ficha and your terminal isn't running in UTF-8 mode, usually a tmux or screen client started under a non-UTF-8 locale over SSH or in a container.

- **Quick fix:** Pass `--ascii` to use plain ASCII frames.
- **Root fix:** Set a UTF-8 locale (such as `LANG=C.UTF-8`) in the shell *before* starting or attaching tmux/screen, or launch them with `tmux -u` or `screen -U`. Changing `LANG` inside an already-running tmux/screen session has no effect.

### Tab completion errors or completes filenames in bash

If Tab prints `_get_comp_words_by_ref: command not found` or completes filenames instead of ficha commands, `bash-completion` v2 isn't loaded. Expand the **bash** section under [Shell completion](#shell-completion) for setup instructions.

## Contributing

Bug reports and pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md) for local setup, the `make check` and `make ci` checks, versioning rules, and how to add pricing for a new model.

## License

[MIT](LICENSE)
