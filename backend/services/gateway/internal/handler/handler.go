package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"StackStats/services/gateway/internal/analytics"
)

type source interface {
	Activity(context.Context) ([]analytics.ActivityPoint, error)
	TechnologyPopularity(context.Context) ([]analytics.TechnologyPoint, error)
	ResolvedQuestions(context.Context) ([]analytics.ResolvedPoint, error)
	TopicMix(context.Context) ([]analytics.TopicPoint, error)
	Intent(context.Context) ([]analytics.CountPoint, error)
	Tone(context.Context) ([]analytics.CountPoint, error)
	ErrorResolution(context.Context) ([]analytics.SharePoint, error)
	TagCatalog(context.Context) ([]analytics.TagCatalogPoint, error)
	YearlyTags(context.Context) ([]analytics.YearlyTagPoint, error)
	YearLedger(context.Context) ([]analytics.YearLedgerPoint, error)
	ResolvedByYear(context.Context) ([]analytics.ResolvedYearPoint, error)
}

type Handler struct {
	log    *slog.Logger
	source source
}

func New(log *slog.Logger, source source) *Handler {
	return &Handler{log: log, source: source}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

func (h *Handler) Activity(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.Activity(r.Context())
	if err != nil {
		h.log.Error("activity failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) TechnologyPopularity(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.TechnologyPopularity(r.Context())
	if err != nil {
		h.log.Error("technology popularity failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) TopicMix(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.TopicMix(r.Context())
	if err != nil {
		h.log.Error("topic mix failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) Intent(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.Intent(r.Context())
	if err != nil {
		h.log.Error("intent failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) Tone(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.Tone(r.Context())
	if err != nil {
		h.log.Error("tone failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) ErrorResolution(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.ErrorResolution(r.Context())
	if err != nil {
		h.log.Error("error resolution failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) TagCatalog(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.TagCatalog(r.Context())
	if err != nil {
		h.log.Error("tag catalog failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) YearlyTags(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.YearlyTags(r.Context())
	if err != nil {
		h.log.Error("yearly tags failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) ResolvedByYear(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.ResolvedByYear(r.Context())
	if err != nil {
		h.log.Error("resolved by year failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) YearLedger(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.YearLedger(r.Context())
	if err != nil {
		h.log.Error("year ledger failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func (h *Handler) ResolvedQuestions(w http.ResponseWriter, r *http.Request) {
	points, err := h.source.ResolvedQuestions(r.Context())
	if err != nil {
		h.log.Error("resolved questions failed", "err", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, nonNil(points))
}

func writeJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func nonNil[T any](items []T) []T {
	if items == nil {
		return []T{}
	}
	return items
}
