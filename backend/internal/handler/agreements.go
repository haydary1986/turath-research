package handler

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/haydary1986/turath-research/backend/internal/middleware"
	"github.com/haydary1986/turath-research/backend/internal/model"
	"github.com/haydary1986/turath-research/backend/internal/service/activity"
	"github.com/haydary1986/turath-research/backend/internal/service/agreement"
	"github.com/haydary1986/turath-research/backend/internal/service/fs003"
)

// RoleAgreement marks the archived PDF copy of an agreement in portal_files.
const RoleAgreement = "agreement"

// agreementAccess is what the caller may do with the register.
type agreementAccess struct {
	actor    activity.Actor
	view     bool
	deanOnly string // a dean sees their college and university-wide agreements only
}

// mayManage reports whether the caller may add, edit or delete agreements of this college:
// the registrar (admin, scientific affairs) or a holder of the local agreements responsibility in scope.
func (a agreementAccess) mayManage(collegeID *string) bool {
	return activity.CanEnter(a.actor, activity.CategoryLocalAgreements, collegeID)
}

func (h *PortalHandler) agreementAccess(ctx context.Context, user *middleware.UserClaims) (agreementAccess, error) {
	actor, err := loadActor(ctx, h.db, user)
	if err != nil {
		return agreementAccess{}, err
	}
	acc := agreementAccess{actor: actor}
	holds := false
	for _, s := range actor.Scopes {
		if s.Category == activity.CategoryLocalAgreements {
			holds = true
		}
	}
	switch {
	case activity.SeesAllRecords(user.Role) || holds:
		acc.view = true
	case user.Role == middleware.RoleCollegeDean && user.CollegeID != "":
		acc.view, acc.deanOnly = true, user.CollegeID
	}
	return acc, nil
}

