package handler

import (
	"context"
	"testing"

	analyticsv1 "StackStats/gen/go/proto/analytics/v1"
	"StackStats/services/data/internal/repository"
)

type emptyCharts struct{}

func (emptyCharts) Activity(context.Context) ([]repository.YearCount, error) { return nil, nil }
func (emptyCharts) TechnologyPopularity(context.Context) ([]repository.TagYearCount, error) {
	return nil, nil
}
func (emptyCharts) ResolvedQuestions(context.Context) ([]repository.TagShare, error) {
	return nil, nil
}
func (emptyCharts) TopicMix(context.Context) ([]repository.TopicCount, error) {
	return nil, nil
}
func (emptyCharts) IntentMix(context.Context) ([]repository.LabelCount, error) {
	return nil, nil
}
func (emptyCharts) ToneMix(context.Context) ([]repository.LabelCount, error) {
	return nil, nil
}
func (emptyCharts) ErrorResolution(context.Context) ([]repository.LabelShare, error) {
	return nil, nil
}
func (emptyCharts) TagCatalog(context.Context) ([]repository.TagStat, error) {
	return nil, nil
}
func (emptyCharts) YearlyTopTags(context.Context) ([]repository.YearTag, error) {
	return nil, nil
}
func (emptyCharts) YearLedger(context.Context) ([]repository.YearLedgerRow, error) {
	return nil, nil
}
func (emptyCharts) ResolvedByYear(context.Context) ([]repository.YearShare, error) {
	return nil, nil
}

func TestAnalyticsHandlersReturnEmptySeries(t *testing.T) {
	h := NewAnalyticsHandler(emptyCharts{})
	ctx := context.Background()

	activity, err := h.GetActivity(ctx, &analyticsv1.GetActivityRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(activity.GetPoints()) != 0 {
		t.Fatalf("activity points: got %d, want 0", len(activity.GetPoints()))
	}

	popularity, err := h.GetTechnologyPopularity(ctx, &analyticsv1.GetTechnologyPopularityRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(popularity.GetPoints()) != 0 {
		t.Fatalf("popularity points: got %d, want 0", len(popularity.GetPoints()))
	}

	resolved, err := h.GetResolvedQuestions(ctx, &analyticsv1.GetResolvedQuestionsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved.GetPoints()) != 0 {
		t.Fatalf("resolved points: got %d, want 0", len(resolved.GetPoints()))
	}

	mix, err := h.GetTopicMix(ctx, &analyticsv1.GetTopicMixRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(mix.GetPoints()) != 0 {
		t.Fatalf("topic points: got %d, want 0", len(mix.GetPoints()))
	}

	catalog, err := h.GetTagCatalog(ctx, &analyticsv1.GetTagCatalogRequest{})
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.GetPoints()) != 0 {
		t.Fatalf("catalog points: got %d, want 0", len(catalog.GetPoints()))
	}
}
