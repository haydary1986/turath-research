package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/haydary1986/turath-research/backend/internal/middleware"
	"github.com/haydary1986/turath-research/backend/internal/model"
	"github.com/haydary1986/turath-research/backend/internal/service/portal"
	"github.com/haydary1986/turath-research/backend/internal/service/progress"
)

// RoleProgress marks a document attached to a research progress update.
const RoleProgress = "progress"

// progressPlan is an approved research plan with where its research stands.
type progressPlan struct {
	ID                 string     `json:"id"`
	RequestNo          *string    `json:"request_no"`
	TitleAr            *string    `json:"title_ar"`
	TitleEn            *string    `json:"title_en"`
	ApplicantID        string     `json:"applicant_id"`
	ApplicantName      string     `json:"applicant_name"`
	CollegeName        *string    `json:"college_name"`
	ApprovedAt         *time.Time `json:"approved_at"`
	ExpectedCompletion *time.Time `json:"expected_completion"`
	Stage              *string    `json:"stage"`
	Percent            *int       `json:"percent"`
	JournalName        *string    `json:"journal_name"`
	LastUpdate         *time.Time `json:"last_update"`
	Overdue            bool       `json:"overdue"`
	Stale              bool       `json:"stale"`
	CanUpdate          bool       `json:"can_update"`
}

// progressPlanSelect reads approved plans with their latest update (none yet: NULL stage).
const progressPlanSelect = `
	SELECT r.id, r.request_no, r.title_ar, r.title_en, r.applicant_id, COALESCE(NULLIF(u.name_ar, ''), u.email), c.name_ar,
	       r.decided_at, CASE WHEN r.details->>'expected_completion' ~ '^\d{4}-\d{2}-\d{2}$'
	                          THEN (r.details->>'expected_completion')::date END,
	       p.stage, p.percent, p.journal_name, p.created_at
	FROM portal_requests r
	JOIN users u ON u.id = r.applicant_id
	LEFT JOIN colleges c ON c.id = r.college_id
	LEFT JOIN LATERAL (
		SELECT stage, percent, journal_name, created_at FROM research_progress_updates
		WHERE request_id = r.id ORDER BY created_at DESC LIMIT 1
	) p ON TRUE
	WHERE r.kind = 'research_plan' AND r.status = 'approved'`

func scanProgressPlan(row agreementScanner, user *middleware.UserClaims, today time.Time) (progressPlan, error) {
	var p progressPlan
	err := row.Scan(&p.ID, &p.RequestNo, &p.TitleAr, &p.TitleEn, &p.ApplicantID, &p.ApplicantName, &p.CollegeName,
		&p.ApprovedAt, &p.ExpectedCompletion, &p.Stage, &p.Percent, &p.JournalName, &p.LastUpdate)
	if err != nil {
		return p, err
	}
	stage := ""
	if p.Stage != nil {
		stage = *p.Stage
	}
	p.Overdue = progress.Overdue(stage, p.ExpectedCompletion, today)
	last := time.Time{}
	switch {
	case p.LastUpdate != nil:
		last = *p.LastUpdate
	case p.ApprovedAt != nil:
		last = *p.ApprovedAt
	}
	p.Stale = progress.Stale(stage, last, today)
	p.CanUpdate = mayUpdateProgress(user, p.ApplicantID)
	return p, nil
}

// mayUpdateProgress: the researcher on their own plans; admin, scientific affairs and the VP on any.
func mayUpdateProgress(user *middleware.UserClaims, applicantID string) bool {
	return user.UserID == applicantID || portal.IsStaff(user.Role)
}

func progressToday() time.Time {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// ListResearchProgress lists the approved plans the caller follows: their own, or all for staff.
func (h *PortalHandler) ListResearchProgress(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	q := r.URL.Query()
	conds := []string{}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+itoa(len(args))))
	}
	if !portal.IsStaff(user.Role) || q.Get("mine") == "true" {
		add("r.applicant_id = ?", user.UserID)
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		add("(r.title_ar ILIKE ? OR r.title_en ILIKE ? OR r.request_no ILIKE ? OR u.name_ar ILIKE ?)", "%"+likeEscaper.Replace(text)+"%")
	}
	switch stage := q.Get("stage"); {
	case stage == "":
	case stage == "none":
		conds = append(conds, "p.stage IS NULL")
	case progress.StageIndex(stage) >= 0:
		add("p.stage = ?", stage)
	default:
		validationError(w, []string{"stage:invalid"})
		return
	}
	where := ""
	if len(conds) > 0 {
		where = " AND " + strings.Join(conds, " AND ")
	}

	ctx, cancel := portalContext(r)
	defer cancel()
	rows, err := h.db.Query(ctx, progressPlanSelect+where+` ORDER BY r.decided_at DESC NULLS LAST LIMIT 500`, args...)
	if err != nil {
		serverError(w, "Failed to load research progress", err)
		return
	}
	defer rows.Close()
	today := progressToday()
	onlyOverdue := q.Get("attention") == "true"
	out := []progressPlan{}
	for rows.Next() {
		p, err := scanProgressPlan(rows, user, today)
		if err != nil {
			serverError(w, "Failed to read research progress", err)
			return
		}
		if onlyOverdue && !p.Overdue && !p.Stale {
			continue
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		serverError(w, "Failed to read research progress", err)
		return
	}
	model.RespondJSON(w, http.StatusOK, out)
}

