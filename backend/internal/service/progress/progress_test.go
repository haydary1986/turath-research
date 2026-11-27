package progress

import (
	"slices"
	"testing"
	"time"
)

var today = time.Date(2026, 11, 27, 0, 0, 0, 0, time.UTC)

func pct(n int) *int { return &n }

func TestNormalize(t *testing.T) {
	in := Normalize(Input{Stage: " drafting ", Note: " كتبت الفصل الأول ", JournalName: "ignored"}, today)
	if in.Stage != StageDrafting || in.Note != "كتبت الفصل الأول" || in.HappenedOn != "2026-11-27" || in.JournalName != "" {
		t.Fatalf("normalize = %+v", in)
	}
	pub := Normalize(Input{Stage: StagePublished, Percent: pct(40), JournalName: "J"}, today)
	if pub.Percent == nil || *pub.Percent != 100 || pub.JournalName != "J" {
		t.Fatalf("published must be 100%% and keep the journal: %+v", pub)
	}
}

func TestValidate(t *testing.T) {
	ok := Normalize(Input{Stage: StageSubmitted, JournalName: "Energy and Buildings", Percent: pct(80), HappenedOn: "2026-11-20"}, today)
	if errs := Validate(ok, today); len(errs) != 0 {
		t.Fatalf("valid update rejected: %v", errs)
	}
	cases := map[string]Input{
		"stage:invalid":            {Stage: "dreaming", HappenedOn: "2026-11-01"},
		"percent:invalid":          {Stage: StageDrafting, Percent: pct(140), HappenedOn: "2026-11-01"},
		"journal_name:required":    {Stage: StageUnderReview, HappenedOn: "2026-11-01"},
		"happened_on:in_future":    {Stage: StageDrafting, HappenedOn: "2026-12-30"},
		"happened_on:invalid_date": {Stage: StageDrafting, HappenedOn: "27/11/2026"},
	}
	for want, in := range cases {
		if errs := Validate(in, today); !slices.Contains(errs, want) {
			t.Errorf("want %s, got %v", want, errs)
		}
	}
}

func TestStagesAndReminders(t *testing.T) {
	if !NeedsJournal(StageSubmitted) || !NeedsJournal(StagePublished) || NeedsJournal(StageInternalReview) {
		t.Fatal("journal required from submission on")
	}
	past, future := today.AddDate(0, 0, -1), today.AddDate(0, 1, 0)
	if !Overdue(StageDrafting, &past, today) || Overdue(StagePublished, &past, today) || Overdue(StageDrafting, &future, today) || Overdue(StageDrafting, nil, today) {
		t.Fatal("overdue rule wrong")
	}
	if !Stale(StageDrafting, today.AddDate(0, 0, -StaleAfterDays), today) || Stale(StageDrafting, today.AddDate(0, 0, -10), today) || Stale(StagePublished, today.AddDate(-1, 0, 0), today) {
		t.Fatal("stale rule wrong")
	}
	sent := today.AddDate(0, 0, -5)
	old := today.AddDate(0, 0, -RemindEveryDays)
	if DueAgain(&sent, today) || !DueAgain(&old, today) || !DueAgain(nil, today) {
		t.Fatal("reminder repetition rule wrong")
	}
}
