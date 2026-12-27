package main

import (
	"context"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	gwcli "github.com/wesnick/gwcli/pkg/gwcli"
	"github.com/wesnick/gwcli/pkg/gwcli/gcal"
	"google.golang.org/api/calendar/v3"
)

// createEventOptions holds the options for creating an event.
type createEventOptions struct {
	summary     string
	description string
	location    string
	start       string
	end         string
	allDay      bool
	attendees   []string
	reminders   []string
	colorID     string
}

// eventOutput represents an event for JSON output.
type eventOutput struct {
	ID            string           `json:"id"`
	CalendarID    string           `json:"calendarId,omitempty"`
	Summary       string           `json:"summary"`
	Description   string           `json:"description,omitempty"`
	Location      string           `json:"location,omitempty"`
	Start         string           `json:"start,omitempty"`
	End           string           `json:"end,omitempty"`
	StartDate     string           `json:"startDate,omitempty"`
	EndDate       string           `json:"endDate,omitempty"`
	AllDay        bool             `json:"allDay,omitempty"`
	Status        string           `json:"status,omitempty"`
	HTMLLink      string           `json:"htmlLink,omitempty"`
	Attendees     []attendeeOutput `json:"attendees,omitempty"`
	Organizer     *organizerOutput `json:"organizer,omitempty"`
	Reminders     *remindersOutput `json:"reminders,omitempty"`
	RecurringID   string           `json:"recurringEventId,omitempty"`
	Recurrence    []string         `json:"recurrence,omitempty"`
	ConferenceURL string           `json:"conferenceUrl,omitempty"`
	Created       string           `json:"created,omitempty"`
	Updated       string           `json:"updated,omitempty"`
}

type attendeeOutput struct {
	Email          string `json:"email"`
	DisplayName    string `json:"displayName,omitempty"`
	ResponseStatus string `json:"responseStatus,omitempty"`
	Self           bool   `json:"self,omitempty"`
	Organizer      bool   `json:"organizer,omitempty"`
}

type organizerOutput struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName,omitempty"`
	Self        bool   `json:"self,omitempty"`
}

type remindersOutput struct {
	UseDefault bool             `json:"useDefault"`
	Overrides  []reminderOutput `json:"overrides,omitempty"`
}

type reminderOutput struct {
	Method  string `json:"method"`
	Minutes int64  `json:"minutes"`
}

// runEventsList lists events in a calendar.
func runEventsList(ctx context.Context, conn *gwcli.CmdG, calendarID, timeMin, timeMax, query string, maxResults int, singleEvents bool, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	out.writeVerbose("Fetching events from calendar %s...", calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	call := svc.Events.List(calendarID).Context(ctx)

	if maxResults > 0 {
		call = call.MaxResults(int64(maxResults))
	}

	// Default to single events (expanded recurring events)
	call = call.SingleEvents(singleEvents)

	if timeMin != "" {
		call = call.TimeMin(timeMin)
	} else {
		// Default to now
		call = call.TimeMin(time.Now().Format(time.RFC3339))
	}

	if timeMax != "" {
		call = call.TimeMax(timeMax)
	}

	if query != "" {
		call = call.Q(query)
	}

	// Order by start time when using single events
	if singleEvents {
		call = call.OrderBy("startTime")
	}

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to list events: %w", err)
	}

	if out.json {
		output := make([]eventOutput, len(resp.Items))
		for i, ev := range resp.Items {
			output[i] = eventOutputFromEvent(ev, calendarID)
		}
		return out.writeJSON(output)
	}

	if len(resp.Items) == 0 {
		return out.WriteEmptyList("No upcoming events found.")
	}

	headers := []string{"DATE", "TIME", "SUMMARY", "ID"}
	rows := make([][]string, len(resp.Items))
	for i, ev := range resp.Items {
		date, timeStr := formatEventTime(ev)
		rows[i] = []string{
			date,
			timeStr,
			truncateString(ev.Summary, 40),
			ev.Id,
		}
	}
	return out.writeTable(headers, rows)
}