type progressUpdate struct {
	ID          string    `json:"id"`
	Stage       string    `json:"stage"`
	Percent     *int      `json:"percent"`
	Note        *string   `json:"note"`
	JournalName *string   `json:"journal_name"`
	HappenedOn  time.Time `json:"happened_on"`
	FileID      *string   `json:"file_id"`
	FileName    *string   `json:"file_name"`
	AuthorName  *string   `json:"author_name"`
	OnBehalf    bool      `json:"on_behalf"`
	CreatedAt   time.Time `json:"created_at"`
}

type progressDetail struct {
	Plan    progressPlan     `json:"plan"`
	Updates []progressUpdate `json:"updates"`
}

// loadProgressPlan loads one approved plan the caller may follow; otherwise it writes 404.
func (h *PortalHandler) loadProgressPlan(ctx context.Context, w http.ResponseWriter, user *middleware.UserClaims, id string) (progressPlan, bool) {
	if _, ok := idOrNil(id); !ok || id == "" {
		model.RespondError(w, http.StatusNotFound, "Research not found")
		return progressPlan{}, false
	}
	p, err := scanProgressPlan(h.db.QueryRow(ctx, progressPlanSelect+` AND r.id = $1`, id), user, progressToday())
	if isNoRows(err) || (err == nil && !p.CanUpdate) {
		model.RespondError(w, http.StatusNotFound, "Research not found")
		return progressPlan{}, false
	}
	if err != nil {
		serverError(w, "Failed to load research", err)
		return progressPlan{}, false
	}
	return p, true
}

