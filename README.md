# act-as-pr

[日本語はこちら](README_jp.md)

`act-as-pr` renders your local Git branch as if it were a GitHub pull request. It is a read-only preview: it does not create a real PR or send review data anywhere.

![act-as-pr Files changed preview](docs/images/files-changed.png)

## Install

Requires Go 1.23 or newer and Git. Install without cloning the repository:

```sh
go install github.com/YoshitsuguFujii/act-as-pr@latest
```

To install this release at a fixed version, use `go install github.com/YoshitsuguFujii/act-as-pr@v0.6.0`.

Ensure `$(go env GOPATH)/bin` (or your `GOBIN`) is on `PATH`. From a source checkout, you can also run `go install .` or build a standalone binary:

```sh
go build -o act-as-pr .
```

## Use

Run from any directory inside a Git repository. The normal command creates a snapshot, opens it, and exits:

```sh
act-as-pr main
act-as-pr master
act-as-pr HEAD~3
```

To keep the preview live while files change, add `--watch` (either flag ordering works):

```sh
act-as-pr main --watch
act-as-pr --watch main
```

This starts a local server, opens the preview, and runs until Ctrl-C. The page updates automatically as files are edited, staged, or committed.

To name the browser tab, pass `--title` in either mode. Without it, the tab keeps the default repository-based title:

```sh
act-as-pr main --title "My review"
act-as-pr main --watch --title "My review"
```

The base argument is required. Both modes offer three views:

| View | Comparison | Contents |
| --- | --- | --- |
| **Files changed** | `merge-base(base, HEAD) → HEAD` | Committed branch changes only. This is the original PR-style view. |
| **Commits** | `merge-base(base, HEAD)..HEAD` | Each commit and its individual diff, plus a separate **Uncommitted changes** item when the working state differs from `HEAD`. |
| **All changes** | `merge-base(base, HEAD) → current working state` | Committed, staged, unstaged, and untracked changes together. |

In **All changes** and **Uncommitted changes**, file headers label staged, unstaged, and untracked work. The file navigation uses matching `S`, `U`, and `?` markers. A file can show both Staged and Unstaged when it has changes in both places.

![All changes preview with staged and unstaged labels](docs/images/all-changes.png)

Each normal commit detail compares its first parent to the commit; merge commits also use their first parent. A root commit compares against the empty tree. **Uncommitted changes** compares `HEAD` with the current working state, including staged, unstaged, and untracked files. Ignored files are excluded.

### Switching commits

Switch between commits from the floating menu on the right edge.

![Switching commits from a commit detail](docs/images/commit-switching.gif)

### Reviewing files

Each diff has a **Viewed** button on every file. Marking a file viewed collapses it, updates the viewed count, and marks it in file navigation; press the button again to reopen it. Review progress is separate for each comparison. In watch mode, it survives automatic reloads for unchanged files and clears when that file's diff changes. Review state stays in the browser session and is never written to Git or sent to GitHub. Snapshot previews can restore it when the same HTML URL is reloaded and browser session storage is available.

While scrolling through a long diff, the current file header stays at the top with its path, copy button, and Viewed control until you reach the next file.

![Marking a file as viewed and scrolling with a sticky file header](docs/images/reviewing-files.gif)

### Unified and Split diffs

Use **Unified** and **Split** to switch between single-column and side-by-side diffs.

![Switching between Unified and Split diffs](docs/images/diff-view-switching.gif)

### Snapshot and watch modes

Snapshot mode writes one self-contained HTML file under the OS temporary directory and opens it with the macOS default browser (`xdg-open` on Linux). It uses `file://`, makes no network requests, starts no server, and exits immediately. The file contains the data for all three views and every commit detail. The page supports Unified and Split diff views, file navigation, folding, line numbers, character-level highlights within paired changed lines, and the system light/dark theme.

Save a file in watch mode to update the preview automatically.

![Watch mode updating the diff after a file is saved](docs/images/watch-mode.gif)

Watch mode serves the same viewer on `127.0.0.1` at an OS-assigned port. A read-only poll of the repository runs every 750 ms. When the view data changes, a Server-Sent Event tells the browser to reload the page. The viewer restores its selected tab, selected commit where still available, diff mode, folded files, navigation scroll, and page scroll. A brief reload may be visible for large previews.

## Safety

Git is invoked with argument arrays for read-only commands. Neither mode writes to the repository, index, refs, remotes, or Git config. Untracked files are read directly without staging them. Repository paths and diff text are HTML-escaped; the page uses a restrictive Content Security Policy and contains its CSS and JavaScript locally. No authentication, telemetry, GitHub API, external assets, or external communication is used.

Generated snapshot files contain the displayed source diffs and are stored with user-only permissions (`0600`) in the OS temporary directory. Watch mode exposes those diffs through a loopback-only server at a random ephemeral port. Its URL contains a fresh, unguessable per-process session token, required by both the page and event endpoint. The server provides GET/HEAD routes only and stops when the process is interrupted. Anyone with access to that URL while the process runs can read the preview, so treat the URL as sensitive.

## Limits

- Git command output is limited to 32 MiB. The complete preview has a 32 MiB aggregate patch budget, at most 200 PR-range commits, 1,000 untracked files, 2,000 files per view, and a 128 MiB HTML output limit. Exceeding a limit produces an error rather than silently omitting data. Both display modes and all commit details are included in the page, so large previews can still take time to render.
- Binary changes display a placeholder; binary content is not decoded.
- Syntax highlighting covers common source file extensions and a small keyword set. It is intentionally lightweight.
- The OS needs a configured default browser for automatic opening. If opening fails, the command reports the saved HTML path.
- Windows browser opening is not implemented.