// eventOutputFromEvent converts a calendar.Event to eventOutput.
func eventOutputFromEvent(ev *calendar.Event, calendarID string) eventOutput {
	out := eventOutput{
		ID:          ev.Id,
		CalendarID:  calendarID,
		Summary:     ev.Summary,
		Description: ev.Description,
		Location:    ev.Location,
		Status:      ev.Status,
		HTMLLink:    ev.HtmlLink,
		RecurringID: ev.RecurringEventId,
		Recurrence:  ev.Recurrence,
		Created:     ev.Created,
		Updated:     ev.Updated,
	}

	// Handle start/end times
	if ev.Start != nil {
		if ev.Start.DateTime != "" {
			out.Start = ev.Start.DateTime
		} else if ev.Start.Date != "" {
			out.StartDate = ev.Start.Date
			out.AllDay = true
		}
	}
	if ev.End != nil {
		if ev.End.DateTime != "" {
			out.End = ev.End.DateTime
		} else if ev.End.Date != "" {
			out.EndDate = ev.End.Date
		}
	}

	// Attendees
	if len(ev.Attendees) > 0 {
		out.Attendees = make([]attendeeOutput, len(ev.Attendees))
		for i, a := range ev.Attendees {
			out.Attendees[i] = attendeeOutput{
				Email:          a.Email,
				DisplayName:    a.DisplayName,
				ResponseStatus: a.ResponseStatus,
				Self:           a.Self,
				Organizer:      a.Organizer,
			}
		}
	}

	// Organizer
	if ev.Organizer != nil {
		out.Organizer = &organizerOutput{
			Email:       ev.Organizer.Email,
			DisplayName: ev.Organizer.DisplayName,
			Self:        ev.Organizer.Self,
		}
	}

	// Reminders
	if ev.Reminders != nil {
		out.Reminders = &remindersOutput{
			UseDefault: ev.Reminders.UseDefault,
		}
		if len(ev.Reminders.Overrides) > 0 {
			out.Reminders.Overrides = make([]reminderOutput, len(ev.Reminders.Overrides))
			for i, r := range ev.Reminders.Overrides {
				out.Reminders.Overrides[i] = reminderOutput{
					Method:  r.Method,
					Minutes: r.Minutes,
				}
			}
		}
	}

	// Conference data
	if ev.ConferenceData != nil && len(ev.ConferenceData.EntryPoints) > 0 {
		for _, ep := range ev.ConferenceData.EntryPoints {
			if ep.EntryPointType == "video" {
				out.ConferenceURL = ep.Uri
				break
			}
		}
	}

	return out
}

// runEventsRead gets details of a single event.
func runEventsRead(ctx context.Context, conn *gwcli.CmdG, calendarID, eventID string, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return fmt.Errorf("event ID is required")
	}

	out.writeVerbose("Fetching event %s from calendar %s...", eventID, calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	ev, err := svc.Events.Get(calendarID, eventID).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to get event: %w", err)
	}

	if out.json {
		return out.writeJSON(eventOutputFromEvent(ev, calendarID))
	}

	// Text output with details
	out.writeMessage(fmt.Sprintf("Summary: %s", ev.Summary))

	date, timeStr := formatEventTime(ev)
	if timeStr == "all-day" {
		out.writeMessage(fmt.Sprintf("Date: %s (all day)", date))
	} else {
		out.writeMessage(fmt.Sprintf("When: %s %s", date, timeStr))
	}

	if ev.Location != "" {
		out.writeMessage(fmt.Sprintf("Location: %s", ev.Location))
	}

	if ev.Description != "" {
		out.writeMessage(fmt.Sprintf("Description: %s", ev.Description))
	}

	if len(ev.Attendees) > 0 {
		out.writeMessage("Attendees:")
		for _, a := range ev.Attendees {
			name := a.Email
			if a.DisplayName != "" {
				name = a.DisplayName
			}
			out.writeMessage(fmt.Sprintf("  - %s (%s)", name, a.ResponseStatus))
		}
	}

	if ev.HtmlLink != "" {
		out.writeMessage(fmt.Sprintf("Link: %s", ev.HtmlLink))
	}

	out.writeMessage(fmt.Sprintf("ID: %s", ev.Id))

	return nil
}

// formatEventTime extracts date and time strings for display.
func formatEventTime(ev *calendar.Event) (date, timeStr string) {
	if ev.Start == nil {
		return "", ""
	}

	if ev.Start.DateTime != "" {
		t, err := time.Parse(time.RFC3339, ev.Start.DateTime)
		if err == nil {
			date = t.Format("2006-01-02")
			timeStr = t.Format("15:04")
		} else {
			date = ev.Start.DateTime[:10]
			if len(ev.Start.DateTime) > 11 {
				timeStr = ev.Start.DateTime[11:16]
			}
		}
	} else if ev.Start.Date != "" {
		date = ev.Start.Date
		timeStr = "all-day"
	}

	return date, timeStr
}