// GetResearchProgress returns one plan with its full history of updates.
func (h *PortalHandler) GetResearchProgress(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	p, ok := h.loadProgressPlan(ctx, w, user, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	h.respondProgress(ctx, w, http.StatusOK, p)
}

func (h *PortalHandler) respondProgress(ctx context.Context, w http.ResponseWriter, status int, p progressPlan) {
	rows, err := h.db.Query(ctx, `
		SELECT pu.id, pu.stage, pu.percent, pu.note, pu.journal_name, pu.happened_on, pu.file_id, f.original_name,
		       COALESCE(NULLIF(u.name_ar, ''), u.email), pu.on_behalf, pu.created_at
		FROM research_progress_updates pu
		LEFT JOIN portal_files f ON f.id = pu.file_id
		LEFT JOIN users u ON u.id = pu.updated_by
		WHERE pu.request_id = $1 ORDER BY pu.created_at DESC`, p.ID)
	if err != nil {
		serverError(w, "Failed to load research history", err)
		return
	}
	defer rows.Close()
	out := progressDetail{Plan: p, Updates: []progressUpdate{}}
	for rows.Next() {
		var u progressUpdate
		if err := rows.Scan(&u.ID, &u.Stage, &u.Percent, &u.Note, &u.JournalName, &u.HappenedOn, &u.FileID, &u.FileName,
			&u.AuthorName, &u.OnBehalf, &u.CreatedAt); err != nil {
			serverError(w, "Failed to read research history", err)
			return
		}
		out.Updates = append(out.Updates, u)
	}
	if err := rows.Err(); err != nil {
		serverError(w, "Failed to read research history", err)
		return
	}
	model.RespondJSON(w, status, out)
}

// AddResearchProgress records the stage the research reached. Staff entering it for the
// researcher is marked "on behalf" and the researcher is told.
func (h *PortalHandler) AddResearchProgress(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	var in progress.Input
	if !decodeBody(w, r, &in) {
		return
	}
	today := progressToday()
	in = progress.Normalize(in, today)
	if problems := progress.Validate(in, today); len(problems) > 0 {
		validationError(w, problems)
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	p, ok := h.loadProgressPlan(ctx, w, user, chi.URLParam(r, "id"))
	if !ok {
		return
	}
	onBehalf := user.UserID != p.ApplicantID
	if _, err := h.db.Exec(ctx, `
		INSERT INTO research_progress_updates (request_id, stage, percent, note, journal_name, happened_on, updated_by, on_behalf)
		VALUES ($1, $2, $3, NULLIF($4, ''), NULLIF($5, ''), $6::date, $7, $8)`,
		p.ID, in.Stage, in.Percent, in.Note, in.JournalName, in.HappenedOn, user.UserID, onBehalf); err != nil {
		serverError(w, "Failed to save the update", err)
		return
	}
	label := requestLabelFor(p)
	link := "/portal/research-progress/" + p.ID
	if onBehalf {
		h.notifyUser(ctx, p.ApplicantID, "حُدّثت حالة بحثك: "+stageTitlesAr[in.Stage], "Your research status was updated",
			"حدّثتها الشؤون العلمية نيابة عنك.\nالبحث: "+label, "info", link)
	}
	if in.Stage == progress.StagePublished {
		h.notifyRole(ctx, portal.RoleScientificAffairs, nil, "نُشر بحث من الخطة البحثية", "A planned research was published",
			"البحث: "+label+"\nالمجلة: "+in.JournalName, link)
	}
	fresh, ok := h.loadProgressPlan(ctx, w, user, p.ID)
	if !ok {
		return
	}
	h.respondProgress(ctx, w, http.StatusCreated, fresh)
}

func requestLabelFor(p progressPlan) string {
	title := ""
	switch {
	case p.TitleAr != nil && *p.TitleAr != "":
		title = *p.TitleAr
	case p.TitleEn != nil:
		title = *p.TitleEn
	}
	if p.RequestNo != nil {
		return *p.RequestNo + " — " + title
	}
	return title
}

var stageTitlesAr = map[string]string{
	progress.StageStarted: "بدء العمل", progress.StageDataCollection: "جمع البيانات أو التجارب",
	progress.StageDrafting: "كتابة المسودة", progress.StageInternalReview: "المراجعة الداخلية",
	progress.StageSubmitted: "أُرسل إلى مجلة", progress.StageUnderReview: "قيد التحكيم",
	progress.StageRevisions: "طُلبت تعديلات", progress.StageAccepted: "قُبل للنشر",
	progress.StagePublished: "نُشر",
}

// UploadProgressFile attaches a PDF (submission letter, acceptance letter) to an update.
func (h *PortalHandler) UploadProgressFile(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	updateID := chi.URLParam(r, "updateId")
	var planID string
	var oldFile *string
	if _, ok := idOrNil(updateID); !ok || updateID == "" ||
		h.db.QueryRow(ctx, `SELECT request_id, file_id FROM research_progress_updates WHERE id = $1`, updateID).Scan(&planID, &oldFile) != nil {
		model.RespondError(w, http.StatusNotFound, "Update not found")
		return
	}
	p, ok := h.loadProgressPlan(ctx, w, user, planID)
	if !ok {
		return
	}
	stored, ok := h.storeUpload(w, r, portal.MaxAttachmentBytes, acceptPDF)
	if !ok {
		return
	}
	var fileID string
	if err := h.db.QueryRow(ctx, `
		INSERT INTO portal_files (request_id, role, original_name, stored_name, mime_type, size_bytes, original_size_bytes, uploaded_by)
		VALUES (NULL, $1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		RoleProgress, stored.originalName, stored.storedName, stored.mimeType, stored.size, stored.originalSize, user.UserID).Scan(&fileID); err != nil {
		h.removeStored(stored.storedName)
		serverError(w, "Failed to save file", err)
		return
	}
	if _, err := h.db.Exec(ctx, `UPDATE research_progress_updates SET file_id = $2 WHERE id = $1`, updateID, fileID); err != nil {
		h.deleteStoredFile(ctx, fileID)
		serverError(w, "Failed to attach file", err)
		return
	}
	if oldFile != nil {
		h.deleteStoredFile(ctx, *oldFile)
	}
	h.respondProgress(ctx, w, http.StatusOK, p)
}

// mayReadProgressFile limits progress documents to the researcher and staff.
func (h *PortalHandler) mayReadProgressFile(ctx context.Context, w http.ResponseWriter, user *middleware.UserClaims, fileID string) bool {
	var applicantID string
	err := h.db.QueryRow(ctx, `SELECT r.applicant_id FROM research_progress_updates pu
		JOIN portal_requests r ON r.id = pu.request_id WHERE pu.file_id = $1`, fileID).Scan(&applicantID)
	if err != nil || !mayUpdateProgress(user, applicantID) {
		model.RespondError(w, http.StatusNotFound, "File not found")
		return false
	}
	return true
}
