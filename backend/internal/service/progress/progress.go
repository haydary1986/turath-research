// Package progress holds the rules of research follow-up: after a research plan is
// approved, the researcher (or staff on their behalf) records each stage the research
// reaches until it is published.
package progress

import (
	"strings"
	"time"
	"unicode/utf8"
)

// Stages in the order research usually moves through them. Moving back is allowed
// (a rejected paper goes from under review back to submitted elsewhere).
const (
	StageStarted        = "started"
	StageDataCollection = "data_collection"
	StageDrafting       = "drafting"
	StageInternalReview = "internal_review"
	StageSubmitted      = "submitted"
	StageUnderReview    = "under_review"
	StageRevisions      = "revisions"
	StageAccepted       = "accepted"
	StagePublished      = "published"
)

// Stages lists every stage in order.
var Stages = []string{
	StageStarted, StageDataCollection, StageDrafting, StageInternalReview,
	StageSubmitted, StageUnderReview, StageRevisions, StageAccepted, StagePublished,
}

// Reminder rules.
const (
	// StaleAfterDays: a research not updated for this long gets a reminder.
	StaleAfterDays = 60
	// RemindEveryDays: the same reminder is not repeated more often than this.
	RemindEveryDays = 30
)

const (
	maxNote    = 2000
	maxJournal = 300
	minYear    = 1990
)

// Input is one progress update as entered.
type Input struct {
	Stage       string `json:"stage"`
	Percent     *int   `json:"percent"`
	Note        string `json:"note"`
	JournalName string `json:"journal_name"`
	HappenedOn  string `json:"happened_on"` // YYYY-MM-DD; empty means today
}

// StageIndex is the position of a stage (-1 when unknown).
func StageIndex(stage string) int {
	for i, s := range Stages {
		if s == stage {
			return i
		}
	}
	return -1
}

// NeedsJournal reports whether the stage concerns a journal (from submission on).
func NeedsJournal(stage string) bool {
	return StageIndex(stage) >= StageIndex(StageSubmitted)
}

// Normalize trims the text, defaults the date to today and fixes the percentage of a
// published research at 100.
func Normalize(in Input, today time.Time) Input {
	out := Input{
		Stage: strings.TrimSpace(in.Stage), Note: strings.TrimSpace(in.Note),
		JournalName: strings.TrimSpace(in.JournalName), HappenedOn: strings.TrimSpace(in.HappenedOn),
		Percent: in.Percent,
	}
	if out.HappenedOn == "" {
		out.HappenedOn = today.Format("2006-01-02")
	}
	if out.Stage == StagePublished {
		full := 100
		out.Percent = &full
	}
	if !NeedsJournal(out.Stage) {
		out.JournalName = ""
	}
	return out
}

// Validate returns one "field:code" entry per problem of a normalized update.
func Validate(in Input, today time.Time) []string {
	var errs []string
	if StageIndex(in.Stage) < 0 {
		errs = append(errs, "stage:invalid")
	}
	if in.Percent != nil && (*in.Percent < 0 || *in.Percent > 100) {
		errs = append(errs, "percent:invalid")
	}
	if utf8.RuneCountInString(in.Note) > maxNote {
		errs = append(errs, "note:too_long")
	}
	switch {
	case NeedsJournal(in.Stage) && in.JournalName == "":
		errs = append(errs, "journal_name:required")
	case utf8.RuneCountInString(in.JournalName) > maxJournal:
		errs = append(errs, "journal_name:too_long")
	}
	d, err := time.Parse("2006-01-02", in.HappenedOn)
	switch {
	case err != nil || d.Year() < minYear:
		errs = append(errs, "happened_on:invalid_date")
	case d.After(today):
		errs = append(errs, "happened_on:in_future")
	}
	return errs
}

// Overdue reports whether a plan passed its expected completion date without being published.
func Overdue(stage string, expected *time.Time, today time.Time) bool {
	return stage != StagePublished && expected != nil && expected.Before(today)
}

// Stale reports whether an unpublished research has not been updated for StaleAfterDays.
// lastUpdate is the latest progress update, or the approval date when there is none.
func Stale(stage string, lastUpdate, today time.Time) bool {
	return stage != StagePublished && !lastUpdate.IsZero() && today.Sub(lastUpdate) >= StaleAfterDays*24*time.Hour
}

// DueAgain reports whether a reminder may be sent again (never sent, or long enough ago).
func DueAgain(lastSent *time.Time, now time.Time) bool {
	return lastSent == nil || now.Sub(*lastSent) >= RemindEveryDays*24*time.Hour
}