// runEventsCreate creates a new calendar event.
func runEventsCreate(ctx context.Context, conn *gwcli.CmdG, calendarID string, opts createEventOptions, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	if opts.summary == "" {
		return fmt.Errorf("summary is required")
	}
	if opts.start == "" {
		return fmt.Errorf("start time is required")
	}

	out.writeVerbose("Creating event in calendar %s...", calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	event := &calendar.Event{
		Summary:     opts.summary,
		Description: opts.description,
		Location:    opts.location,
	}

	// Handle start and end times
	if opts.allDay {
		event.Start = &calendar.EventDateTime{Date: opts.start}
		if opts.end == "" {
			// For all-day events, default end to the next day
			startDate, err := time.Parse("2006-01-02", opts.start)
			if err == nil {
				event.End = &calendar.EventDateTime{Date: startDate.AddDate(0, 0, 1).Format("2006-01-02")}
			} else {
				event.End = &calendar.EventDateTime{Date: opts.start}
			}
		} else {
			event.End = &calendar.EventDateTime{Date: opts.end}
		}
	} else {
		event.Start = &calendar.EventDateTime{DateTime: opts.start}
		if opts.end == "" {
			// Default to 1 hour duration
			startTime, err := time.Parse(time.RFC3339, opts.start)
			if err == nil {
				event.End = &calendar.EventDateTime{DateTime: startTime.Add(time.Hour).Format(time.RFC3339)}
			} else {
				event.End = &calendar.EventDateTime{DateTime: opts.start}
			}
		} else {
			event.End = &calendar.EventDateTime{DateTime: opts.end}
		}
	}

	// Handle attendees
	if len(opts.attendees) > 0 {
		attendees := make([]*calendar.EventAttendee, len(opts.attendees))
		for i, email := range opts.attendees {
			attendees[i] = &calendar.EventAttendee{Email: email}
		}
		event.Attendees = attendees
	}

	// Handle reminders
	if len(opts.reminders) > 0 {
		overrides, err := parseReminders(opts.reminders)
		if err != nil {
			return fmt.Errorf("failed to parse reminders: %w", err)
		}
		event.Reminders = reminderOverrides(overrides)
	}

	// Handle color
	if opts.colorID != "" {
		event.ColorId = opts.colorID
	}

	createdEvent, err := svc.Events.Insert(calendarID, event).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to create event: %w", err)
	}

	if out.json {
		return out.writeJSON(eventOutputFromEvent(createdEvent, calendarID))
	}

	// Text output
	out.writeMessage(fmt.Sprintf("Created event: %s", createdEvent.Summary))
	date, timeStr := formatEventTime(createdEvent)
	if timeStr == "all-day" {
		out.writeMessage(fmt.Sprintf("Date: %s (all day)", date))
	} else {
		out.writeMessage(fmt.Sprintf("When: %s %s", date, timeStr))
	}
	if createdEvent.HtmlLink != "" {
		out.writeMessage(fmt.Sprintf("Link: %s", createdEvent.HtmlLink))
	}
	out.writeMessage(fmt.Sprintf("ID: %s", createdEvent.Id))

	return nil
}

// runEventsQuickAdd creates an event using natural language text.
func runEventsQuickAdd(ctx context.Context, conn *gwcli.CmdG, calendarID, text string, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	if text == "" {
		return fmt.Errorf("text is required")
	}

	out.writeVerbose("Quick adding event to calendar %s: %q", calendarID, text)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	createdEvent, err := svc.Events.QuickAdd(calendarID, text).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to quick add event: %w", err)
	}

	if out.json {
		return out.writeJSON(eventOutputFromEvent(createdEvent, calendarID))
	}

	// Text output
	out.writeMessage(fmt.Sprintf("Created event: %s", createdEvent.Summary))
	date, timeStr := formatEventTime(createdEvent)
	if timeStr == "all-day" {
		out.writeMessage(fmt.Sprintf("Date: %s (all day)", date))
	} else {
		out.writeMessage(fmt.Sprintf("When: %s %s", date, timeStr))
	}
	if createdEvent.HtmlLink != "" {
		out.writeMessage(fmt.Sprintf("Link: %s", createdEvent.HtmlLink))
	}
	out.writeMessage(fmt.Sprintf("ID: %s", createdEvent.Id))

	return nil
}

