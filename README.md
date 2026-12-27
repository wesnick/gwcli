# gwcli - Command-line Gmail, Tasks & Calendar Client

A command-line interface for Gmail, Google Tasks, and Google Calendar, optimized for non-interactive use, shell scripting, and AI agent integration.

## About This Project

gwcli combines functionality from two open-source projects:

| Project | Author | What gwcli uses |
|---------|--------|-----------------|
| [cmdg](https://github.com/ThomasHabets/cmdg) | Thomas Habets | Gmail API client, message handling, and core architecture (TUI removed) |
| [gtasks](https://github.com/BRO3886/gtasks) | Siddhartha Varma | Google Tasks API integration patterns |

**Key characteristics:**
- **Pure CLI tool** - Designed for shell scripting and piping to other tools (no TUI)
- **Non-interactive** - All commands work without user interaction
- **Unified authentication** - Single credential set for Gmail, Tasks, and Calendar APIs

## License

This software is dual-licensed GPL and "Thomas is allowed to release a binary version that adds shared API keys and nothing else" (inherited from original cmdg).

See [LICENSE](LICENSE) for full GPL v2 text.

Additional components:
- gtasks patterns: Apache License 2.0 (Copyright Siddhartha Varma)

## OAuth Scopes

gwcli requires the following OAuth 2.0 scopes. When setting up OAuth credentials in Google Cloud Console or authorizing domain-wide delegation for service accounts, you must enable all six scopes.

### Required Scopes

| Scope | Description | Classification |
|-------|-------------|----------------|
| `https://www.googleapis.com/auth/gmail.modify` | Read/write all messages and threads (except permanent deletion) | Restricted |
| `https://www.googleapis.com/auth/gmail.settings.basic` | Manage basic mail settings | Restricted |
| `https://www.googleapis.com/auth/gmail.labels` | Create, read, update, and delete labels | Non-sensitive |
| `https://www.googleapis.com/auth/tasks` | Create, edit, organize, and delete tasks | Sensitive |
| `https://www.googleapis.com/auth/calendar` | Read/write access to calendars and events | Sensitive |
| `https://www.googleapis.com/auth/drive` | Read/write access to Drive files (export, download, upload) | Restricted |

**Drive scope note:** the full `drive` scope (not `drive.readonly`) is used so
that Drive write operations (`drive upload`/`drive update`) work alongside
read/export. It is only needed by the `artifacts download`, `drive`, and
`drive export`/`get`/`list`/`search`/`upload`/`update` commands — Gmail, Tasks,
and Calendar work without it. Existing OAuth users must re-run `gwcli
configure` to re-consent after the scope was added (Google does not grant new
scopes to an already-issued `token.json`). `artifacts list` is Gmail-only and
does **not** require the Drive scope.

**Google Keep scopes (service accounts only):** the `keep` commands use
`https://www.googleapis.com/auth/keep` (read/write) or
`https://www.googleapis.com/auth/keep.readonly` (read-only). They are **not**
part of the OAuth consent set above: Google's Keep API is enterprise-only and
is reachable solely through a Workspace service account with domain-wide
delegation. See [Google Keep](#google-keep-workspace-only).

### Command-to-Scope Matrix

This table shows which scopes are required for each command group:

| Command | `gmail.modify` | `gmail.settings.basic` | `gmail.labels` | `tasks` | `calendar` | `drive` |
|---------|:--------------:|:----------------------:|:--------------:|:-------:|:----------:|:-------:|
| **Messages** |
| `messages list` | Required | - | - | - | - | - |
| `messages read` | Required | - | - | - | - | - |
| `messages search` | Required | - | - | - | - | - |
| `messages send` | Required | - | - | - | - | - |
| `messages delete` | Required | - | - | - | - | - |
| `messages mark-read` | Required | - | - | - | - | - |
| `messages mark-unread` | Required | - | - | - | - | - |
| `messages move` | Required | - | - | - | - | - |
| **Labels** |
| `labels list` | - | - | Required | - | - | - |
| `labels apply` | Required | - | Required | - | - | - |
| `labels remove` | Required | - | Required | - | - | - |
| **Attachments** |
| `attachments list` | Required | - | - | - | - | - |
| `attachments download` | Required | - | - | - | - | - |
| **Artifacts** |
| `artifacts list` | Required | - | - | - | - | - |
| `artifacts download` | Required | - | - | - | - | Required |
| **Drive** |
| `drive get` | - | - | - | - | - | Required |
| `drive export` | - | - | - | - | - | Required |
| `drive list` | - | - | - | - | - | Required |
| `drive search` | - | - | - | - | - | Required |
| `drive upload` | - | - | - | - | - | Required |
| `drive update` | - | - | - | - | - | Required |
| **Filters** |
| `filters list` | - | - | Required | - | - | - |
| `filters get` | - | - | Required | - | - | - |
| `filters create` | - | - | Required | - | - | - |
| `filters delete` | - | - | Required | - | - | - |
| **Task Lists** |
| `tasklists list` | - | - | - | Required | - | - |
| `tasklists create` | - | - | - | Required | - | - |
| `tasklists delete` | - | - | - | Required | - | - |
| **Tasks** |
| `tasks lists` / `tasks lists create` / `tasks lists delete` | - | - | - | Required | - | - |
| `tasks list` | - | - | - | Required | - | - |
| `tasks get` (`read`) | - | - | - | Required | - | - |
| `tasks create` | - | - | - | Required | - | - |
| `tasks update` | - | - | - | Required | - | - |
| `tasks complete` | - | - | - | Required | - | - |
| `tasks delete` | - | - | - | Required | - | - |
| **Calendars** |
| `calendars list` | - | - | - | - | Required | - |
| **Events** |
| `events list` | - | - | - | - | Required | - |
| `events read` | - | - | - | - | Required | - |
| `events create` | - | - | - | - | Required | - |
| `events quickadd` | - | - | - | - | Required | - |
| `events update` | - | - | - | - | Required | - |
| `events delete` | - | - | - | - | Required | - |
| `events search` | - | - | - | - | Required | - |
| `events updated` | - | - | - | - | Required | - |
| `events conflicts` | - | - | - | - | Required | - |
| `events import` | - | - | - | - | Required | - |
| **Auth** |
| `auth token-info` | - | - | - | - | - | - |
| `configure` | - | - | - | - | - | - |

**Note:** The `gmail.modify` scope provides broad message access. Google considers this a "restricted" scope requiring app verification for public distribution. For personal use or within your organization, verification is not required.

## Introduction

gwcli provides command-line access to Gmail, Google Tasks, and Google Calendar using their respective APIs. It supports:

- **Gmail**: Listing, reading, searching, and sending messages with attachments
- **Gmail**: Label management and batch operations via stdin
- **Tasks**: Managing task lists and tasks (list, create, read, update, complete, delete; subtasks and due-date filters)
- **Calendar**: Managing calendars and events (list, create, update, delete, search, conflicts, import)
- **Filters**: Direct Gmail filter CRUD (list, get, create, delete)
- **Drive**: Direct Drive file access (get, export, list, search, upload, update) plus detection of Drive doc links in emails (`artifacts`)
- **Output**: JSON output for easy parsing and automation

## Why gwcli?

gwcli is designed to be easily used by AI agents and shell scripts:

```bash
# Get raw HTML email, convert to markdown
gwcli messages read --prefer-html <msg-id> | html2md

# Get plain text (default)
gwcli messages read <msg-id>

# Get structured JSON output
gwcli --json messages list --label INBOX

# Batch operations via stdin
echo "msg1\nmsg2\nmsg3" | gwcli messages mark-read --stdin

# Search and process
gwcli messages search "from:example.com" --json | jq '.[] | .subject'

# List task lists
gwcli --json tasks lists | jq '.[].title'

# Create a task in your primary list
gwcli tasks create --title "Review code" --due 2025-01-15

# List upcoming calendar events
gwcli events list --json | jq '.[].summary'

# Quick add event with natural language
gwcli events quickadd "Team meeting tomorrow at 3pm"

# Check for scheduling conflicts
gwcli events conflicts
```

## Installing

### Using go install (recommended)

Install directly from GitHub:

```bash
go install github.com/wesnick/gwcli@latest
```

This will install `gwcli` to your `$GOPATH/bin` or `$GOBIN` directory. Make sure this directory is in your `PATH`.

### Building from source

```bash
go build .
sudo cp gwcli /usr/local/bin
```

Or use the justfile:

```bash
just build
sudo cp dist/gwcli /usr/local/bin
```

## Setup Protocol

1. **Build or install gwcli** – `just build` writes `dist/gwcli`, or `go install github.com/wesnick/gwcli@latest` drops the binary in your `GOBIN`.
2. **Prepare the config directory** – `mkdir -p ~/.config/gwcli` and copy in `credentials.json`.
3. **Authorize** – For personal Gmail, run `gwcli configure` to generate `token.json`. For Workspace service accounts, skip this and use `--user you@example.com` on every invocation.
4. **Use gwcli commands** – e.g., `gwcli messages list`, `gwcli filters list`, `gwcli tasklists list`, `gwcli --user admin@example.com labels list`.

## Configuring

gwcli reads all authentication material from `~/.config/gwcli/`. Pick the authentication path that matches your account type and place the files called out below.

### OAuth (Desktop flow)

1. Visit the [Google Cloud Console](https://console.developers.google.com/), create (or reuse) a project, and enable the **Gmail API**, **Google Tasks API**, **Google Calendar API**, and **Google Drive API**.
2. Configure the OAuth consent screen and add the scopes gwcli needs (see [OAuth Scopes](#oauth-scopes) for details):
   - `https://www.googleapis.com/auth/gmail.modify`
   - `https://www.googleapis.com/auth/gmail.settings.basic`
   - `https://www.googleapis.com/auth/gmail.labels`
   - `https://www.googleapis.com/auth/tasks`
   - `https://www.googleapis.com/auth/calendar`
   - `https://www.googleapis.com/auth/drive`
3. Create an **OAuth Client ID** of type *Desktop app* and download the JSON credentials to `~/.config/gwcli/credentials.json`.
4. Run `gwcli configure` (or `just configure`) to finish the flow. The command prints a URL, prompts for the returned code, and writes `token.json` in the same directory.

Once both files exist you can run every command with your personal Gmail account.

### Service Accounts (Google Workspace)

gwcli supports a service-account authenticator to impersonate Workspace users:

1. In the Cloud Console, enable **Gmail API**, **Google Tasks API**, **Google Calendar API**, and **Google Drive API**, create a Service Account, enable **Domain-wide Delegation**, and download the JSON key to `~/.config/gwcli/credentials.json`.
2. In the Admin Console (`Security → API controls → Domain-wide delegation`) authorize the client ID from the JSON file with all six scopes:
   - `https://www.googleapis.com/auth/gmail.modify`
   - `https://www.googleapis.com/auth/gmail.settings.basic`
   - `https://www.googleapis.com/auth/gmail.labels`
   - `https://www.googleapis.com/auth/tasks`
   - `https://www.googleapis.com/auth/calendar`
   - `https://www.googleapis.com/auth/drive` (only needed for `artifacts download` and the `drive` commands; DWD token exchange is per-scope-set, so an entry authorizing only `drive.readonly` will **not** satisfy it)
3. Skip `gwcli configure` (service accounts do not use OAuth tokens). Instead, pass `--user user@example.com` to every gwcli command to select the mailbox:
   ```bash
   gwcli --user ops@example.com messages list --label SRE
   gwcli --user ops@example.com tasklists list
   gwcli --user ops@example.com events list
   ```
   The user can also come from `--impersonate` (alias of `--user`) or the `GWCLI_USER` environment variable.
4. Rotate the service-account key as needed; gwcli simply streams the file on every invocation.

### Configuration Files

gwcli stores configuration in `~/.config/gwcli/`:
- `credentials.json` – OAuth or service-account credentials (you provide this)
- `token.json` – OAuth access/refresh tokens (auto-generated during `gwcli configure`)

There is no label/filter config file: labels are read live from the Gmail API
and filters are managed with `gwcli filters`.

## Filter Management

gwcli manages Gmail filters directly via the Gmail API — no config file and
no external tool. Filters are plain CRUD.

```bash
# List all filters as a table (add --json for full detail)
gwcli filters list

# Show a single filter
gwcli filters get <filter-id>

# Create a filter (>=1 match criterion + >=1 action)
gwcli filters create --from newsletter@example.com --add-label receipts --archive
gwcli filters create --subject "[CI]" --add-label ci --mark-read
gwcli filters create --query "from:boss@example.com" --important --star

# Delete a filter (--force required; commands are non-interactive)
gwcli filters delete <filter-id> --force
```

**`filters create` flags**

- Match criteria (>=1 required): `--from`, `--to`, `--subject`, `--query`,
  `--has-attachment`
- Actions (>=1 required): `--add-label NAME|ID`, `--remove-label NAME|ID`
  (both repeatable), `--archive` (skip inbox), `--mark-read`, `--star`,
  `--important`, `--trash`, `--forward addr@example.com`

`--add-label`/`--remove-label` accept a label name or ID (resolved via
`gwcli labels list`). The Gmail API has no filter *update* — to change a
filter, delete it and create a new one. Keep the canonical inventory of an
account's filters in the gwcli skill doc (`claude-skill-gwcli/SKILL.md`) so
an agent can recreate them with `filters create`.

Labels themselves are created/deleted in the Gmail web UI; gwcli reads them
live from the Gmail API.

## Usage Examples

### Reading Messages

```bash
# List inbox messages
gwcli messages list

# List unread messages only
gwcli messages list --unread-only

# Read a message (default: markdown output)
gwcli messages read <message-id>

# Read message with raw HTML output
gwcli messages read --raw-html <message-id>

# Prefer plain text body over HTML
gwcli messages read --prefer-plain <message-id>

# Get just headers
gwcli messages read --headers-only <message-id>

# Get raw RFC822 format
gwcli messages read --raw <message-id>

# JSON output
gwcli --json messages read <message-id>
```

### Searching

```bash
# Search messages
gwcli messages search "from:example.com subject:important"

# Limit results
gwcli messages search "is:unread" --limit 10
```

### Sending

```bash
# Send email (body from stdin)
echo "Email body" | gwcli messages send \
  --to recipient@example.com \
  --subject "Hello"

# Send with attachments
gwcli messages send \
  --to recipient@example.com \
  --subject "Files attached" \
  --body "See attached files" \
  --attach file1.pdf \
  --attach file2.jpg
```

### Labels

```bash
# List all labels
gwcli labels list

# Apply label to message
gwcli labels apply "MyLabel" --message <message-id>

# Batch apply label (via stdin)
echo "msg1\nmsg2\nmsg3" | gwcli labels apply "Archive" --stdin

# Remove a label from a message
gwcli labels remove "Archive" --message <message-id>
```

**Note:** Labels are read live from the Gmail API (create/rename/delete them in the Gmail web UI). Manage filters with `gwcli filters`.

### Attachments

```bash
# List attachments in a message (shows index for easy selection)
gwcli attachments list <message-id>

# Download all attachments (defaults to ~/Downloads)
gwcli attachments download <message-id>

# Download specific attachment by index
gwcli attachments download <message-id> --index 0

# Download multiple attachments
gwcli attachments download <message-id> --index 0,1,2
gwcli attachments download <message-id> -i 0 -i 1

# Download by filename pattern (glob)
gwcli attachments download <message-id> --filename "*.pdf"
gwcli attachments download <message-id> -f "invoice*.xlsx"

# Download to specific directory
gwcli attachments download <message-id> --output-dir ./attachments

# Download single attachment to specific file
gwcli attachments download <message-id> --index 0 --output myfile.pdf
```

**Note:** Attachments are automatically numbered (index: 0, 1, 2...) when viewing messages. Use the index for reliable selection. Filename conflicts are handled automatically with ` (n)` suffix.

### Drive Artifacts (doc links in emails)

Some emails (notably Gemini/Google Meet "Notes by Gemini" chips) link a Google
Doc/Drive file in the body rather than attaching a MIME part. The `artifacts`
command group detects and fetches these. It mirrors `attachments` 1:1.

```bash
# List Drive artifacts linked from a message (Gmail only — no Drive scope)
gwcli artifacts list <message-id>
gwcli artifacts list <message-id> --json

# Download/export an artifact (requires the full drive scope)
gwcli artifacts download <message-id> --index 0 --output notes.md
gwcli artifacts download <message-id> --filename "Notes*" --output-dir ~/Downloads
```

Native Google-apps files are **exported** (Docs → markdown, Sheets → CSV,
Slides/unknown → PDF, Drawings → PNG); uploaded binary files are downloaded
as-is. Selection flags match `attachments download` (`--index/-i`,
`--filename/-f`, `--output-dir`, `--output`). Detected artifacts also appear in
`gwcli messages read` frontmatter / `--json` under `drive_artifacts`.

### Drive (direct file access)

The `drive` command group works with any Drive file by **ID or Drive/Docs
URL** — no email involved. All `drive` commands require the full `drive` scope.

```bash
# Metadata only (no download)
gwcli drive get <file-id|url>
gwcli drive get https://docs.google.com/document/d/<id>/edit --json

# Export/download by ID or URL
gwcli drive export <file-id|url> --output notes.md
gwcli drive export <file-id|url> --output-dir ~/Downloads
gwcli drive export <file-id|url> --export-format pdf   # override per-type default
gwcli drive export <file-id|url> --output -            # content to stdout

# List / search (paginated, across all drives)
gwcli drive list --query "mimeType='application/pdf'" --limit 50
gwcli drive list --folder <folder-id>
gwcli drive search "quarterly plan"

# Upload / replace content
gwcli drive upload ./report.pdf --folder <folder-id> --name "Q3 Report.pdf"
gwcli drive upload *.csv --folder <folder-id> --convert   # CSV->Sheet, DOCX->Doc, ...
gwcli drive upload notes.md --folder <folder-id>          # stays a native Markdown file
gwcli drive update <file-id|url> ./report.pdf --name "Q3 Report (final).pdf"
gwcli drive update <file-id|url> ./notes.md --if-revision <headRevisionId>
```

`--convert` converts by extension to the native Google type. Markdown
(`.md`/`.markdown`) is the exception: it always uploads as a native
`text/markdown` file, stored byte-for-byte (see Native Markdown files).
Converting Markdown to a Google Doc and exporting it back is lossy (YAML
frontmatter and table alignment rows get rewritten), so pass `--as doc` only
when a Doc is what you want.

`--export-format` accepts a friendly alias (`pdf`/`md`/`docx`/`xlsx`/`csv`/
`png`/...) or a raw MIME type. Google Docs/Sheets/Slides `Files.Export` has a
~10 MB cap; gwcli detects this and suggests `--export-format pdf` (server-side
PDF export is not subject to the same cap).

#### Native Markdown files

Drive stores `.md`/`.markdown` files as native Markdown: Drive renders a
preview, and Docs opens them in Markdown Mode. Uploading natively beats
converting to a Google Doc, because Doc conversion corrupts YAML frontmatter.

Native Markdown is faithful **storage**: upload, download, `drive update`
and API comments never touch the bytes, and opening a file in Docs or the
Drive preview without editing leaves it unchanged. **Saving from Docs is
not faithful.** Any edit or comment in Docs Markdown Mode re-serializes the
whole file:

- YAML frontmatter is read as a rule plus a heading and saved as
  `## title: … tags: \[a, b\]`. TOML `+++` frontmatter collapses to one
  escaped line.
- `[[wikilinks]]` are escaped to `\[\[wikilinks\]\]`; `> [!note]` callouts
  are escaped and merged onto one line.
- Table alignment rows are rewritten, `&nbsp;` paragraphs are inserted
  between blocks, and the trailing newline is dropped.
- Comments made in Docs are stored **in the file**: the anchored text is
  wrapped in `<!-- gdoc_comment_begin: cN -->…<!-- gdoc_comment_end: cN -->`
  and a trailing YAML block (`gdoc_comments:`) holds author, time, body and
  quote. `drive comments` (the Drive comments API) does not see them; it only
  sees comments made through the API.

Footnotes, fenced code blocks, task lists, and YAML inside a fenced block or
an HTML comment survive. Treat a changed `headRevisionId` on a file nobody
pushed through gwcli as a Docs save, and check its content before trusting it.

The commands for the storage loop, plus the edit and comment tooling for
files where Docs fidelity is acceptable:

```bash
# Write: upload a native Markdown file (never converted, even with --convert)
gwcli drive upload ./plan.md --folder <folder-id> --json   # -> id, headRevisionId

# Pull: content + the revision token in one call, no temp file
gwcli drive export <file-id> --output - --json > pull.json
jq -r .content pull.json > plan.md
rev=$(jq -r .headRevisionId pull.json)

# Push: refused (exit 4) if the file changed since the pull
gwcli drive update <file-id> ./plan.md --if-revision "$rev" --json
gwcli drive upload ./plan.md --folder <folder-id> --upsert --if-revision "$rev"

# Comment loop: read what people said, answer, resolve
gwcli drive comments list <file-id> --json                 # open comments
gwcli drive comments list <file-id> --include-resolved
gwcli drive comments add <file-id> --content "Updated the rollout dates"
gwcli drive comments reply <file-id> <comment-id> --content "Fixed" --resolve
gwcli drive comments resolve <file-id> <comment-id>
echo "Long reply" | gwcli drive comments reply <file-id> <comment-id> --content -

# Migrate an existing Google Doc to a native .md file
gwcli drive to-md <doc-id|url> --json                      # -> droppedComments
gwcli drive to-md <doc-id|url> --folder <folder-id> --upsert --trash-original
```

- `drive export --output -` writes the content to stdout. With `--json` it
  prints one object with `content` (UTF-8 text) plus `headRevisionId`,
  `md5Checksum` and `modifiedTime`. `drive get` also shows `headRevisionId`,
  `md5Checksum` and `webViewLink`.
- `--if-revision <headRevisionId>` / `--if-md5 <md5>` on `drive update` and
  `drive upload --upsert` re-read the file before writing and refuse with
  exit code 4 if it changed. Re-pull, merge, then push again. Drive has no
  conditional write, so the check is racy, but it catches a person editing
  the file between the pull and the push. Native Google files have no
  revision checksum, so the guard applies to uploaded files such as
  Markdown.
- `drive comments` covers unanchored comments: `list` passes `anchor` and
  `quotedFileContent` through, and `add` never creates an anchor.
- `drive to-md` exports a Doc as Markdown into `<doc name>.md` in the Doc's
  folder (or `--folder`). Doc comments do not carry over; the count of
  unresolved ones is printed as a warning and returned as `droppedComments`.
  `--trash-original` trashes the Doc afterwards (reversible).

### Task Lists

```bash
# List all task lists (ID + title)
gwcli tasks lists                       # same as: gwcli tasklists list
gwcli tasks lists --json

# Create a new task list
gwcli tasks lists create --title "Work Projects"   # same as: gwcli tasklists create "Work Projects"

# Delete a task list (--force required)
gwcli tasks lists delete <tasklist-id> --force
```

### Tasks

```bash
# Every task command defaults to your primary list (@default);
# pass --list-id/-l <tasklist-id> to target another list.

# List open tasks: [ ]/[x] status, title (subtasks indented under their parent), due date, ID
gwcli tasks list
gwcli tasks list --list-id <tasklist-id>
gwcli tasks list --show-completed                      # include completed/hidden tasks
gwcli tasks list --due 2026-10-01                      # due on that day
gwcli tasks list --due-min 2026-10-01 --due-max 2026-10-07   # inclusive range
gwcli tasks list --limit 50 --json

# Create a task (--due accepts YYYY-MM-DD or RFC3339; only the date is kept)
gwcli tasks create --title "Review PR"
gwcli tasks create --title "Submit report" --notes "Q4 summary" --due 2026-10-15 --list-id <tasklist-id>
gwcli tasks create --title "Sub-step" --parent <parent-task-id>   # subtask

# Task details, including parent and subtasks (--json adds "subtasks": [...])
gwcli tasks get <task-id>

# Update title/notes/due/status (only the flags you pass change)
gwcli tasks update <task-id> --title "New title" --due 2026-10-20
gwcli tasks update <task-id> --clear-due --clear-notes
gwcli tasks update <task-id> --status needsAction      # reopen a completed task

# Mark completed
gwcli tasks complete <task-id>

# Delete (--force required)
gwcli tasks delete <task-id> --force
```

The older positional forms still work: `tasks list <tasklist-id>`,
`tasks create <tasklist-id> --title ...`, `tasks read|complete|delete
<tasklist-id> <task-id>` (`read` is an alias of `get`), `--include-completed`
(alias of `--show-completed`), and the `tasklists list|create|delete` group.

### Google Keep (Workspace only)

Google Keep's API is enterprise-only, so `gwcli keep` works **exclusively**
with a service account using domain-wide delegation — there is no
`gwcli configure` / browser-consent path for Keep, and OAuth (`installed`)
credentials are rejected with setup instructions. Setup:

1. Enable the **Google Keep API** in the service account's Cloud project.
2. In the Admin Console (`Security → API controls → Domain-wide delegation`)
   authorize the service account's numeric Client ID for
   `https://www.googleapis.com/auth/keep` (read/write). Read-only commands
   (`list`/`get`) also work if only `https://www.googleapis.com/auth/keep.readonly`
   is authorized: gwcli tries the full scope first and falls back to read-only.
3. Pass the user to impersonate with `--user`/`--impersonate` or `GWCLI_USER`.

Keep requests only the Keep scope (DWD token exchange is all-or-nothing per
scope set), so the Gmail/Tasks/Calendar scopes don't need to be authorized to
use Keep, and Keep never reads `token.json`.

```bash
# Every keep command needs a service account + an impersonated Workspace user
export GWCLI_USER=alice@example.com       # or pass --user / --impersonate

# List notes (non-trashed by default; --limit 0 = no cap)
gwcli keep list
gwcli keep list --filter 'create_time > "2026-01-01T00:00:00Z"' --limit 20
gwcli keep list --filter 'trashed = true' --json

# Show a note (text body or checklist items; accepts <id> or notes/<id>)
gwcli keep get <note-id>
gwcli keep get <note-id> --json

# Create a text note or a checklist (exactly one of --text / --checklist)
gwcli keep create --title "Ideas" --text "Ship the Keep integration"
echo "body from stdin" | gwcli keep create --title "Ideas" --text -
gwcli keep create --title "Groceries" --checklist "Milk, 2%" --checklist "Eggs"

# Permanently delete a note (--force required; the API has no undo)
gwcli keep delete <note-id> --force
```

### Calendars

```bash
# List all accessible calendars
gwcli calendars list

# List calendars with JSON output
gwcli --json calendars list

# Filter by minimum access role
gwcli calendars list --min-access-role owner
```

### Events

```bash
# List upcoming events (default: primary calendar)
gwcli events list

# List events from a specific calendar
gwcli events list work@group.calendar.google.com

# List events in a date range
gwcli events list --time-min "2025-01-01T00:00:00Z" --time-max "2025-01-31T23:59:59Z"

# Search events by text
gwcli events list --query "meeting"

# Get event details
gwcli events read <event-id>
gwcli events read <calendar-id> <event-id>

# Create event with full details
gwcli events create --summary "Team Meeting" \
  --start "2025-01-15T10:00:00Z" \
  --end "2025-01-15T11:00:00Z" \
  --location "Conference Room A"

# Create all-day event
gwcli events create --summary "Company Holiday" --start "2025-01-20" --all-day

# Create event with attendees and reminders
gwcli events create --summary "Planning Session" \
  --start "2025-01-15T14:00:00Z" \
  --attendee alice@example.com \
  --attendee bob@example.com \
  --reminder "15m popup" \
  --reminder "1h email"

# Quick add with natural language
gwcli events quickadd "Lunch with Bob tomorrow at noon"
gwcli events quickadd "Team standup every Monday at 9am"

# Update an event
gwcli events update <event-id> --summary "Updated Title"
gwcli events update <event-id> --location "Room B"
gwcli events update <event-id> --reminder "1w popup"   # replaces existing reminders
gwcli events update <event-id> --clear-reminders
gwcli events update <event-id> --default-reminders

# Delete an event
gwcli events delete <event-id>
gwcli events delete <event-id> --force

# Search across multiple calendars
gwcli events search "review" --calendar primary --calendar work@group.calendar.google.com

# Find recently updated events
gwcli events updated --updated-min "2025-01-01T00:00:00Z"

# Detect scheduling conflicts
gwcli events conflicts
gwcli events conflicts --time-max "2025-02-01T00:00:00Z"

# Import events from ICS file
gwcli events import --file meeting.ics
gwcli events import --file meeting.ics --dry-run
cat events.ics | gwcli events import --file -
```

**Reminder format:** `<number>[w|d|h|m] [popup|email]`
- `15` or `15m` - 15 minutes before, popup notification
- `1h` - 1 hour before, popup
- `2d popup` - 2 days before, popup
- `1w email` - 1 week before, email

### Batch Operations

```bash
# Mark multiple messages as read
cat message-ids.txt | gwcli messages mark-read --stdin

# Delete multiple messages
gwcli messages search "older_than:1y" --json | \
  jq -r '.[].id' | \
  gwcli messages delete --stdin --force
```

## JSON Output

All commands support `--json` flag for structured output:

```bash
gwcli --json messages list | jq '.[0]'
{
  "id": "18f4a2b3c5d6e7f8",
  "threadId": "18f4a2b3c5d6e7f8",
  "labels": ["INBOX", "UNREAD"],
  "date": "Jan 02",
  "from": "sender@example.com",
  "subject": "Example Subject",
  "snippet": "Email preview text..."
}
```

## Output Formats

By default, `gwcli messages read` converts HTML email bodies to markdown automatically (using the html-to-markdown library). No external tools are needed.

| Flag | Output Format |
|------|---------------|
| (default) | Markdown with YAML frontmatter |
| `--raw-html` | Raw HTML with HTML-formatted headers |
| `--prefer-plain` | Plain text with YAML frontmatter |
| `--raw` | Raw RFC822 format |

```bash
# Default: HTML converted to markdown
gwcli messages read <msg-id>

# Raw HTML (if you need the original HTML)
gwcli messages read --raw-html <msg-id>

# Plain text only
gwcli messages read --prefer-plain <msg-id>
```

## Comparison with Source Projects

gwcli combines and extends functionality from two projects:

### vs cmdg

| Feature | cmdg | gwcli |
|---------|------|-------|
| Interactive TUI | Yes (Pine/Alpine-like) | Removed |
| Command-line interface | No | Yes |
| HTML rendering | Uses lynx | Raw HTML/Markdown output |
| Scripting friendly | Limited | Designed for it |
| JSON output | No | Yes |
| Batch operations | No | Yes (via stdin) |

### vs gtasks

| Feature | gtasks | gwcli |
|---------|--------|-------|
| Task lists | Yes | Yes |
| Tasks CRUD | Yes | Yes |
| Gmail integration | No | Yes |
| Unified credentials | N/A | Yes (single config dir) |
| Service account support | No | Yes |

### Calendar Features

gwcli provides comprehensive Google Calendar support:

| Feature | Description |
|---------|-------------|
| Calendar listing | List all accessible calendars with access roles |
| Event CRUD | Create, read, update, delete events |
| Quick add | Natural language event creation ("Lunch tomorrow at noon") |
| Search | Full-text search across calendars |
| Conflict detection | Find overlapping events in a time range |
| ICS import | Import events from iCalendar files |
| Reminders | Configurable popup/email reminders |
| Attendees | Add attendees when creating events |
| All-day events | Create and manage all-day events |
| Service accounts | Full Workspace delegation support |

### Drive Features

gwcli provides direct Google Drive file access plus email-linked doc detection:

| Feature | Description |
|---------|-------------|
| Metadata | `drive get` — id, name, mimeType, size, modifiedTime, owners |
| Export/download | By file ID or Drive/Docs URL; native docs exported, binaries downloaded |
| Export format override | `--export-format` accepts an alias or raw MIME type |
| List / search | Paginated `Files.List` across all drives, raw `q` or term search |
| Upload / update | Create new files or replace existing file content |
| Email artifacts | Detect & fetch Drive doc links in emails (`artifacts`, Gemini/Meet chips) |
| Size-cap handling | Actionable PDF-fallback hint when Docs export exceeds the ~10 MB limit |

## Contributing

This fork focuses on CLI automation and simplicity. PRs welcome for:
- Bug fixes
- Additional CLI commands
- Better JSON output structures
- Shell completion scripts


## Support

For issues specific to gwcli (CLI functionality), open an issue on this repository.
