package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"regexp"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/haydary1986/turath-research/backend/internal/apiclient"
	"github.com/haydary1986/turath-research/backend/internal/model"
	"github.com/haydary1986/turath-research/backend/internal/service/trends"
)

const (
	// trendsMaxAge: a snapshot older than a week is refreshed in the background when the page
	// is opened. Weekly keeps the load on OpenAlex light; pages always read the stored copy.
	trendsMaxAge = 7 * 24 * time.Hour
	// trendsBuildTimeout bounds one OpenAlex download (a few pages of 200 works).
	trendsBuildTimeout = 3 * time.Minute
	trendsMaxPages     = 25
	trendsKeep         = 10 // snapshots kept
)

var topicIDPattern = regexp.MustCompile(`^T\d{1,10}$`)

// InsightsTrendsHandler serves research trends computed from OpenAlex (no AI involved).
type InsightsTrendsHandler struct {
	db       *pgxpool.Pool
	openalex *apiclient.OpenAlexClient
	ror      string

	mu        sync.Mutex
	running   bool
	lastError string
}

// NewInsightsTrendsHandler builds the handler for the institution with this ROR id.
func NewInsightsTrendsHandler(db *pgxpool.Pool, openalex *apiclient.OpenAlexClient, ror string) *InsightsTrendsHandler {
	return &InsightsTrendsHandler{db: db, openalex: openalex, ror: ror}
}

type trendsListResponse struct {
	Status     string           `json:"status"` // ready, generating, failed
	Snapshot   *trends.Snapshot `json:"snapshot,omitempty"`
	Refreshing bool             `json:"refreshing"`
}

func (h *InsightsTrendsHandler) latest(ctx context.Context) (*trends.Snapshot, error) {
	var raw []byte
	err := h.db.QueryRow(ctx, `SELECT data FROM trend_snapshots ORDER BY generated_at DESC LIMIT 1`).Scan(&raw)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var s trends.Snapshot
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// List returns the latest snapshot (topics without their works); a missing or stale one
// is rebuilt in the background while the page polls.
func (h *InsightsTrendsHandler) List(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := portalContext(r)
	defer cancel()
	snap, err := h.latest(ctx)
	if err != nil {
		serverError(w, "Failed to load trends", err)
		return
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if (snap == nil || time.Since(snap.GeneratedAt) > trendsMaxAge) && !h.running && (snap != nil || h.lastError == "") {
		h.startLocked()
	}
	switch {
	case snap != nil:
		list := snap.WithoutWorks()
		model.RespondJSON(w, http.StatusOK, trendsListResponse{Status: "ready", Snapshot: &list, Refreshing: h.running})
	case h.running:
		model.RespondJSON(w, http.StatusOK, trendsListResponse{Status: "generating"})
	default:
		model.RespondJSON(w, http.StatusOK, trendsListResponse{Status: "failed"})
	}
}

// Topic returns one topic with the works behind its counts.
func (h *InsightsTrendsHandler) Topic(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if !topicIDPattern.MatchString(id) {
		model.RespondError(w, http.StatusNotFound, "Topic not found")
		return
	}
	ctx, cancel := portalContext(r)
	defer cancel()
	snap, err := h.latest(ctx)
	if err != nil {
		serverError(w, "Failed to load trends", err)
		return
	}
	if snap == nil {
		model.RespondError(w, http.StatusNotFound, "Topic not found")
		return
	}
	topic, ok := snap.Find(id)
	if !ok {
		model.RespondError(w, http.StatusNotFound, "Topic not found")
		return
	}
	model.RespondJSON(w, http.StatusOK, map[string]any{
		"topic": topic, "generated_at": snap.GeneratedAt,
		"recent_from": snap.RecentFrom, "recent_to": snap.RecentTo,
		"previous_from": snap.PrevFrom, "previous_to": snap.PrevTo,
	})
}

// Refresh rebuilds the snapshot now (staff).
func (h *InsightsTrendsHandler) Refresh(w http.ResponseWriter, _ *http.Request) {
	h.mu.Lock()
	if !h.running {
		h.startLocked()
	}
	h.mu.Unlock()
	model.RespondJSON(w, http.StatusAccepted, trendsListResponse{Status: "generating"})
}

// startLocked downloads the works and stores a new snapshot in the background.
func (h *InsightsTrendsHandler) startLocked() {
	h.running, h.lastError = true, ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), trendsBuildTimeout)
		defer cancel()
		err := h.build(ctx)
		h.mu.Lock()
		defer h.mu.Unlock()
		h.running = false
		if err != nil {
			slog.Error("trends: build failed", "error", err)
			h.lastError = "build_failed"
		}
	}()
}

func (h *InsightsTrendsHandler) build(ctx context.Context) error {
	_, _, prevFrom, _ := trends.Periods(time.Now().Year())
	works, err := h.openalex.ListInstitutionWorksSince(ctx, h.ror, prevFrom, trendsMaxPages)
	if err != nil {
		return err
	}
	data, err := json.Marshal(trends.Build(works, h.ror, time.Now().UTC()))
	if err != nil {
		return err
	}
	if _, err := h.db.Exec(ctx, `INSERT INTO trend_snapshots (data) VALUES ($1)`, data); err != nil {
		return err
	}
	_, err = h.db.Exec(ctx, `DELETE FROM trend_snapshots WHERE id NOT IN (
		SELECT id FROM trend_snapshots ORDER BY generated_at DESC LIMIT $1)`, trendsKeep)
	return err
}