// reminderOverrides builds a reminders block that uses exactly the given
// overrides; an empty set means no reminders at all. Both fields are sent
// explicitly: the client library omits zero values, and the API rejects
// overrides with a 400 unless useDefault is false.
func reminderOverrides(overrides []*calendar.EventReminder) *calendar.EventReminders {
	return &calendar.EventReminders{
		UseDefault:      false,
		Overrides:       overrides,
		ForceSendFields: []string{"UseDefault", "Overrides"},
	}
}

// remindersPatch returns the reminders block to patch, or nil to leave the event's
// reminders alone.
func (o updateEventOptions) remindersPatch() (*calendar.EventReminders, error) {
	modes := 0
	for _, set := range []bool{len(o.reminders) > 0, o.clearReminders, o.defaultReminders} {
		if set {
			modes++
		}
	}
	if modes > 1 {
		return nil, fmt.Errorf("--reminder, --clear-reminders and --default-reminders are mutually exclusive")
	}

	switch {
	case len(o.reminders) > 0:
		overrides, err := parseReminders(o.reminders)
		if err != nil {
			return nil, fmt.Errorf("failed to parse reminders: %w", err)
		}
		return reminderOverrides(overrides), nil
	case o.clearReminders:
		return reminderOverrides([]*calendar.EventReminder{}), nil
	case o.defaultReminders:
		// A patch merges objects, so overrides already on the event must be
		// nulled or they would be sent alongside useDefault:true.
		return &calendar.EventReminders{UseDefault: true, NullFields: []string{"Overrides"}}, nil
	}
	return nil, nil
}

// parseReminders parses a list of reminder specifications.
func parseReminders(specs []string) ([]*calendar.EventReminder, error) {
	if len(specs) == 0 {
		return nil, nil
	}
	if len(specs) > maxReminderOverrides {
		return nil, fmt.Errorf("at most %d reminders are allowed per event, got %d", maxReminderOverrides, len(specs))
	}

	reminders := make([]*calendar.EventReminder, len(specs))
	for i, spec := range specs {
		minutes, method, err := parseReminderSpec(spec)
		if err != nil {
			return nil, fmt.Errorf("invalid reminder %q: %w", spec, err)
		}
		// Force Minutes so a "0" (at event start) reminder is not omitted.
		reminders[i] = &calendar.EventReminder{
			Method:          method,
			Minutes:         minutes,
			ForceSendFields: []string{"Minutes"},
		}
	}
	return reminders, nil
}

// Calendar API limits for reminder overrides.
const (
	maxReminderMinutes   = 40320 // 4 weeks
	maxReminderOverrides = 5
)

// parseReminderSpec parses a single reminder specification like "15m popup" or "1h email".
func parseReminderSpec(spec string) (minutes int64, method string, err error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return 0, "", fmt.Errorf("empty reminder specification")
	}

	parts := strings.Fields(spec)
	if len(parts) == 0 {
		return 0, "", fmt.Errorf("empty reminder specification")
	}
	if len(parts) > 2 {
		return 0, "", fmt.Errorf("expected '<duration> [popup|email]'; pass multiple reminders as separate --reminder flags")
	}

	// Parse duration
	minutes, err = parseDurationToMinutes(parts[0])
	if err != nil {
		return 0, "", err
	}
	if minutes < 0 || minutes > maxReminderMinutes {
		return 0, "", fmt.Errorf("reminder must be between 0 and %d minutes (4 weeks) before the event", maxReminderMinutes)
	}

	// Parse method (default to popup)
	method = "popup"
	if len(parts) > 1 {
		m := strings.ToLower(parts[1])
		if m == "email" || m == "popup" {
			method = m
		} else {
			return 0, "", fmt.Errorf("invalid reminder method %q (must be 'email' or 'popup')", parts[1])
		}
	}

	return minutes, method, nil
}

