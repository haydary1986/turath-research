package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTrendsWithoutKeyReportsNotConfigured(t *testing.T) {
	h := NewAIHandler(nil, "", "https://api.deepseek.com")
	rec := httptest.NewRecorder()
	h.TrendingTopics(rec, httptest.NewRequest(http.MethodGet, "/ai/trends", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"not_configured"`) {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.RefreshTrendingTopics(rec, httptest.NewRequest(http.MethodPost, "/ai/trends/refresh", nil))
	if rec.Code != http.StatusConflict {
		t.Fatalf("refresh without key: %d", rec.Code)
	}
}
