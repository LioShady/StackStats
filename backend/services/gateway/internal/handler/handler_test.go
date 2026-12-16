package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"StackStats/services/gateway/internal/analytics"
)

type stubSource struct {
	activityErr error
}

func (s stubSource) Activity(context.Context) ([]analytics.ActivityPoint, error) {
	return nil, s.activityErr
}

func (s stubSource) TechnologyPopularity(context.Context) ([]analytics.TechnologyPoint, error) {
	return nil, nil
}

func (s stubSource) ResolvedQuestions(context.Context) ([]analytics.ResolvedPoint, error) {
	return nil, nil
}

func (s stubSource) TopicMix(context.Context) ([]analytics.TopicPoint, error) {
	return nil, nil
}

func (s stubSource) Intent(context.Context) ([]analytics.CountPoint, error) {
	return nil, nil
}

func (s stubSource) Tone(context.Context) ([]analytics.CountPoint, error) {
	return nil, nil
}

func (s stubSource) ErrorResolution(context.Context) ([]analytics.SharePoint, error) {
	return nil, nil
}

func (s stubSource) TagCatalog(context.Context) ([]analytics.TagCatalogPoint, error) {
	return nil, nil
}

func (s stubSource) YearlyTags(context.Context) ([]analytics.YearlyTagPoint, error) {
	return nil, nil
}

func (s stubSource) YearLedger(context.Context) ([]analytics.YearLedgerPoint, error) {
	return nil, nil
}

func (s stubSource) ResolvedByYear(context.Context) ([]analytics.ResolvedYearPoint, error) {
	return nil, nil
}

func TestAnalyticsRoutesReturnEmptyArrays(t *testing.T) {
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := New(log, stubSource{})
	routes := []struct {
		path    string
		handler http.HandlerFunc
	}{
		{"/api/analytics/activity", h.Activity},
		{"/api/analytics/technology-popularity", h.TechnologyPopularity},
		{"/api/analytics/resolved-questions", h.ResolvedQuestions},
		{"/api/analytics/topic-mix", h.TopicMix},
		{"/api/analytics/intent", h.Intent},
		{"/api/analytics/tone", h.Tone},
		{"/api/analytics/error-resolution", h.ErrorResolution},
		{"/api/analytics/tag-catalog", h.TagCatalog},
		{"/api/analytics/yearly-tags", h.YearlyTags},
		{"/api/analytics/year-ledger", h.YearLedger},
		{"/api/analytics/resolved-by-year", h.ResolvedByYear},
	}

	for _, route := range routes {
		t.Run(route.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodGet, route.path, nil)
			route.handler(rec, req)
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d", rec.Code)
			}
			var body []any
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("body %q: %v", rec.Body.String(), err)
			}
			if len(body) != 0 {
				t.Fatalf("got %d items", len(body))
			}
		})
	}
}