// parseDurationToMinutes parses duration strings like "15", "15m", "1h", "2d", "1w" to minutes.
func parseDurationToMinutes(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, fmt.Errorf("empty duration")
	}

	// Check for suffix
	last := s[len(s)-1]
	var multiplier int64 = 1
	var numStr string

	switch last {
	case 'm':
		numStr = s[:len(s)-1]
		multiplier = 1
	case 'h':
		numStr = s[:len(s)-1]
		multiplier = 60
	case 'd':
		numStr = s[:len(s)-1]
		multiplier = 60 * 24
	case 'w':
		numStr = s[:len(s)-1]
		multiplier = 60 * 24 * 7
	default:
		// If no suffix, assume minutes
		if last >= '0' && last <= '9' {
			numStr = s
			multiplier = 1
		} else {
			return 0, fmt.Errorf("invalid duration suffix %q", string(last))
		}
	}

	num, err := strconv.ParseInt(numStr, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration number %q: %w", numStr, err)
	}
	if num > math.MaxInt64/multiplier || num < math.MinInt64/multiplier {
		return 0, fmt.Errorf("duration %q is too large", s)
	}

	return num * multiplier, nil
}

// importResult represents the result of an import operation.
type importResult struct {
	Imported   int      `json:"imported"`
	Skipped    int      `json:"skipped"`
	Failed     int      `json:"failed"`
	FailedUIDs []string `json:"failedUids,omitempty"`
}

// runEventsImport imports events from ICS format.
func runEventsImport(ctx context.Context, conn *gwcli.CmdG, calendarID string, r io.Reader, dryRun bool, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	out.writeVerbose("Parsing ICS data...")

	// Parse ICS
	events, err := gcal.ParseICS(r)
	if err != nil {
		return fmt.Errorf("failed to parse ICS: %w", err)
	}

	if len(events) == 0 {
		return out.WriteEmptyList("No events found in ICS data.")
	}

	out.writeVerbose("Found %d events to import", len(events))

	if dryRun {
		if out.json {
			return out.writeJSON(importResult{Imported: len(events)})
		}
		out.writeMessage(fmt.Sprintf("Dry run: would import %d events", len(events)))
		return nil
	}

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	result := importResult{}

	for _, ev := range events {
		// Use import API if event has iCalUID
		if ev.ICalUID != "" {
			_, err := svc.Events.Import(calendarID, ev.Event).Context(ctx).Do()
			if err != nil {
				// Check for duplicate (409 Conflict)
				if strings.Contains(err.Error(), "409") {
					result.Skipped++
					out.writeVerbose("Skipped duplicate: %s", ev.ICalUID)
					continue
				}
				result.Failed++
				result.FailedUIDs = append(result.FailedUIDs, ev.ICalUID)
				out.writeVerbose("Failed to import %s: %v", ev.ICalUID, err)
				continue
			}
			result.Imported++
			out.writeVerbose("Imported: %s", ev.Event.Summary)
		} else {
			// Fall back to insert for events without UID
			_, err := svc.Events.Insert(calendarID, ev.Event).Context(ctx).Do()
			if err != nil {
				result.Failed++
				out.writeVerbose("Failed to insert event: %v", err)
				continue
			}
			result.Imported++
		}
	}

	if out.json {
		return out.writeJSON(result)
	}

	out.writeMessage(fmt.Sprintf("Import complete: %d imported, %d skipped, %d failed",
		result.Imported, result.Skipped, result.Failed))
	return nil
}

// updateEventOptions holds options for updating an event.
type updateEventOptions struct {
	summary     string
	description string
	location    string
	start       string
	end         string
	colorID     string

	reminders        []string // replaces the event's whole override set
	clearReminders   bool     // no reminders at all, calendar defaults included
	defaultReminders bool     // back to the calendar's defaults
}

// runEventsUpdate updates an existing event via PATCH.
func runEventsUpdate(ctx context.Context, conn *gwcli.CmdG, calendarID, eventID string, opts updateEventOptions, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return fmt.Errorf("event ID is required")
	}

	out.writeVerbose("Updating event %s in calendar %s...", eventID, calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	// Build patch object with only specified fields
	event := &calendar.Event{}
	hasChanges := false

	if opts.summary != "" {
		event.Summary = opts.summary
		hasChanges = true
	}
	if opts.description != "" {
		event.Description = opts.description
		hasChanges = true
	}
	if opts.location != "" {
		event.Location = opts.location
		hasChanges = true
	}
	if opts.start != "" {
		event.Start = &calendar.EventDateTime{DateTime: opts.start}
		hasChanges = true
	}
	if opts.end != "" {
		event.End = &calendar.EventDateTime{DateTime: opts.end}
		hasChanges = true
	}
	if opts.colorID != "" {
		event.ColorId = opts.colorID
		hasChanges = true
	}

	reminders, err := opts.remindersPatch()
	if err != nil {
		return err
	}
	if reminders != nil {
		event.Reminders = reminders
		hasChanges = true
	}

	if !hasChanges {
		return fmt.Errorf("no changes specified")
	}

	updated, err := svc.Events.Patch(calendarID, eventID, event).Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("failed to update event: %w", err)
	}

	if out.json {
		return out.writeJSON(eventOutputFromEvent(updated, calendarID))
	}

	out.writeMessage(fmt.Sprintf("Updated event %q (ID: %s)", updated.Summary, updated.Id))
	return nil
}

