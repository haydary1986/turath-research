package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/haydary1986/turath-research/backend/internal/middleware"
	"github.com/haydary1986/turath-research/backend/internal/model"
	"github.com/haydary1986/turath-research/backend/internal/service/ai"
)

type AIHandler struct {
	service *ai.AnalysisService
	trends  *trendsJob
}

func NewAIHandler(db *pgxpool.Pool, apiKey, baseURL string) *AIHandler {
	client := ai.NewDeepSeekClient(apiKey, baseURL)
	return &AIHandler{
		service: ai.NewAnalysisService(client, db),
		trends:  &trendsJob{},
	}
}

// CollaborationRecommendations returns AI-powered collaboration suggestions.
func (h *AIHandler) CollaborationRecommendations(w http.ResponseWriter, r *http.Request) {
	researcherID := chi.URLParam(r, "id")
	user := middleware.GetUser(r.Context())
	requestedBy := ""
	if user != nil {
		requestedBy = user.UserID
	}

	// Check cache first
	if cached, ok := h.service.GetCachedAnalysis(r.Context(), "collaboration_rec", "researcher", researcherID); ok {
		model.RespondJSON(w, http.StatusOK, map[string]any{
			"cached": true,
			"data":   cached,
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	results, err := h.service.CollaborationRecommendations(ctx, researcherID, requestedBy)
	if err != nil {
		slog.Error("AI collaboration analysis failed", "error", err)
		model.RespondError(w, http.StatusInternalServerError, "AI analysis failed")
		return
	}

	model.RespondJSON(w, http.StatusOK, map[string]any{
		"cached": false,
		"data":   results,
	})
}

// trendsTimeout bounds one background trend analysis; DeepSeek usually answers in under a minute.
const trendsTimeout = 3 * time.Minute

// trendsRetryAfter: after a failure, a page load does not start a new analysis for this long
// (staff can still ask for one); this keeps a broken key from being called on every visit.
const trendsRetryAfter = 10 * time.Minute

// trendsJob tracks the one background trend analysis that may run at a time.
type trendsJob struct {
	mu        sync.Mutex
	running   bool
	lastError string
	failedAt  time.Time
}

type trendsResponse struct {
	Status      string          `json:"status"` // ready, generating, failed, not_configured
	Data        json.RawMessage `json:"data,omitempty"`
	GeneratedAt *time.Time      `json:"generated_at,omitempty"`
	Refreshing  bool            `json:"refreshing"`
	Error       string          `json:"error,omitempty"`
}

// TrendingTopics returns the latest trend analysis. The analysis takes longer than a request
// may last, so it runs in the background: the page shows "generating" and polls until ready.
func (h *AIHandler) TrendingTopics(w http.ResponseWriter, r *http.Request) {
	data, at, ok := h.service.CachedAnalysisAt(r.Context(), "trend_analysis", "institution", ai.InstitutionTarget)
	h.trends.mu.Lock()
	defer h.trends.mu.Unlock()
	switch {
	case ok:
		model.RespondJSON(w, http.StatusOK, trendsResponse{Status: "ready", Data: data, GeneratedAt: &at, Refreshing: h.trends.running})
	case !h.service.Configured():
		model.RespondJSON(w, http.StatusOK, trendsResponse{Status: "not_configured"})
	case h.trends.running:
		model.RespondJSON(w, http.StatusOK, trendsResponse{Status: "generating"})
	case h.trends.lastError != "" && time.Since(h.trends.failedAt) < trendsRetryAfter:
		model.RespondJSON(w, http.StatusOK, trendsResponse{Status: "failed", Error: h.trends.lastError})
	default:
		h.startTrendsLocked(requesterID(r))
		model.RespondJSON(w, http.StatusOK, trendsResponse{Status: "generating"})
	}
}

// RefreshTrendingTopics starts a new analysis even when a recent one is cached.
func (h *AIHandler) RefreshTrendingTopics(w http.ResponseWriter, r *http.Request) {
	if !h.service.Configured() {
		model.RespondError(w, http.StatusConflict, "ai_not_configured")
		return
	}
	h.trends.mu.Lock()
	if !h.trends.running {
		h.startTrendsLocked(requesterID(r))
	}
	h.trends.mu.Unlock()
	model.RespondJSON(w, http.StatusAccepted, trendsResponse{Status: "generating"})
}

// startTrendsLocked runs the analysis in the background; the caller holds h.trends.mu.
func (h *AIHandler) startTrendsLocked(requestedBy string) {
	h.trends.running, h.trends.lastError = true, ""
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), trendsTimeout)
		defer cancel()
		_, err := h.service.TrendingTopics(ctx, requestedBy)
		h.trends.mu.Lock()
		defer h.trends.mu.Unlock()
		h.trends.running = false
		if err != nil {
			slog.Error("AI trending topics failed", "error", err)
			h.trends.lastError, h.trends.failedAt = "ai_failed", time.Now()
			if errors.Is(err, ai.ErrNoData) {
				h.trends.lastError = "no_data"
			}
		}
	}()
}

func requesterID(r *http.Request) string {
	if user := middleware.GetUser(r.Context()); user != nil {
		return user.UserID
	}
	return ""
}

// PublicationStrategy returns AI-powered publication strategy for a researcher.
func (h *AIHandler) PublicationStrategy(w http.ResponseWriter, r *http.Request) {
	researcherID := chi.URLParam(r, "id")
	user := middleware.GetUser(r.Context())
	requestedBy := ""
	if user != nil {
		requestedBy = user.UserID
	}

	if cached, ok := h.service.GetCachedAnalysis(r.Context(), "publication_strategy", "researcher", researcherID); ok {
		model.RespondJSON(w, http.StatusOK, map[string]any{
			"cached": true,
			"data":   cached,
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	result, err := h.service.PublicationStrategy(ctx, researcherID, requestedBy)
	if err != nil {
		slog.Error("AI publication strategy failed", "error", err)
		model.RespondError(w, http.StatusInternalServerError, "AI analysis failed")
		return
	}

	model.RespondJSON(w, http.StatusOK, map[string]any{
		"cached": false,
		"data":   result,
	})
}

// GapAnalysis returns AI analysis of research gaps.
func (h *AIHandler) GapAnalysis(w http.ResponseWriter, r *http.Request) {
	user := middleware.GetUser(r.Context())
	requestedBy := ""
	if user != nil {
		requestedBy = user.UserID
	}

	if cached, ok := h.service.GetCachedAnalysis(r.Context(), "gap_analysis", "institution", ai.InstitutionTarget); ok {
		model.RespondJSON(w, http.StatusOK, map[string]any{
			"cached": true,
			"data":   cached,
		})
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 90*time.Second)
	defer cancel()

	result, err := h.service.GapAnalysis(ctx, requestedBy)
	if err != nil {
		slog.Error("AI gap analysis failed", "error", err)
		model.RespondError(w, http.StatusInternalServerError, "AI analysis failed")
		return
	}

	model.RespondJSON(w, http.StatusOK, map[string]any{
		"cached": false,
		"data":   result,
	})
}
