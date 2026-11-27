package handler

import (
	"context"
	"log/slog"
	"time"

	"github.com/haydary1986/turath-research/backend/internal/middleware"
	"github.com/haydary1986/turath-research/backend/internal/service/portal"
	"github.com/haydary1986/turath-research/backend/internal/service/progress"
)

const progressReminderInterval = 24 * time.Hour

// RunProgressReminders checks once a day for research that passed its expected completion
// date unpublished (researcher and scientific affairs are told) or was not updated for
// progress.StaleAfterDays (the researcher is reminded). Each reminder repeats at most every
// progress.RemindEveryDays.
func (h *PortalHandler) RunProgressReminders(ctx context.Context) {
	if h == nil || h.db == nil {
		return
	}
	// A first pass shortly after start, then daily.
	timer := time.NewTimer(5 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			h.sendProgressReminders(ctx)
			timer.Reset(progressReminderInterval)
		}
	}
}

func (h *PortalHandler) sendProgressReminders(ctx context.Context) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	rows, err := h.db.Query(ctx, progressPlanSelect)
	if err != nil {
		slog.Error("progress reminders: query failed", "error", err)
		return
	}
	today := progressToday()
	var plans []progressPlan
	for rows.Next() {
		p, err := scanProgressPlan(rows, &middleware.UserClaims{}, today)
		if err != nil {
			rows.Close()
			slog.Error("progress reminders: scan failed", "error", err)
			return
		}
		plans = append(plans, p)
	}
	rows.Close()

	for _, p := range plans {
		link := "/portal/research-progress/" + p.ID
		label := requestLabelFor(p)
		if p.Overdue && h.reminderDue(ctx, p.ID, "overdue") {
			h.notifyUser(ctx, p.ApplicantID, "تجاوز بحثك تاريخ الإنجاز المتوقع في الخطة",
				"Your research passed its expected completion date",
				"حدّث حالة البحث أو راجع الشؤون العلمية.\nالبحث: "+label, "warning", link)
			h.notifyRole(ctx, portal.RoleScientificAffairs, nil, "بحث من الخطة تجاوز تاريخ إنجازه",
				"A planned research is overdue", "الباحث: "+p.ApplicantName+"\nالبحث: "+label, link)
			h.markReminder(ctx, p.ID, "overdue")
		}
		if p.Stale && h.reminderDue(ctx, p.ID, "stale") {
			h.notifyUser(ctx, p.ApplicantID, "حدّث حالة بحثك", "Please update your research status",
				"لم تُحدَّث حالة البحث منذ أكثر من شهرين.\nالبحث: "+label, "info", link)
			h.markReminder(ctx, p.ID, "stale")
		}
	}
}

func (h *PortalHandler) reminderDue(ctx context.Context, planID, kind string) bool {
	var sent *time.Time
	err := h.db.QueryRow(ctx, `SELECT sent_at FROM research_progress_reminders WHERE request_id = $1 AND kind = $2`,
		planID, kind).Scan(&sent)
	if err != nil && !isNoRows(err) {
		slog.Error("progress reminders: lookup failed", "error", err)
		return false
	}
	return progress.DueAgain(sent, time.Now())
}

func (h *PortalHandler) markReminder(ctx context.Context, planID, kind string) {
	if _, err := h.db.Exec(ctx, `
		INSERT INTO research_progress_reminders (request_id, kind) VALUES ($1, $2)
		ON CONFLICT (request_id, kind) DO UPDATE SET sent_at = NOW()`, planID, kind); err != nil {
		slog.Error("progress reminders: record failed", "error", err)
	}
}