// runEventsDelete deletes an event.
func runEventsDelete(ctx context.Context, conn *gwcli.CmdG, calendarID, eventID string, force bool, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}
	if eventID == "" {
		return fmt.Errorf("event ID is required")
	}

	out.writeVerbose("Deleting event %s from calendar %s...", eventID, calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	if err := svc.Events.Delete(calendarID, eventID).Context(ctx).Do(); err != nil {
		return fmt.Errorf("failed to delete event: %w", err)
	}

	if out.json {
		return out.writeJSON(map[string]string{"deleted": eventID})
	}

	out.writeMessage(fmt.Sprintf("Deleted event %s", eventID))
	return nil
}

// runEventsSearch searches for events across calendars.
func runEventsSearch(ctx context.Context, conn *gwcli.CmdG, calendarIDs []string, query, timeMin, timeMax string, maxResults int, out *outputWriter) error {
	if query == "" {
		return fmt.Errorf("search query is required")
	}
	if len(calendarIDs) == 0 {
		calendarIDs = []string{"primary"}
	}

	out.writeVerbose("Searching for %q across %d calendars...", query, len(calendarIDs))

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	var allEvents []eventOutput

	for _, calID := range calendarIDs {
		call := svc.Events.List(calID).Context(ctx).
			Q(query).
			SingleEvents(true).
			OrderBy("startTime")

		if maxResults > 0 {
			call = call.MaxResults(int64(maxResults))
		}
		if timeMin != "" {
			call = call.TimeMin(timeMin)
		}
		if timeMax != "" {
			call = call.TimeMax(timeMax)
		}

		resp, err := call.Do()
		if err != nil {
			out.writeVerbose("Warning: failed to search calendar %s: %v", calID, err)
			continue
		}

		for _, ev := range resp.Items {
			allEvents = append(allEvents, eventOutputFromEvent(ev, calID))
		}
	}

	if out.json {
		return out.writeJSON(allEvents)
	}

	if len(allEvents) == 0 {
		return out.WriteEmptyList("No matching events found.")
	}

	headers := []string{"DATE", "TIME", "SUMMARY", "CALENDAR", "ID"}
	rows := make([][]string, len(allEvents))
	for i, ev := range allEvents {
		date := ""
		timeStr := ""
		if ev.Start != "" {
			t, err := time.Parse(time.RFC3339, ev.Start)
			if err == nil {
				date = t.Format("2006-01-02")
				timeStr = t.Format("15:04")
			}
		} else if ev.StartDate != "" {
			date = ev.StartDate
			timeStr = "all-day"
		}
		rows[i] = []string{
			date,
			timeStr,
			truncateString(ev.Summary, 35),
			truncateString(ev.CalendarID, 20),
			ev.ID,
		}
	}
	return out.writeTable(headers, rows)
}

// runEventsUpdated finds events modified since a specific time.
func runEventsUpdated(ctx context.Context, conn *gwcli.CmdG, calendarID, updatedMin, timeMin, timeMax string, maxResults int, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}
	if updatedMin == "" {
		return fmt.Errorf("updated-min timestamp is required")
	}

	out.writeVerbose("Fetching events updated since %s from calendar %s...", updatedMin, calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	call := svc.Events.List(calendarID).Context(ctx).
		UpdatedMin(updatedMin).
		SingleEvents(true).
		OrderBy("updated")

	if maxResults > 0 {
		call = call.MaxResults(int64(maxResults))
	}
	if timeMin != "" {
		call = call.TimeMin(timeMin)
	}
	if timeMax != "" {
		call = call.TimeMax(timeMax)
	}

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to list updated events: %w", err)
	}

	if out.json {
		output := make([]eventOutput, len(resp.Items))
		for i, ev := range resp.Items {
			output[i] = eventOutputFromEvent(ev, calendarID)
		}
		return out.writeJSON(output)
	}

	if len(resp.Items) == 0 {
		return out.WriteEmptyList(fmt.Sprintf("No events updated since %s", updatedMin))
	}

	headers := []string{"UPDATED", "SUMMARY", "STATUS", "ID"}
	rows := make([][]string, len(resp.Items))
	for i, ev := range resp.Items {
		updated := ""
		if ev.Updated != "" {
			t, err := time.Parse(time.RFC3339, ev.Updated)
			if err == nil {
				updated = t.Format("2006-01-02 15:04")
			} else {
				updated = ev.Updated[:16]
			}
		}
		rows[i] = []string{
			updated,
			truncateString(ev.Summary, 40),
			ev.Status,
			ev.Id,
		}
	}
	return out.writeTable(headers, rows)
}

