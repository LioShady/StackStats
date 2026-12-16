package handler

import (
	"context"
	"strconv"

	analyticsv1 "StackStats/gen/go/proto/analytics/v1"
	"StackStats/services/data/internal/repository"
)

type charts interface {
	Activity(context.Context) ([]repository.YearCount, error)
	TechnologyPopularity(context.Context) ([]repository.TagYearCount, error)
	ResolvedQuestions(context.Context) ([]repository.TagShare, error)
	TopicMix(context.Context) ([]repository.TopicCount, error)
	IntentMix(context.Context) ([]repository.LabelCount, error)
	ToneMix(context.Context) ([]repository.LabelCount, error)
	ErrorResolution(context.Context) ([]repository.LabelShare, error)
	TagCatalog(context.Context) ([]repository.TagStat, error)
	YearlyTopTags(context.Context) ([]repository.YearTag, error)
	YearLedger(context.Context) ([]repository.YearLedgerRow, error)
	ResolvedByYear(context.Context) ([]repository.YearShare, error)
}

type AnalyticsHandler struct {
	analyticsv1.UnimplementedAnalyticsServiceServer
	charts charts
}

func NewAnalyticsHandler(charts charts) *AnalyticsHandler {
	return &AnalyticsHandler{charts: charts}
}

func (h *AnalyticsHandler) GetActivity(ctx context.Context, _ *analyticsv1.GetActivityRequest) (*analyticsv1.GetActivityResponse, error) {
	rows, err := h.charts.Activity(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.ActivityPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.ActivityPoint{
			Period: strconv.FormatInt(int64(row.Year), 10),
			Users:  row.Users,
		})
	}
	return &analyticsv1.GetActivityResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetTechnologyPopularity(ctx context.Context, _ *analyticsv1.GetTechnologyPopularityRequest) (*analyticsv1.GetTechnologyPopularityResponse, error) {
	rows, err := h.charts.TechnologyPopularity(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.TechnologyPopularityPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.TechnologyPopularityPoint{
			Period:     strconv.FormatInt(int64(row.Year), 10),
			Technology: row.Tag,
			Count:      row.Count,
		})
	}
	return &analyticsv1.GetTechnologyPopularityResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetResolvedQuestions(ctx context.Context, _ *analyticsv1.GetResolvedQuestionsRequest) (*analyticsv1.GetResolvedQuestionsResponse, error) {
	rows, err := h.charts.ResolvedQuestions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.ResolvedQuestionPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.ResolvedQuestionPoint{
			Technology: row.Tag,
			Percentage: row.Percentage,
		})
	}
	return &analyticsv1.GetResolvedQuestionsResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetTopicMix(ctx context.Context, _ *analyticsv1.GetTopicMixRequest) (*analyticsv1.GetTopicMixResponse, error) {
	rows, err := h.charts.TopicMix(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.TopicMixPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.TopicMixPoint{
			Topic: row.Topic,
			Tag:   row.Tag,
			Count: row.Count,
		})
	}
	return &analyticsv1.GetTopicMixResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetIntent(ctx context.Context, _ *analyticsv1.GetIntentRequest) (*analyticsv1.GetCountResponse, error) {
	return h.countResponse(h.charts.IntentMix(ctx))
}

func (h *AnalyticsHandler) GetTone(ctx context.Context, _ *analyticsv1.GetToneRequest) (*analyticsv1.GetCountResponse, error) {
	return h.countResponse(h.charts.ToneMix(ctx))
}

func (h *AnalyticsHandler) countResponse(rows []repository.LabelCount, err error) (*analyticsv1.GetCountResponse, error) {
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.CountPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.CountPoint{Label: row.Label, Count: row.Count})
	}
	return &analyticsv1.GetCountResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetErrorResolution(ctx context.Context, _ *analyticsv1.GetErrorResolutionRequest) (*analyticsv1.GetErrorResolutionResponse, error) {
	rows, err := h.charts.ErrorResolution(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.ErrorResolutionPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.ErrorResolutionPoint{Label: row.Label, Percentage: row.Percentage})
	}
	return &analyticsv1.GetErrorResolutionResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetTagCatalog(ctx context.Context, _ *analyticsv1.GetTagCatalogRequest) (*analyticsv1.GetTagCatalogResponse, error) {
	rows, err := h.charts.TagCatalog(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.TagCatalogPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.TagCatalogPoint{
			Tag:       row.Tag,
			Questions: row.Questions,
			Accepted:  row.Accepted,
		})
	}
	return &analyticsv1.GetTagCatalogResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetYearlyTags(ctx context.Context, _ *analyticsv1.GetYearlyTagsRequest) (*analyticsv1.GetYearlyTagsResponse, error) {
	rows, err := h.charts.YearlyTopTags(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.YearlyTagPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.YearlyTagPoint{
			Period:    strconv.FormatInt(int64(row.Year), 10),
			Rank:      row.Rank,
			Tag:       row.Tag,
			Questions: row.Questions,
			Accepted:  row.Accepted,
		})
	}
	return &analyticsv1.GetYearlyTagsResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetYearLedger(ctx context.Context, _ *analyticsv1.GetYearLedgerRequest) (*analyticsv1.GetYearLedgerResponse, error) {
	rows, err := h.charts.YearLedger(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.YearLedgerPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.YearLedgerPoint{
			Period:           strconv.FormatInt(int64(row.Year), 10),
			Authors:          row.Authors,
			Mentions:         row.Mentions,
			Tags:             row.DistinctTags,
			LeadingTag:       row.LeadingTag,
			LeadingQuestions: row.LeadingQuestions,
		})
	}
	return &analyticsv1.GetYearLedgerResponse{Points: out}, nil
}

func (h *AnalyticsHandler) GetResolvedByYear(ctx context.Context, _ *analyticsv1.GetResolvedByYearRequest) (*analyticsv1.GetResolvedByYearResponse, error) {
	rows, err := h.charts.ResolvedByYear(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*analyticsv1.ResolvedByYearPoint, 0, len(rows))
	for _, row := range rows {
		out = append(out, &analyticsv1.ResolvedByYearPoint{
			Period:     strconv.FormatInt(int64(row.Year), 10),
			Questions:  row.Questions,
			Percentage: row.Percentage,
		})
	}
	return &analyticsv1.GetResolvedByYearResponse{Points: out}, nil
}