type agreementRow struct {
	ID              string     `json:"id"`
	PartnerNameAr   string     `json:"partner_name_ar"`
	PartnerNameEn   *string    `json:"partner_name_en"`
	PartnerKind     string     `json:"partner_kind"`
	TitleAr         string     `json:"title_ar"`
	TitleEn         *string    `json:"title_en"`
	Type            string     `json:"type"`
	Status          string     `json:"status"`
	EffectiveStatus string     `json:"effective_status"`
	ExpiringSoon    bool       `json:"expiring_soon"`
	ScopeAr         *string    `json:"scope_ar"`
	ScopeEn         *string    `json:"scope_en"`
	CollegeID       *string    `json:"college_id"`
	CollegeName     *string    `json:"college_name"`
	SignedAt        *time.Time `json:"signed_at"`
	ExpiresAt       *time.Time `json:"expires_at"`
	FileID          *string    `json:"file_id"`
	CanManage       bool       `json:"can_manage"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

const agreementSelect = `
	SELECT a.id, a.partner_name_ar, a.partner_name_en, a.partner_kind, a.title_ar, a.title_en, a.type, a.status,
	       a.scope_ar, a.scope_en, a.college_id, c.name_ar, a.signed_at, a.expires_at, a.file_id, a.updated_at
	FROM local_agreements a LEFT JOIN colleges c ON c.id = a.college_id`

type agreementScanner interface{ Scan(dest ...any) error }

func scanAgreement(row agreementScanner, acc agreementAccess, today time.Time) (agreementRow, error) {
	var a agreementRow
	err := row.Scan(&a.ID, &a.PartnerNameAr, &a.PartnerNameEn, &a.PartnerKind, &a.TitleAr, &a.TitleEn, &a.Type, &a.Status,
		&a.ScopeAr, &a.ScopeEn, &a.CollegeID, &a.CollegeName, &a.SignedAt, &a.ExpiresAt, &a.FileID, &a.UpdatedAt)
	if err != nil {
		return a, err
	}
	a.EffectiveStatus = agreement.EffectiveStatus(a.Status, a.ExpiresAt, today)
	a.ExpiringSoon = agreement.ExpiringSoon(a.Status, a.ExpiresAt, today)
	a.CanManage = acc.mayManage(a.CollegeID)
	return a, nil
}

func agreementToday() time.Time {
	now := time.Now().In(fs003.Baghdad)
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
}

// agreementFilter builds the WHERE clause of the list from the query and the caller's scope.
func agreementFilter(r *http.Request, acc agreementAccess) (string, []any, []string) {
	q := r.URL.Query()
	conds := []string{"TRUE"}
	var args []any
	var problems []string
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+itoa(len(args))))
	}
	if acc.deanOnly != "" {
		add("(a.college_id IS NULL OR a.college_id = ?)", acc.deanOnly)
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		add("(a.title_ar ILIKE ? OR a.title_en ILIKE ? OR a.partner_name_ar ILIKE ? OR a.partner_name_en ILIKE ?)",
			"%"+likeEscaper.Replace(text)+"%")
	}
	if t := q.Get("type"); t != "" {
		if !slices.Contains(agreement.Types, t) {
			problems = append(problems, "type:invalid")
		} else {
			add("a.type = ?", t)
		}
	}
	switch s := q.Get("status"); s {
	case "":
	case agreement.StatusActive:
		conds = append(conds, "a.status = 'active' AND (a.expires_at IS NULL OR a.expires_at >= CURRENT_DATE)")
	case agreement.StatusExpired:
		conds = append(conds, "(a.status = 'expired' OR (a.status = 'active' AND a.expires_at < CURRENT_DATE))")
	case agreement.StatusNegotiation:
		conds = append(conds, "a.status = 'negotiation'")
	case "expiring":
		conds = append(conds, "a.status = 'active' AND a.expires_at BETWEEN CURRENT_DATE AND CURRENT_DATE + "+itoa(agreement.ExpiringDays))
	default:
		problems = append(problems, "status:invalid")
	}
	if c := q.Get("college_id"); c != "" {
		if c == "university" {
			conds = append(conds, "a.college_id IS NULL")
		} else if id, ok := idOrNil(c); !ok || id == nil {
			problems = append(problems, "college_id:invalid")
		} else {
			add("a.college_id = ?", *id)
		}
	}
	return strings.Join(conds, " AND "), args, problems
}

type agreementSummary struct {
	Total       int `json:"total"`
	Active      int `json:"active"`
	Twinning    int `json:"twinning"`
	Expiring    int `json:"expiring"`
	Negotiation int `json:"negotiation"`
}

type agreementList struct {
	Items     []agreementRow   `json:"items"`
	Summary   agreementSummary `json:"summary"`
	CanCreate bool             `json:"can_create"`
}

// ListAgreements returns the register, filtered, with its summary counters.
func (h *PortalHandler) ListAgreements(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	acc, err := h.agreementAccess(ctx, user)
	if err != nil {
		serverError(w, "Failed to load permissions", err)
		return
	}
	if !acc.view {
		model.RespondError(w, http.StatusForbidden, "agreements_forbidden")
		return
	}
	where, args, problems := agreementFilter(r, acc)
	if len(problems) > 0 {
		validationError(w, problems)
		return
	}
	rows, err := h.db.Query(ctx, agreementSelect+` WHERE `+where+` ORDER BY a.signed_at DESC NULLS FIRST, a.created_at DESC LIMIT 500`, args...)
	if err != nil {
		serverError(w, "Failed to load agreements", err)
		return
	}
	defer rows.Close()
	today := agreementToday()
	// A holder scoped to one college can still add agreements for that college.
	canCreate := activity.IsRegistrar(user.Role) || holdsCategory(acc.actor, activity.CategoryLocalAgreements)
	out := agreementList{Items: []agreementRow{}, CanCreate: canCreate}
	for rows.Next() {
		a, err := scanAgreement(rows, acc, today)
		if err != nil {
			serverError(w, "Failed to read agreements", err)
			return
		}
		out.Items = append(out.Items, a)
		out.Summary.Total++
		switch {
		case a.EffectiveStatus == agreement.StatusActive:
			out.Summary.Active++
		case a.EffectiveStatus == agreement.StatusNegotiation:
			out.Summary.Negotiation++
		}
		if a.Type == agreement.TypeTwinning {
			out.Summary.Twinning++
		}
		if a.ExpiringSoon {
			out.Summary.Expiring++
		}
	}
	if err := rows.Err(); err != nil {
		serverError(w, "Failed to read agreements", err)
		return
	}
	model.RespondJSON(w, http.StatusOK, out)
}

func holdsCategory(a activity.Actor, category string) bool {
	for _, s := range a.Scopes {
		if s.Category == category {
			return true
		}
	}
	return false
}

// agreementInput decodes, normalizes and validates the body; on failure it writes the response.
func agreementInput(w http.ResponseWriter, r *http.Request) (agreement.Input, *string, bool) {
	var in agreement.Input
	if !decodeBody(w, r, &in) {
		return in, nil, false
	}
	in = agreement.Normalize(in)
	problems := agreement.Validate(in)
	college, ok := idOrNil(in.CollegeID)
	if !ok {
		problems = append(problems, "college_id:invalid")
	}
	if len(problems) > 0 {
		validationError(w, problems)
		return in, nil, false
	}
	return in, college, true
}

// CreateAgreement adds an agreement to the register.
func (h *PortalHandler) CreateAgreement(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	in, college, ok := agreementInput(w, r)
	if !ok {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	acc, err := h.agreementAccess(ctx, user)
	if err != nil {
		serverError(w, "Failed to load permissions", err)
		return
	}
	if !acc.mayManage(college) {
		model.RespondError(w, http.StatusForbidden, "agreements_forbidden")
		return
	}
	var id string
	err = h.db.QueryRow(ctx, `
		INSERT INTO local_agreements (partner_name_ar, partner_name_en, partner_kind, title_ar, title_en, type, status,
			scope_ar, scope_en, college_id, signed_at, expires_at, created_by, updated_by)
		VALUES ($1, NULLIF($2, ''), $3, $4, NULLIF($5, ''), $6, $7, NULLIF($8, ''), NULLIF($9, ''), $10,
			NULLIF($11, '')::date, NULLIF($12, '')::date, $13, $13)
		RETURNING id`,
		in.PartnerNameAr, in.PartnerNameEn, in.PartnerKind, in.TitleAr, in.TitleEn, in.Type, in.Status,
		in.ScopeAr, in.ScopeEn, college, in.SignedAt, in.ExpiresAt, user.UserID).Scan(&id)
	if h.writeAgreementError(w, err) {
		return
	}
	h.respondAgreement(ctx, w, http.StatusCreated, id, acc)
}

// UpdateAgreement edits an agreement the caller manages (and may keep managing after the edit).
func (h *PortalHandler) UpdateAgreement(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	in, college, ok := agreementInput(w, r)
	if !ok {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	acc, current, found := h.loadManagedAgreement(ctx, w, user, chi.URLParam(r, "id"))
	if !found {
		return
	}
	if !acc.mayManage(college) {
		model.RespondError(w, http.StatusForbidden, "agreements_forbidden")
		return
	}
	_, err := h.db.Exec(ctx, `
		UPDATE local_agreements SET partner_name_ar = $2, partner_name_en = NULLIF($3, ''), partner_kind = $4,
			title_ar = $5, title_en = NULLIF($6, ''), type = $7, status = $8, scope_ar = NULLIF($9, ''),
			scope_en = NULLIF($10, ''), college_id = $11, signed_at = NULLIF($12, '')::date,
			expires_at = NULLIF($13, '')::date, updated_by = $14, updated_at = NOW()
		WHERE id = $1`,
		current.ID, in.PartnerNameAr, in.PartnerNameEn, in.PartnerKind, in.TitleAr, in.TitleEn, in.Type, in.Status,
		in.ScopeAr, in.ScopeEn, college, in.SignedAt, in.ExpiresAt, user.UserID)
	if h.writeAgreementError(w, err) {
		return
	}
	h.respondAgreement(ctx, w, http.StatusOK, current.ID, acc)
}

// DeleteAgreement removes an agreement (and its archived copy) from the register.
func (h *PortalHandler) DeleteAgreement(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	_, current, found := h.loadManagedAgreement(ctx, w, user, chi.URLParam(r, "id"))
	if !found {
		return
	}
	if _, err := h.db.Exec(ctx, `DELETE FROM local_agreements WHERE id = $1`, current.ID); err != nil {
		serverError(w, "Failed to delete agreement", err)
		return
	}
	if current.FileID != nil {
		h.deleteStoredFile(ctx, *current.FileID)
	}
	model.RespondJSON(w, http.StatusOK, map[string]string{"deleted": current.ID})
}

// loadManagedAgreement loads one agreement the caller may manage; otherwise it writes 404/403.
func (h *PortalHandler) loadManagedAgreement(ctx context.Context, w http.ResponseWriter, user *middleware.UserClaims, id string) (agreementAccess, agreementRow, bool) {
	acc, err := h.agreementAccess(ctx, user)
	if err != nil {
		serverError(w, "Failed to load permissions", err)
		return acc, agreementRow{}, false
	}
	if _, ok := idOrNil(id); !ok || id == "" {
		model.RespondError(w, http.StatusNotFound, "Agreement not found")
		return acc, agreementRow{}, false
	}
	a, err := scanAgreement(h.db.QueryRow(ctx, agreementSelect+` WHERE a.id = $1`, id), acc, agreementToday())
	if isNoRows(err) || (err == nil && !acc.view) {
		model.RespondError(w, http.StatusNotFound, "Agreement not found")
		return acc, agreementRow{}, false
	}
	if err != nil {
		serverError(w, "Failed to load agreement", err)
		return acc, agreementRow{}, false
	}
	if !a.CanManage {
		model.RespondError(w, http.StatusForbidden, "agreements_forbidden")
		return acc, agreementRow{}, false
	}
	return acc, a, true
}

func (h *PortalHandler) respondAgreement(ctx context.Context, w http.ResponseWriter, status int, id string, acc agreementAccess) {
	a, err := scanAgreement(h.db.QueryRow(ctx, agreementSelect+` WHERE a.id = $1`, id), acc, agreementToday())
	if err != nil {
		serverError(w, "Failed to load agreement", err)
		return
	}
	model.RespondJSON(w, status, a)
}

func (h *PortalHandler) writeAgreementError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case isForeignKeyViolation(err):
		model.RespondError(w, http.StatusBadRequest, "invalid_college_or_department")
	default:
		serverError(w, "Failed to save agreement", err)
	}
	return true
}