// conflictOutput represents a scheduling conflict.
type conflictOutput struct {
	Event1 eventOutput `json:"event1"`
	Event2 eventOutput `json:"event2"`
}

// runEventsConflicts detects scheduling conflicts (overlapping events).
func runEventsConflicts(ctx context.Context, conn *gwcli.CmdG, calendarID, timeMin, timeMax string, out *outputWriter) error {
	if calendarID == "" {
		calendarID = "primary"
	}

	out.writeVerbose("Checking for conflicts in calendar %s...", calendarID)

	svc := conn.CalendarService()
	if svc == nil {
		return fmt.Errorf("calendar service not initialized")
	}

	call := svc.Events.List(calendarID).Context(ctx).
		SingleEvents(true).
		OrderBy("startTime")

	// Default to 30 days if no range specified
	if timeMin == "" {
		timeMin = time.Now().Format(time.RFC3339)
	}
	call = call.TimeMin(timeMin)

	if timeMax == "" {
		timeMax = time.Now().AddDate(0, 0, 30).Format(time.RFC3339)
	}
	call = call.TimeMax(timeMax)

	resp, err := call.Do()
	if err != nil {
		return fmt.Errorf("failed to list events: %w", err)
	}

	// Find overlapping events
	conflicts := findConflicts(resp.Items, calendarID)

	if out.json {
		return out.writeJSON(conflicts)
	}

	if len(conflicts) == 0 {
		return out.WriteEmptyList("No scheduling conflicts found.")
	}

	out.writeMessage(fmt.Sprintf("Found %d conflicts:\n", len(conflicts)))
	for i, c := range conflicts {
		out.writeMessage(fmt.Sprintf("Conflict %d:", i+1))
		out.writeMessage(fmt.Sprintf("  Event 1: %s (%s)", c.Event1.Summary, c.Event1.Start))
		out.writeMessage(fmt.Sprintf("  Event 2: %s (%s)", c.Event2.Summary, c.Event2.Start))
		out.writeMessage("")
	}
	return nil
}

// findConflicts detects overlapping events.
func findConflicts(events []*calendar.Event, calendarID string) []conflictOutput {
	var conflicts []conflictOutput

	for i := 0; i < len(events); i++ {
		ev1 := events[i]
		start1, end1 := parseEventTimes(ev1)
		if start1.IsZero() || end1.IsZero() {
			continue
		}

		for j := i + 1; j < len(events); j++ {
			ev2 := events[j]
			start2, end2 := parseEventTimes(ev2)
			if start2.IsZero() || end2.IsZero() {
				continue
			}

			// Events are sorted by start time, so if ev2 starts after ev1 ends, no more conflicts for ev1
			if start2.After(end1) || start2.Equal(end1) {
				break
			}

			// Check overlap: ev1 overlaps ev2 if start1 < end2 && start2 < end1
			if start1.Before(end2) && start2.Before(end1) {
				conflicts = append(conflicts, conflictOutput{
					Event1: eventOutputFromEvent(ev1, calendarID),
					Event2: eventOutputFromEvent(ev2, calendarID),
				})
			}
		}
	}

	return conflicts
}

// parseEventTimes extracts start and end times from an event.
func parseEventTimes(ev *calendar.Event) (start, end time.Time) {
	if ev.Start == nil || ev.End == nil {
		return
	}

	if ev.Start.DateTime != "" {
		start, _ = time.Parse(time.RFC3339, ev.Start.DateTime)
	}
	if ev.End.DateTime != "" {
		end, _ = time.Parse(time.RFC3339, ev.End.DateTime)
	}

	return start, end
}
