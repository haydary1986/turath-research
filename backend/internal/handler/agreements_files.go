package handler

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/haydary1986/turath-research/backend/internal/model"
	"github.com/haydary1986/turath-research/backend/internal/service/portal"
)

// UploadAgreementFile stores the signed copy of an agreement (PDF only), replacing the previous one.
func (h *PortalHandler) UploadAgreementFile(w http.ResponseWriter, r *http.Request) {
	user := authedUser(w, r)
	if user == nil {
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	acc, current, found := h.loadManagedAgreement(ctx, w, user, chi.URLParam(r, "id"))
	if !found {
		return
	}
	stored, ok := h.storeUpload(w, r, portal.MaxAttachmentBytes, acceptPDF)
	if !ok {
		return
	}
	var fileID string
	err := h.db.QueryRow(ctx, `
		INSERT INTO portal_files (request_id, role, original_name, stored_name, mime_type, size_bytes, original_size_bytes, uploaded_by)
		VALUES (NULL, $1, $2, $3, $4, $5, $6, $7) RETURNING id`,
		RoleAgreement, stored.originalName, stored.storedName, stored.mimeType, stored.size, stored.originalSize, user.UserID).Scan(&fileID)
	if err != nil {
		h.removeStored(stored.storedName)
		serverError(w, "Failed to save file", err)
		return
	}
	if _, err := h.db.Exec(ctx, `UPDATE local_agreements SET file_id = $2, updated_by = $3, updated_at = NOW() WHERE id = $1`,
		current.ID, fileID, user.UserID); err != nil {
		h.deleteStoredFile(ctx, fileID)
		serverError(w, "Failed to attach file", err)
		return
	}
	if current.FileID != nil {
		h.deleteStoredFile(ctx, *current.FileID)
	}
	h.respondAgreement(ctx, w, http.StatusOK, current.ID, acc)
}

// deleteStoredFile removes a portal_files row and its file on disk; failures are logged.
func (h *PortalHandler) deleteStoredFile(ctx context.Context, fileID string) {
	var storedName string
	err := h.db.QueryRow(ctx, `DELETE FROM portal_files WHERE id = $1 RETURNING stored_name`, fileID).Scan(&storedName)
	if err != nil {
		if !isNoRows(err) {
			slog.Error("portal: failed to delete file record", "file_id", fileID, "error", err)
		}
		return
	}
	h.removeStored(storedName)
}

// mayReadAgreementFiles gates the archived agreement copies to the register's readers.
func (h *PortalHandler) mayReadAgreementFiles(ctx context.Context, w http.ResponseWriter, r *http.Request) bool {
	user := authedUser(w, r)
	if user == nil {
		return false
	}
	acc, err := h.agreementAccess(ctx, user)
	if err != nil {
		serverError(w, "Failed to load permissions", err)
		return false
	}
	if !acc.view {
		model.RespondError(w, http.StatusNotFound, "File not found")
		return false
	}
	return true
}
