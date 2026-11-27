package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/haydary1986/turath-research/backend/internal/model"
)

// fileGroups maps the file manager's filter to the stored roles.
var fileGroups = map[string][]string{
	"requests":      {"research_form", "journal_form", "committee_approval", "published_paper", "signed_form", "other"},
	"agreements":    {RoleAgreement},
	"progress":      {RoleProgress},
	"announcements": {RoleAnnouncement},
	"forms":         {"form_template"},
	"letterhead":    {"template_background", "template_signature"},
	"site":          {RoleDirectorPhoto},
}

type managedFile struct {
	ID           string    `json:"id"`
	OriginalName string    `json:"original_name"`
	MimeType     string    `json:"mime_type"`
	Size         int64     `json:"size_bytes"`
	OriginalSize *int64    `json:"original_size_bytes"`
	Role         string    `json:"role"`
	UploadedBy   *string   `json:"uploaded_by"`
	CreatedAt    time.Time `json:"created_at"`
	// What the file belongs to.
	LinkType  string  `json:"link_type"`
	LinkLabel *string `json:"link_label"`
	LinkOwner *string `json:"link_owner"`
	LinkID    *string `json:"link_id"`
}

type fileManagerList struct {
	Items      []managedFile `json:"items"`
	Total      int           `json:"total"`
	TotalBytes int64         `json:"total_bytes"`
	SavedBytes int64         `json:"saved_bytes"`
}

// fileLinkSelect resolves each file to the record it belongs to.
const fileLinkSelect = `
	FROM portal_files f
	LEFT JOIN users up ON up.id = f.uploaded_by
	LEFT JOIN portal_requests rq ON rq.id = f.request_id
	LEFT JOIN users ra ON ra.id = rq.applicant_id
	LEFT JOIN local_agreements ag ON ag.file_id = f.id
	LEFT JOIN research_progress_updates pu ON pu.file_id = f.id
	LEFT JOIN portal_requests pr ON pr.id = pu.request_id
	LEFT JOIN users pa ON pa.id = pr.applicant_id
	LEFT JOIN announcements an ON an.attachment_id = f.id
	LEFT JOIN form_templates ft ON ft.file_id = f.id
	LEFT JOIN document_templates dt ON dt.background_file_id = f.id OR dt.signature_file_id = f.id`

const fileLinkColumns = `
	f.id, f.original_name, f.mime_type, f.size_bytes, f.original_size_bytes, f.role,
	COALESCE(NULLIF(up.name_ar, ''), up.email), f.created_at,
	CASE
		WHEN rq.id IS NOT NULL THEN 'request'
		WHEN ag.id IS NOT NULL THEN 'agreement'
		WHEN pu.id IS NOT NULL THEN 'progress'
		WHEN an.id IS NOT NULL THEN 'announcement'
		WHEN ft.kind IS NOT NULL THEN 'form_template'
		WHEN dt.id IS NOT NULL THEN 'letter_template'
		WHEN f.role = '` + RoleDirectorPhoto + `' THEN 'site'
		ELSE 'unlinked'
	END,
	COALESCE(rq.request_no || ' — ' || COALESCE(NULLIF(rq.title_ar, ''), rq.title_en),
	         ag.partner_name_ar || ' — ' || ag.title_ar,
	         pr.request_no || ' — ' || COALESCE(NULLIF(pr.title_ar, ''), pr.title_en),
	         an.title, ft.kind, dt.name),
	COALESCE(NULLIF(ra.name_ar, ''), ra.email, NULLIF(pa.name_ar, ''), pa.email),
	COALESCE(rq.id, ag.id, pr.id, an.id)::text`

// ListFiles is the file manager: every stored file, what it belongs to and who uploaded it.
// Query: q (file name, record, owner), group (see fileGroups), page, limit.
func (h *PortalHandler) ListFiles(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	conds := []string{"TRUE"}
	args := []any{}
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", "$"+strconv.Itoa(len(args))))
	}
	if group := q.Get("group"); group != "" {
		roles, ok := fileGroups[group]
		if !ok {
			validationError(w, []string{"group:invalid"})
			return
		}
		add("f.role = ANY(?)", roles)
	}
	if text := strings.TrimSpace(q.Get("q")); text != "" {
		add(`(f.original_name ILIKE ? OR rq.request_no ILIKE ? OR pr.request_no ILIKE ? OR ra.name_ar ILIKE ?
			OR pa.name_ar ILIKE ? OR ag.partner_name_ar ILIKE ? OR an.title ILIKE ? OR up.name_ar ILIKE ?)`,
			"%"+likeEscaper.Replace(text)+"%")
	}
	page := clampInt(q.Get("page"), 1, 1, 100000)
	limit := clampInt(q.Get("limit"), 50, 1, 200)
	where := " WHERE " + strings.Join(conds, " AND ")

	ctx, cancel := portalContext(r)
	defer cancel()
	out := fileManagerList{Items: []managedFile{}}
	// One file can match several template rows; count each file once.
	if err := h.db.QueryRow(ctx, `SELECT COUNT(*), COALESCE(SUM(size_bytes), 0),
		COALESCE(SUM(GREATEST(COALESCE(original_size_bytes, size_bytes) - size_bytes, 0)), 0)
		FROM (SELECT DISTINCT f.id, f.size_bytes, f.original_size_bytes`+fileLinkSelect+where+`) x`,
		args...).Scan(&out.Total, &out.TotalBytes, &out.SavedBytes); err != nil {
		serverError(w, "Failed to count files", err)
		return
	}
	args = append(args, limit, (page-1)*limit)
	rows, err := h.db.Query(ctx, `SELECT DISTINCT ON (f.created_at, f.id) `+fileLinkColumns+fileLinkSelect+where+
		` ORDER BY f.created_at DESC, f.id LIMIT $`+strconv.Itoa(len(args)-1)+` OFFSET $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		serverError(w, "Failed to load files", err)
		return
	}
	defer rows.Close()
	for rows.Next() {
		var f managedFile
		if err := rows.Scan(&f.ID, &f.OriginalName, &f.MimeType, &f.Size, &f.OriginalSize, &f.Role, &f.UploadedBy,
			&f.CreatedAt, &f.LinkType, &f.LinkLabel, &f.LinkOwner, &f.LinkID); err != nil {
			serverError(w, "Failed to read files", err)
			return
		}
		out.Items = append(out.Items, f)
	}
	if err := rows.Err(); err != nil {
		serverError(w, "Failed to read files", err)
		return
	}
	model.RespondJSON(w, http.StatusOK, out)
}
