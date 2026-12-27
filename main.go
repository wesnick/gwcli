package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/alecthomas/kong"
)

var version = "dev"

func init() {
	// If version was set via ldflags (release builds), keep it as-is.
	if version != "dev" {
		return
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}

	// Tagged install: "go install github.com/...@v1.2.3" embeds the tag here.
	// Only accept a clean semver tag (e.g., "v1.2.3"). Ignore "(devel)" and
	// pseudo-versions like "v0.0.0-20210101..." which indicate local builds
	// or builds from non-tagged commits.
	if v := info.Main.Version; v != "" && v != "(devel)" && !strings.Contains(v, "-0.") {
		version = v
		return
	}

	// Untagged/dev build: fall back to the VCS commit hash embedded by
	// "go build" when run inside a git checkout.
	var rev, modified string
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rev = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if rev != "" {
		if len(rev) > 12 {
			rev = rev[:12]
		}
		version = rev
		if modified == "true" {
			version += "-dirty"
		}
	}
}

type CLI struct {
	Config  string `help:"Config directory path" default:"~/.config/gwcli" type:"path"`
	User    string `help:"User email for service account impersonation (required for service accounts)" aliases:"impersonate" env:"GWCLI_USER"`
	JSON    bool   `help:"JSON output format"`
	Verbose bool   `help:"Verbose logging"`
	NoColor bool   `help:"Disable colored output"`

	VersionFlag kong.VersionFlag `name:"version" short:"V" help:"Print version and exit"`

	Configure struct{} `cmd:"" help:"Configure OAuth authentication"`
	Version   struct{} `cmd:"" help:"Show version"`

	Auth struct {
		TokenInfo struct{} `cmd:"" aliases:"token-info" help:"Show OAuth token information and scopes"`
	} `cmd:"" help:"Authentication operations"`

	Messages struct {
		List struct {
			Label      string `help:"Label to list" default:"INBOX"`
			Limit      int    `help:"Max messages" default:"50"`
			UnreadOnly bool   `help:"Unread only" name:"unread-only"`
		} `cmd:"" help:"List messages"`

		Read struct {
			MessageID   string `arg:"" required:"" help:"Message ID"`
			Raw         bool   `help:"Output RFC822 format"`
			HeadersOnly bool   `help:"Show headers only" name:"headers-only"`
			RawHTML     bool   `help:"Output raw HTML with HTML-formatted metadata" name:"raw-html"`
			PreferPlain bool   `help:"Prefer plain text body over HTML" name:"prefer-plain"`
		} `cmd:"" help:"Read message"`

		Search struct {
			Query string `arg:"" required:"" help:"Gmail search query"`
			Limit int    `help:"Max results" default:"100"`
		} `cmd:"" help:"Search messages"`

		Send struct {
			To       []string `required:"" help:"Recipients"`
			Subject  string   `required:"" help:"Subject line"`
			Body     string   `help:"Message body (or read from stdin)"`
			Cc       []string `help:"CC recipients"`
			Bcc      []string `help:"BCC recipients"`
			Attach   []string `help:"File attachments" type:"existingfile"`
			HTML     bool     `help:"Send as HTML"`
			ThreadID string   `help:"Reply to thread" name:"thread-id"`
		} `cmd:"" help:"Send email"`

		Draft struct {
			To       []string `help:"Recipients"`
			Subject  string   `help:"Subject line"`
			Body     string   `help:"Message body (or read from stdin)"`
			Cc       []string `help:"CC recipients"`
			Bcc      []string `help:"BCC recipients"`
			Attach   []string `help:"File attachments" type:"existingfile"`
			HTML     bool     `help:"Compose as HTML"`
			ThreadID string   `help:"Associate with thread" name:"thread-id"`
		} `cmd:"" help:"Create a draft email"`

		Delete struct {
			MessageID string `arg:"" optional:"" help:"Message ID"`
			Stdin     bool   `help:"Read IDs from stdin"`
			Force     bool   `required:"" help:"Confirm deletion"`
		} `cmd:"" help:"Delete messages"`

		MarkRead struct {
			MessageID string `arg:"" optional:"" help:"Message ID"`
			Stdin     bool   `help:"Read IDs from stdin"`
		} `cmd:"" aliases:"mark-read" help:"Mark as read"`

		MarkUnread struct {
			MessageID string `arg:"" optional:"" help:"Message ID"`
			Stdin     bool   `help:"Read IDs from stdin"`
		} `cmd:"" aliases:"mark-unread" help:"Mark as unread"`

		Move struct {
			MessageID string `arg:"" optional:"" help:"Message ID"`
			To        string `required:"" help:"Destination label"`
			Stdin     bool   `help:"Read IDs from stdin"`
		} `cmd:"" help:"Move to label"`
	} `cmd:"" help:"Message operations"`

	Labels struct {
		List struct {
			System   bool `help:"System labels only"`
			UserOnly bool `help:"User labels only" name:"user-only"`
		} `cmd:"" help:"List labels"`

		Create struct {
			Name                  string `arg:"" required:"" help:"Name of the label to create (use '/' for nesting, e.g. 'Work/Urgent')"`
			MessageListVisibility string `name:"message-list-visibility" help:"Show label's messages in the message list: show|hide" enum:"show,hide," default:""`
			LabelListVisibility   string `name:"label-list-visibility" help:"Show label in the label list: labelShow|labelShowIfUnread|labelHide" enum:"labelShow,labelShowIfUnread,labelHide," default:""`
		} `cmd:"" help:"Create a new label"`

		Update struct {
			LabelID               string `arg:"" required:"" help:"Label ID or name to update"`
			Name                  string `name:"name" help:"New name for the label"`
			MessageListVisibility string `name:"message-list-visibility" help:"Show label's messages in the message list: show|hide" enum:"show,hide," default:""`
			LabelListVisibility   string `name:"label-list-visibility" help:"Show label in the label list: labelShow|labelShowIfUnread|labelHide" enum:"labelShow,labelShowIfUnread,labelHide," default:""`
		} `cmd:"" help:"Update (rename / change visibility of) a label"`

		Delete struct {
			LabelID string `arg:"" required:"" help:"Label ID or name to delete"`
			Force   bool   `name:"force" short:"f" help:"Confirm deletion"`
		} `cmd:"" help:"Delete a label"`

		Apply struct {
			LabelID   string `arg:"" required:"" help:"Label ID or name"`
			MessageID string `help:"Message ID" name:"message"`
			Stdin     bool   `help:"Read IDs from stdin"`
		} `cmd:"" help:"Apply label to messages"`

		Remove struct {
			LabelID   string `arg:"" required:"" help:"Label ID or name"`
			MessageID string `help:"Message ID" name:"message"`
			Stdin     bool   `help:"Read IDs from stdin"`
		} `cmd:"" help:"Remove label from messages"`
	} `cmd:"" help:"Label operations"`

	Attachments struct {
		List struct {
			MessageID string `arg:"" required:"" help:"Message ID"`
		} `cmd:"" help:"List attachments"`

		Download struct {
			MessageID string   `arg:"" required:"" help:"Message ID"`
			Index     []string `help:"Attachment index (0-based, supports comma-separated and multiple flags)" short:"i"`
			Filename  string   `help:"Filename pattern (glob)" short:"f"`
			OutputDir string   `help:"Output directory" type:"path" default:"~/Downloads"`
			Output    string   `help:"Output filename (single attachment only)"`
		} `cmd:"" help:"Download attachments"`
	} `cmd:"" help:"Attachment operations"`

	Artifacts struct {
		List struct {
			MessageID string `arg:"" required:"" help:"Message ID"`
		} `cmd:"" help:"List Google Drive artifacts linked from a message"`

		Download struct {
			MessageID string   `arg:"" required:"" help:"Message ID"`
			Index     []string `help:"Artifact index (0-based, supports comma-separated and multiple flags)" short:"i"`
			Filename  string   `help:"Title pattern (glob)" short:"f"`
			OutputDir string   `help:"Output directory" type:"path" default:"~/Downloads"`
			Output    string   `help:"Output filename (single artifact only)"`
		} `cmd:"" help:"Download/export Google Drive artifacts linked from a message"`
	} `cmd:"" help:"Google Drive artifact operations (Gemini/Meet doc links)"`

	Drive struct {
		Get struct {
			Ref string `arg:"" required:"" name:"file" help:"Drive file ID or Drive/Docs URL"`
		} `cmd:"" help:"Show Google Drive file metadata"`

		Export struct {
			Ref          string `arg:"" required:"" name:"file" help:"Drive file ID or Drive/Docs URL"`
			ExportFormat string `name:"export-format" help:"Override export format for native docs (alias e.g. pdf,md,docx,csv,xlsx or a raw MIME type)"`
			OutputDir    string `help:"Output directory (default ~/Downloads); a relative --output is placed inside it" type:"path"`
			Output       string `help:"Output filename (relative to --output-dir when given, else the current directory); - writes to stdout"`
		} `cmd:"" help:"Export/download a Google Drive file by ID or URL"`

		List struct {
			Query  string `name:"query" short:"q" help:"Raw Drive query expression (q parameter)"`
			Folder string `name:"folder" help:"Restrict to direct children of this folder ID"`
			Limit  int    `name:"limit" default:"100" help:"Max results (0 = no limit)"`
		} `cmd:"" help:"List Drive files"`

		Search struct {
			Term  string `arg:"" required:"" help:"Search term (matched against name and full text)"`
			Limit int    `name:"limit" default:"100" help:"Max results (0 = no limit)"`
		} `cmd:"" help:"Search Drive files by name/content"`

		Upload struct {
			Paths      []string `arg:"" required:"" name:"path" help:"Local file(s) or directory to upload"`
			Folder     string   `name:"folder" help:"Destination folder ID or URL"`
			Name       string   `name:"name" help:"Override the uploaded file name (single file only)"`
			Convert    bool     `name:"convert" help:"Convert to the native Google-apps type by extension (csv->Sheet, docx->Doc, ...); Markdown stays a native .md file (use --as doc to convert it)"`
			As         string   `name:"as" help:"Force the converted-to Google type, overriding extension inference: doc|sheet|slides|drawing|form or a raw application/vnd.google-apps.* type"`
			Upsert     bool     `name:"upsert" help:"Replace an existing same-name file in the destination instead of creating a duplicate"`
			IfRevision string   `name:"if-revision" help:"With --upsert: only replace if the existing file's headRevisionId still matches (exit 4 on mismatch)"`
			IfMD5      string   `name:"if-md5" help:"With --upsert: only replace if the existing file's md5Checksum still matches (exit 4 on mismatch)"`
		} `cmd:"" help:"Upload local file(s)/directory to Drive"`

		Update struct {
			Ref        string `arg:"" required:"" name:"file" help:"Drive file ID or Drive/Docs URL"`
			Path       string `arg:"" required:"" name:"path" type:"existingfile" help:"Local file with new content"`
			Name       string `name:"name" help:"Also rename the file"`
			IfRevision string `name:"if-revision" help:"Only write if the file's headRevisionId still matches (exit 4 on mismatch)"`
			IfMD5      string `name:"if-md5" help:"Only write if the file's md5Checksum still matches (exit 4 on mismatch)"`
		} `cmd:"" help:"Replace an existing Drive file's content"`

		Mkdir struct {
			Name     string `arg:"" required:"" name:"name" help:"Folder name to create"`
			Folder   string `name:"folder" help:"Parent folder ID or URL (default: My Drive root)"`
			NoDedupe bool   `name:"no-dedupe" help:"Always create a new folder even if one with this name already exists in the parent"`
		} `cmd:"" help:"Create a Drive folder (reuses an existing same-name folder by default)"`

		Mv struct {
			Ref    string `arg:"" required:"" name:"file" help:"Drive file ID or URL to move"`
			Folder string `name:"folder" required:"" help:"Destination folder ID or URL"`
		} `cmd:"" help:"Move (reparent) a Drive file into a folder"`

		Rename struct {
			Ref  string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
			Name string `arg:"" required:"" name:"name" help:"New name"`
		} `cmd:"" help:"Rename a Drive file (content untouched)"`

		Cp struct {
			Ref    string `arg:"" required:"" name:"file" help:"Drive file ID or URL to copy"`
			Name   string `name:"name" help:"Name for the copy"`
			Folder string `name:"folder" help:"Destination folder ID or URL"`
		} `cmd:"" help:"Copy a Drive file (template instantiation)"`

		Rm struct {
			Ref       string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
			Permanent bool   `name:"permanent" help:"Skip the trash and delete irreversibly"`
			Force     bool   `name:"force" short:"f" help:"Confirm deletion"`
		} `cmd:"" help:"Trash (default) or permanently delete a Drive file"`

		Share struct {
			Ref     string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
			Type    string `name:"type" default:"user" help:"Principal type: user, group, domain, anyone"`
			Role    string `name:"role" default:"reader" help:"Role: reader, commenter, writer, owner"`
			Email   string `name:"email" help:"Email address (for type user/group)"`
			Domain  string `name:"domain" help:"Domain name (for type domain)"`
			Notify  bool   `name:"notify" help:"Send a notification email"`
			Message string `name:"message" help:"Message included in the notification email"`
		} `cmd:"" help:"Grant a permission on a Drive file"`

		Link struct {
			Ref      string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
			Role     string `name:"role" default:"reader" help:"Link-sharing role: reader, commenter, writer"`
			NoAnyone bool   `name:"no-anyone" help:"Don't change sharing; just print the existing link"`
		} `cmd:"" help:"Get a shareable link (enables anyone-with-link by default)"`

		Permissions struct {
			Ref string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
		} `cmd:"" help:"List who can access a Drive file"`

		ToMd struct {
			Ref           string `arg:"" required:"" name:"doc" help:"Google Doc ID or URL"`
			Folder        string `name:"folder" help:"Destination folder ID or URL (default: the Doc's parent folder)"`
			Upsert        bool   `name:"upsert" help:"Replace an existing same-name .md file in the destination instead of creating a duplicate"`
			TrashOriginal bool   `name:"trash-original" help:"Trash the source Doc after the Markdown file is written (reversible)"`
		} `cmd:"" name:"to-md" help:"Migrate a Google Doc to a native Markdown (.md) file"`

		Comments struct {
			List struct {
				Ref             string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
				IncludeResolved bool   `name:"include-resolved" help:"Include resolved comments"`
				IncludeDeleted  bool   `name:"include-deleted" help:"Include deleted comments and replies"`
			} `cmd:"" help:"List comments on a Drive file (open comments by default)"`

			Add struct {
				Ref     string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
				Content string `name:"content" required:"" help:"Comment text (- to read from stdin)"`
			} `cmd:"" help:"Add an unanchored comment to a Drive file"`

			Reply struct {
				Ref       string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
				CommentID string `arg:"" required:"" name:"comment-id" help:"Comment ID"`
				Content   string `name:"content" help:"Reply text (- to read from stdin); optional with --resolve"`
				Resolve   bool   `name:"resolve" help:"Also resolve the comment"`
			} `cmd:"" help:"Reply to a comment on a Drive file"`

			Resolve struct {
				Ref       string `arg:"" required:"" name:"file" help:"Drive file ID or URL"`
				CommentID string `arg:"" required:"" name:"comment-id" help:"Comment ID"`
				Content   string `name:"content" help:"Optional closing reply text (- to read from stdin)"`
			} `cmd:"" help:"Resolve a comment on a Drive file"`
		} `cmd:"" help:"Read and answer comments on a Drive file"`
	} `cmd:"" help:"Google Drive operations"`

	Filters struct {
		List struct{} `cmd:"" help:"List all Gmail filters"`

		Get struct {
			FilterID string `arg:"" name:"filter-id" help:"ID of the filter to show"`
		} `cmd:"" help:"Show a single filter's details"`

		Create filtersCreateCmd `cmd:"" help:"Create a new filter"`

		Delete struct {
			FilterID string `arg:"" name:"filter-id" help:"ID of the filter to delete"`
			Force    bool   `name:"force" short:"f" help:"Skip confirmation"`
		} `cmd:"" help:"Delete a filter"`
	} `cmd:"" help:"Manage Gmail filters"`

	Tasklists struct {
		List struct{} `cmd:"" help:"List all task lists"`

		Create struct {
			Title string `arg:"" help:"Title for the new task list"`
		} `cmd:"" help:"Create a new task list"`

		Delete struct {
			TasklistID string `arg:"" name:"tasklist-id" help:"ID of the task list to delete"`
			Force      bool   `name:"force" short:"f" help:"Confirm deletion (required)"`
		} `cmd:"" help:"Delete a task list"`
	} `cmd:"" help:"Manage Google Tasks lists"`

	Tasks struct {
		Lists struct {
			List struct{} `cmd:"" default:"1" help:"List all task lists (default)"`

			Create struct {
				Title     string `arg:"" optional:"" help:"Title for the new task list"`
				TitleFlag string `name:"title" short:"t" help:"Title for the new task list"`
			} `cmd:"" help:"Create a new task list"`

			Delete struct {
				TasklistID string `arg:"" name:"tasklist-id" help:"ID of the task list to delete"`
				Force      bool   `name:"force" short:"f" help:"Confirm deletion (required)"`
			} `cmd:"" help:"Delete a task list"`
		} `cmd:"" help:"Manage task lists (same as the tasklists group)"`

		List struct {
			TasklistID    string `arg:"" optional:"" name:"tasklist-id" help:"Task list ID (positional form of --list-id)"`
			ListID        string `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
			ShowCompleted bool   `name:"show-completed" aliases:"include-completed" short:"a" help:"Include completed (and hidden) tasks"`
			Due           string `name:"due" help:"Only tasks due on this date (YYYY-MM-DD or RFC3339)"`
			DueMin        string `name:"due-min" help:"Only tasks due on or after this date (YYYY-MM-DD or RFC3339)"`
			DueMax        string `name:"due-max" help:"Only tasks due on or before this date (YYYY-MM-DD or RFC3339)"`
			Limit         int    `name:"limit" default:"0" help:"Max tasks (0 = no limit)"`
		} `cmd:"" help:"List tasks in a task list"`

		Create struct {
			TasklistID string `arg:"" optional:"" name:"tasklist-id" help:"Task list ID (positional form of --list-id)"`
			ListID     string `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
			Title      string `name:"title" short:"t" required:"" help:"Task title"`
			Notes      string `name:"notes" short:"n" help:"Task notes"`
			Due        string `name:"due" short:"d" help:"Due date (YYYY-MM-DD or RFC3339; only the date is kept)"`
			Parent     string `name:"parent" help:"Parent task ID (creates a subtask)"`
		} `cmd:"" help:"Create a new task"`

		Get struct {
			Args   []string `arg:"" name:"task-id" help:"Task ID (legacy form: <tasklist-id> <task-id>)"`
			ListID string   `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
		} `cmd:"" aliases:"read" help:"Get task details, including subtasks"`

		Update struct {
			Args       []string `arg:"" name:"task-id" help:"Task ID (legacy form: <tasklist-id> <task-id>)"`
			ListID     string   `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
			Title      string   `name:"title" short:"t" help:"New title"`
			Notes      string   `name:"notes" short:"n" help:"New notes"`
			Due        string   `name:"due" short:"d" help:"New due date (YYYY-MM-DD or RFC3339)"`
			Status     string   `name:"status" help:"New status: completed or needsAction"`
			ClearNotes bool     `name:"clear-notes" help:"Remove the task's notes"`
			ClearDue   bool     `name:"clear-due" help:"Remove the task's due date"`
		} `cmd:"" help:"Update a task's title, notes, due date, or status"`

		Complete struct {
			Args   []string `arg:"" name:"task-id" help:"Task ID (legacy form: <tasklist-id> <task-id>)"`
			ListID string   `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
		} `cmd:"" help:"Mark a task as completed"`

		Delete struct {
			Args   []string `arg:"" name:"task-id" help:"Task ID (legacy form: <tasklist-id> <task-id>)"`
			ListID string   `name:"list-id" short:"l" help:"Task list ID (default: @default, the primary list)"`
			Force  bool     `name:"force" short:"f" help:"Confirm deletion (required)"`
		} `cmd:"" help:"Delete a task"`
	} `cmd:"" help:"Manage Google Tasks"`

	Calendars struct {
		List struct {
			MinAccessRole string `name:"min-access-role" help:"Minimum access role (freeBusyReader, reader, writer, owner)"`
		} `cmd:"" help:"List all accessible calendars"`
	} `cmd:"" help:"Google Calendar operations"`

	Events struct {
		List struct {
			CalendarID   string `arg:"" optional:"" help:"Calendar ID (default: primary)"`
			TimeMin      string `name:"time-min" help:"Start time (RFC3339)"`
			TimeMax      string `name:"time-max" help:"End time (RFC3339)"`
			Query        string `name:"query" short:"q" help:"Search query"`
			MaxResults   int    `name:"max-results" default:"25" help:"Maximum events to return"`
			SingleEvents bool   `name:"single-events" default:"true" help:"Expand recurring events"`
		} `cmd:"" help:"List events in a calendar"`

		Read struct {
			EventID    string `arg:"" required:"" help:"Event ID"`
			CalendarID string `name:"calendar" short:"c" help:"Calendar ID (default: primary)"`
		} `cmd:"" help:"Get event details"`

		Create struct {
			CalendarID  string   `arg:"" optional:"" help:"Calendar ID (default: primary)"`
			Summary     string   `name:"summary" short:"s" required:"" help:"Event title"`
			Description string   `name:"description" short:"d" help:"Event description"`
			Location    string   `name:"location" short:"l" help:"Event location"`
			Start       string   `name:"start" required:"" help:"Start time (RFC3339 or YYYY-MM-DD for all-day)"`
			End         string   `name:"end" help:"End time (RFC3339 or YYYY-MM-DD, default: start + 1 hour)"`
			AllDay      bool     `name:"all-day" help:"Create all-day event"`
			Attendees   []string `name:"attendee" short:"a" help:"Attendee email (can repeat)"`
			Reminders   []string `name:"reminder" short:"r" help:"Reminder spec (e.g., '15m popup', '1h email')"`
			ColorID     string   `name:"color" help:"Event color ID"`
		} `cmd:"" help:"Create a new event"`

		QuickAdd struct {
			Text       string `arg:"" required:"" help:"Natural language event description"`
			CalendarID string `name:"calendar" short:"c" help:"Calendar ID (default: primary)"`
		} `cmd:"" name:"quickadd" help:"Create event from natural language"`

		Update struct {
			EventID     string `arg:"" required:"" help:"Event ID to update"`
			CalendarID  string `name:"calendar" short:"c" help:"Calendar ID (default: primary)"`
			Summary     string `name:"summary" short:"s" help:"New event title"`
			Description string `name:"description" short:"d" help:"New event description"`
			Location    string `name:"location" short:"l" help:"New event location"`
			Start       string `name:"start" help:"New start time (RFC3339)"`
			End         string `name:"end" help:"New end time (RFC3339)"`
			ColorID     string `name:"color" help:"New event color ID"`

			Reminders        []string `name:"reminder" short:"r" help:"Replace the event's reminders (repeatable; e.g., '15m popup', '1h email')"`
			ClearReminders   bool     `name:"clear-reminders" help:"Remove all reminders, including the calendar's defaults"`
			DefaultReminders bool     `name:"default-reminders" help:"Go back to the calendar's default reminders"`
		} `cmd:"" help:"Update an event"`

		Delete struct {
			EventID    string `arg:"" required:"" help:"Event ID to delete"`
			CalendarID string `name:"calendar" short:"c" help:"Calendar ID (default: primary)"`
			Force      bool   `name:"force" short:"f" help:"Skip confirmation"`
		} `cmd:"" help:"Delete an event"`

		Search struct {
			Query       string   `arg:"" required:"" help:"Search query"`
			CalendarIDs []string `name:"calendar" short:"c" help:"Calendar IDs to search (can repeat)"`
			TimeMin     string   `name:"time-min" help:"Start time (RFC3339)"`
			TimeMax     string   `name:"time-max" help:"End time (RFC3339)"`
			MaxResults  int      `name:"max-results" default:"25" help:"Maximum events to return"`
		} `cmd:"" help:"Search for events across calendars"`

		Updated struct {
			CalendarID string `arg:"" optional:"" help:"Calendar ID (default: primary)"`
			UpdatedMin string `name:"updated-min" required:"" help:"Return events updated after this time (RFC3339)"`
			TimeMin    string `name:"time-min" help:"Start time (RFC3339)"`
			TimeMax    string `name:"time-max" help:"End time (RFC3339)"`
			MaxResults int    `name:"max-results" default:"25" help:"Maximum events to return"`
		} `cmd:"" help:"Find events modified since a timestamp"`

		Conflicts struct {
			CalendarID string `arg:"" optional:"" help:"Calendar ID (default: primary)"`
			TimeMin    string `name:"time-min" help:"Start time (RFC3339, default: now)"`
			TimeMax    string `name:"time-max" help:"End time (RFC3339, default: now + 30 days)"`
		} `cmd:"" help:"Detect scheduling conflicts"`

		Import struct {
			CalendarID string `arg:"" optional:"" help:"Calendar ID (default: primary)"`
			File       string `name:"file" short:"f" required:"" help:"ICS file path (- for stdin)"`
			DryRun     bool   `name:"dry-run" help:"Parse and validate without importing"`
		} `cmd:"" help:"Import events from ICS file"`
	} `cmd:"" help:"Google Calendar event operations"`

	Keep struct {
		List struct {
			Filter string `name:"filter" help:"AIP-160 filter on create_time, update_time, trash_time, trashed (default: non-trashed notes)"`
			Limit  int    `name:"limit" default:"100" help:"Max notes (0 = no limit)"`
		} `cmd:"" help:"List notes"`

		Get struct {
			NoteID string `arg:"" required:"" name:"note-id" help:"Note ID (or notes/<id>)"`
		} `cmd:"" help:"Show a note's text or checklist items"`

		Create struct {
			Title     string   `name:"title" short:"t" help:"Note title"`
			Text      string   `name:"text" help:"Note text (- to read from stdin)"`
			Checklist []string `name:"checklist" sep:"none" help:"Checklist item (repeat for each item)"`
		} `cmd:"" help:"Create a text note or checklist"`

		Delete struct {
			NoteID string `arg:"" required:"" name:"note-id" help:"Note ID (or notes/<id>)"`
			Force  bool   `name:"force" short:"f" help:"Confirm permanent deletion"`
		} `cmd:"" help:"Permanently delete a note"`
	} `cmd:"" help:"Google Keep notes (Workspace service account + domain-wide delegation only)"`
}

func main() {
	var cli CLI
	ctx := kong.Parse(&cli,
		kong.Name("gwcli"),
		kong.Description("Command-line Gmail client"),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{
			Compact: true,
		}),
		kong.Vars{"version": version},
	)

	out := newOutputWriter(cli.JSON, cli.NoColor, cli.Verbose)

	switch ctx.Command() {
	case "configure":
		if err := runConfigure(cli.Config); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(3)
		}

	case "version":
		fmt.Printf("gwcli %s\n", version)

	case "auth token-info":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runAuthTokenInfo(cmdCtx, conn, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesList(cmdCtx, conn, cli.Messages.List.Label, cli.Messages.List.Limit, cli.Messages.List.UnreadOnly, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages read <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesRead(cmdCtx, conn, cli.Messages.Read.MessageID, cli.Messages.Read.Raw, cli.Messages.Read.HeadersOnly, cli.Messages.Read.RawHTML, cli.Messages.Read.PreferPlain, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages search <query>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesSearch(cmdCtx, conn, cli.Messages.Search.Query, cli.Messages.Search.Limit, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages send":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesSend(cmdCtx, conn, cli.Messages.Send.To, cli.Messages.Send.Cc, cli.Messages.Send.Bcc,
			cli.Messages.Send.Subject, cli.Messages.Send.Body, cli.Messages.Send.Attach,
			cli.Messages.Send.HTML, cli.Messages.Send.ThreadID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages draft":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesDraft(cmdCtx, conn, cli.Messages.Draft.To, cli.Messages.Draft.Cc, cli.Messages.Draft.Bcc,
			cli.Messages.Draft.Subject, cli.Messages.Draft.Body, cli.Messages.Draft.Attach,
			cli.Messages.Draft.HTML, cli.Messages.Draft.ThreadID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages delete", "messages delete <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesDelete(cmdCtx, conn, cli.Messages.Delete.MessageID, cli.Messages.Delete.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages mark-read", "messages mark-read <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesMarkRead(cmdCtx, conn, cli.Messages.MarkRead.MessageID, cli.Messages.MarkRead.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages mark-unread", "messages mark-unread <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesMarkUnread(cmdCtx, conn, cli.Messages.MarkUnread.MessageID, cli.Messages.MarkUnread.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "messages move", "messages move <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runMessagesMove(cmdCtx, conn, cli.Messages.Move.MessageID, cli.Messages.Move.To, cli.Messages.Move.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsList(cmdCtx, conn, cli.Labels.List.System, cli.Labels.List.UserOnly, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels create <name>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsCreate(cmdCtx, conn, cli.Labels.Create.Name, cli.Labels.Create.MessageListVisibility, cli.Labels.Create.LabelListVisibility, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels update <label-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsUpdate(cmdCtx, conn, cli.Labels.Update.LabelID, cli.Labels.Update.Name, cli.Labels.Update.MessageListVisibility, cli.Labels.Update.LabelListVisibility, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels delete <label-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsDelete(cmdCtx, conn, cli.Labels.Delete.LabelID, cli.Labels.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels apply <label-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsApply(cmdCtx, conn, cli.Labels.Apply.LabelID, cli.Labels.Apply.MessageID, cli.Labels.Apply.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "labels remove <label-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runLabelsRemove(cmdCtx, conn, cli.Labels.Remove.LabelID, cli.Labels.Remove.MessageID, cli.Labels.Remove.Stdin, cli.Verbose, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "attachments list <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runAttachmentsList(cmdCtx, conn, cli.Attachments.List.MessageID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "attachments download <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runAttachmentsDownload(cmdCtx, conn, cli.Attachments.Download.MessageID,
			cli.Attachments.Download.Index, cli.Attachments.Download.Filename,
			cli.Attachments.Download.OutputDir, cli.Attachments.Download.Output, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "artifacts list <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runArtifactsList(cmdCtx, conn, cli.Artifacts.List.MessageID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "artifacts download <message-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}

		if err := runArtifactsDownload(cmdCtx, conn, cli.Artifacts.Download.MessageID,
			cli.Artifacts.Download.Index, cli.Artifacts.Download.Filename,
			cli.Artifacts.Download.OutputDir, cli.Artifacts.Download.Output, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive get <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveGet(cmdCtx, conn, cli.Drive.Get.Ref, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive export <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveExport(cmdCtx, conn, cli.Drive.Export.Ref,
			cli.Drive.Export.ExportFormat, cli.Drive.Export.OutputDir,
			cli.Drive.Export.Output, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveList(cmdCtx, conn, cli.Drive.List.Query,
			cli.Drive.List.Folder, cli.Drive.List.Limit, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive search <term>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveSearch(cmdCtx, conn, cli.Drive.Search.Term,
			cli.Drive.Search.Limit, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive upload <path>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveUpload(cmdCtx, conn, cli.Drive.Upload.Paths,
			cli.Drive.Upload.Folder, cli.Drive.Upload.Name,
			cli.Drive.Upload.Convert, cli.Drive.Upload.Upsert,
			cli.Drive.Upload.As,
			driveWriteGuard{Revision: cli.Drive.Upload.IfRevision, MD5: cli.Drive.Upload.IfMD5},
			out); err != nil {
			out.writeError(err)
			os.Exit(driveExitCode(err))
		}

	case "drive update <file> <path>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveUpdate(cmdCtx, conn, cli.Drive.Update.Ref,
			cli.Drive.Update.Path, cli.Drive.Update.Name,
			driveWriteGuard{Revision: cli.Drive.Update.IfRevision, MD5: cli.Drive.Update.IfMD5},
			out); err != nil {
			out.writeError(err)
			os.Exit(driveExitCode(err))
		}

	case "drive mkdir <name>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveMkdir(cmdCtx, conn, cli.Drive.Mkdir.Name,
			cli.Drive.Mkdir.Folder, cli.Drive.Mkdir.NoDedupe, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive mv <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveMove(cmdCtx, conn, cli.Drive.Mv.Ref,
			cli.Drive.Mv.Folder, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive rename <file> <name>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveRename(cmdCtx, conn, cli.Drive.Rename.Ref,
			cli.Drive.Rename.Name, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive cp <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveCopy(cmdCtx, conn, cli.Drive.Cp.Ref,
			cli.Drive.Cp.Name, cli.Drive.Cp.Folder, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive rm <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveRm(cmdCtx, conn, cli.Drive.Rm.Ref,
			cli.Drive.Rm.Permanent, cli.Drive.Rm.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive share <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		principal := cli.Drive.Share.Email
		if cli.Drive.Share.Type == "domain" {
			principal = cli.Drive.Share.Domain
		}
		if err := runDriveShare(cmdCtx, conn, cli.Drive.Share.Ref,
			cli.Drive.Share.Type, cli.Drive.Share.Role, principal,
			cli.Drive.Share.Message, cli.Drive.Share.Notify, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive link <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveLink(cmdCtx, conn, cli.Drive.Link.Ref,
			cli.Drive.Link.Role, cli.Drive.Link.NoAnyone, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive permissions <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDrivePermissions(cmdCtx, conn, cli.Drive.Permissions.Ref, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive to-md <doc>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveToMd(cmdCtx, conn, cli.Drive.ToMd.Ref, cli.Drive.ToMd.Folder,
			cli.Drive.ToMd.Upsert, cli.Drive.ToMd.TrashOriginal, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive comments list <file>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveCommentsList(cmdCtx, conn, cli.Drive.Comments.List.Ref,
			cli.Drive.Comments.List.IncludeResolved,
			cli.Drive.Comments.List.IncludeDeleted, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive comments add <file>":
		content, err := readCommentContent(cli.Drive.Comments.Add.Content, os.Stdin)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveCommentsAdd(cmdCtx, conn, cli.Drive.Comments.Add.Ref, content, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive comments reply <file> <comment-id>":
		content, err := readCommentContent(cli.Drive.Comments.Reply.Content, os.Stdin)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveCommentsReply(cmdCtx, conn, cli.Drive.Comments.Reply.Ref,
			cli.Drive.Comments.Reply.CommentID, content,
			cli.Drive.Comments.Reply.Resolve, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "drive comments resolve <file> <comment-id>":
		content, err := readCommentContent(cli.Drive.Comments.Resolve.Content, os.Stdin)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runDriveCommentsReply(cmdCtx, conn, cli.Drive.Comments.Resolve.Ref,
			cli.Drive.Comments.Resolve.CommentID, content, true, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "filters list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runFiltersList(cmdCtx, conn, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "filters get <filter-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runFiltersGet(cmdCtx, conn, cli.Filters.Get.FilterID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "filters create":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runFiltersCreate(cmdCtx, conn, cli.Filters.Create, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "filters delete <filter-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runFiltersDelete(cmdCtx, conn, cli.Filters.Delete.FilterID, cli.Filters.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasklists list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsList(cmdCtx, conn, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasklists create <title>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsCreate(cmdCtx, conn, cli.Tasklists.Create.Title, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasklists delete <tasklist-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsDelete(cmdCtx, conn, cli.Tasklists.Delete.TasklistID, cli.Tasklists.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks lists list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsList(cmdCtx, conn, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks lists create", "tasks lists create <title>":
		cmdCtx := context.Background()
		title := cli.Tasks.Lists.Create.TitleFlag
		if pos := cli.Tasks.Lists.Create.Title; pos != "" {
			if title != "" && title != pos {
				out.writeError(fmt.Errorf("task list title given twice (%q and --title %q)", pos, title))
				os.Exit(2)
			}
			title = pos
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsCreate(cmdCtx, conn, title, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks lists delete <tasklist-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasklistsDelete(cmdCtx, conn, cli.Tasks.Lists.Delete.TasklistID, cli.Tasks.Lists.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks list", "tasks list <tasklist-id>":
		cmdCtx := context.Background()
		listID, err := resolveTasklistArg(cli.Tasks.List.TasklistID, cli.Tasks.List.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := tasksListOptions{
			tasklistID:    listID,
			showCompleted: cli.Tasks.List.ShowCompleted,
			due:           cli.Tasks.List.Due,
			dueMin:        cli.Tasks.List.DueMin,
			dueMax:        cli.Tasks.List.DueMax,
			limit:         cli.Tasks.List.Limit,
		}
		if err := runTasksList(cmdCtx, conn, opts, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks create", "tasks create <tasklist-id>":
		cmdCtx := context.Background()
		listID, err := resolveTasklistArg(cli.Tasks.Create.TasklistID, cli.Tasks.Create.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := taskCreateOptions{
			title:  cli.Tasks.Create.Title,
			notes:  cli.Tasks.Create.Notes,
			due:    cli.Tasks.Create.Due,
			parent: cli.Tasks.Create.Parent,
		}
		if err := runTasksCreate(cmdCtx, conn, listID, opts, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks get <task-id>":
		cmdCtx := context.Background()
		listID, taskID, err := resolveTaskRef(cli.Tasks.Get.Args, cli.Tasks.Get.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasksRead(cmdCtx, conn, listID, taskID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks update <task-id>":
		cmdCtx := context.Background()
		listID, taskID, err := resolveTaskRef(cli.Tasks.Update.Args, cli.Tasks.Update.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := taskUpdateOptions{
			title:      cli.Tasks.Update.Title,
			notes:      cli.Tasks.Update.Notes,
			due:        cli.Tasks.Update.Due,
			status:     cli.Tasks.Update.Status,
			clearNotes: cli.Tasks.Update.ClearNotes,
			clearDue:   cli.Tasks.Update.ClearDue,
		}
		if err := runTasksUpdate(cmdCtx, conn, listID, taskID, opts, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks complete <task-id>":
		cmdCtx := context.Background()
		listID, taskID, err := resolveTaskRef(cli.Tasks.Complete.Args, cli.Tasks.Complete.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasksComplete(cmdCtx, conn, listID, taskID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "tasks delete <task-id>":
		cmdCtx := context.Background()
		listID, taskID, err := resolveTaskRef(cli.Tasks.Delete.Args, cli.Tasks.Delete.ListID)
		if err != nil {
			out.writeError(err)
			os.Exit(2)
		}
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runTasksDelete(cmdCtx, conn, listID, taskID, cli.Tasks.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	// Calendar commands
	case "calendars list":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runCalendarsList(cmdCtx, conn, cli.Calendars.List.MinAccessRole, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	// Event commands
	case "events list", "events list <calendar-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsList(cmdCtx, conn, cli.Events.List.CalendarID,
			cli.Events.List.TimeMin, cli.Events.List.TimeMax, cli.Events.List.Query,
			cli.Events.List.MaxResults, cli.Events.List.SingleEvents, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events read <event-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsRead(cmdCtx, conn, cli.Events.Read.CalendarID,
			cli.Events.Read.EventID, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events create", "events create <calendar-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := createEventOptions{
			summary:     cli.Events.Create.Summary,
			description: cli.Events.Create.Description,
			location:    cli.Events.Create.Location,
			start:       cli.Events.Create.Start,
			end:         cli.Events.Create.End,
			allDay:      cli.Events.Create.AllDay,
			attendees:   cli.Events.Create.Attendees,
			reminders:   cli.Events.Create.Reminders,
			colorID:     cli.Events.Create.ColorID,
		}
		if err := runEventsCreate(cmdCtx, conn, cli.Events.Create.CalendarID, opts, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events quickadd <text>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsQuickAdd(cmdCtx, conn, cli.Events.QuickAdd.CalendarID,
			cli.Events.QuickAdd.Text, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events update <event-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := updateEventOptions{
			summary:          cli.Events.Update.Summary,
			description:      cli.Events.Update.Description,
			location:         cli.Events.Update.Location,
			start:            cli.Events.Update.Start,
			end:              cli.Events.Update.End,
			colorID:          cli.Events.Update.ColorID,
			reminders:        cli.Events.Update.Reminders,
			clearReminders:   cli.Events.Update.ClearReminders,
			defaultReminders: cli.Events.Update.DefaultReminders,
		}
		if err := runEventsUpdate(cmdCtx, conn, cli.Events.Update.CalendarID,
			cli.Events.Update.EventID, opts, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events delete <event-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsDelete(cmdCtx, conn, cli.Events.Delete.CalendarID,
			cli.Events.Delete.EventID, cli.Events.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events search <query>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsSearch(cmdCtx, conn, cli.Events.Search.CalendarIDs,
			cli.Events.Search.Query, cli.Events.Search.TimeMin, cli.Events.Search.TimeMax,
			cli.Events.Search.MaxResults, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events updated", "events updated <calendar-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsUpdated(cmdCtx, conn, cli.Events.Updated.CalendarID,
			cli.Events.Updated.UpdatedMin, cli.Events.Updated.TimeMin, cli.Events.Updated.TimeMax,
			cli.Events.Updated.MaxResults, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events conflicts", "events conflicts <calendar-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runEventsConflicts(cmdCtx, conn, cli.Events.Conflicts.CalendarID,
			cli.Events.Conflicts.TimeMin, cli.Events.Conflicts.TimeMax, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "events import", "events import <calendar-id>":
		cmdCtx := context.Background()
		conn, err := getConnection(cli.Config, cli.User, cli.Verbose)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		var reader io.Reader
		if cli.Events.Import.File == "-" {
			reader = os.Stdin
		} else {
			f, err := os.Open(cli.Events.Import.File)
			if err != nil {
				out.writeError(fmt.Errorf("failed to open file: %w", err))
				os.Exit(2)
			}
			defer f.Close()
			reader = f
		}
		if err := runEventsImport(cmdCtx, conn, cli.Events.Import.CalendarID,
			reader, cli.Events.Import.DryRun, out); err != nil {
			out.writeError(err)
			os.Exit(2)
		}

	case "keep list":
		client, err := getKeepClient(cli.Config, cli.User, true)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runKeepList(context.Background(), client, cli.Keep.List.Filter,
			cli.Keep.List.Limit, out); err != nil {
			out.writeError(err)
			os.Exit(keepExitCode(err))
		}

	case "keep get <note-id>":
		client, err := getKeepClient(cli.Config, cli.User, true)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runKeepGet(context.Background(), client, cli.Keep.Get.NoteID, out); err != nil {
			out.writeError(err)
			os.Exit(keepExitCode(err))
		}

	case "keep create":
		client, err := getKeepClient(cli.Config, cli.User, false)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		opts := keepCreateOptions{
			title:     cli.Keep.Create.Title,
			text:      cli.Keep.Create.Text,
			checklist: cli.Keep.Create.Checklist,
		}
		if err := runKeepCreate(context.Background(), client, opts, os.Stdin, out); err != nil {
			out.writeError(err)
			os.Exit(keepExitCode(err))
		}

	case "keep delete <note-id>":
		client, err := getKeepClient(cli.Config, cli.User, false)
		if err != nil {
			out.writeError(err)
			os.Exit(3)
		}
		if err := runKeepDelete(context.Background(), client, cli.Keep.Delete.NoteID,
			cli.Keep.Delete.Force, out); err != nil {
			out.writeError(err)
			os.Exit(keepExitCode(err))
		}

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", ctx.Command())
		os.Exit(1)
	}
}
