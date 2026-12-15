package data

import (
	"context"
	"fmt"
	"log/slog"

	analyticsv1 "StackStats/gen/go/proto/analytics/v1"
	"StackStats/services/gateway/internal/analytics"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// Client calls the stats service.
type Client struct {
	conn      *grpc.ClientConn
	analytics analyticsv1.AnalyticsServiceClient
	log       *slog.Logger
}

func New(log *slog.Logger, addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("connect to stats: %w", err)
	}
	log.Info("stats client created", "addr", addr)
	return &Client{
		conn:      conn,
		analytics: analyticsv1.NewAnalyticsServiceClient(conn),
		log:       log,
	}, nil
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Activity(ctx context.Context) ([]analytics.ActivityPoint, error) {
	resp, err := c.analytics.GetActivity(ctx, &analyticsv1.GetActivityRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.ActivityPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.ActivityPoint{
			Period: point.GetPeriod(),
			Users:  point.GetUsers(),
		})
	}
	return out, nil
}

func (c *Client) TechnologyPopularity(ctx context.Context) ([]analytics.TechnologyPoint, error) {
	resp, err := c.analytics.GetTechnologyPopularity(ctx, &analyticsv1.GetTechnologyPopularityRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.TechnologyPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.TechnologyPoint{
			Period:     point.GetPeriod(),
			Technology: point.GetTechnology(),
			Count:      point.GetCount(),
		})
	}
	return out, nil
}

func (c *Client) ResolvedQuestions(ctx context.Context) ([]analytics.ResolvedPoint, error) {
	resp, err := c.analytics.GetResolvedQuestions(ctx, &analyticsv1.GetResolvedQuestionsRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.ResolvedPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.ResolvedPoint{
			Technology: point.GetTechnology(),
			Percentage: point.GetPercentage(),
		})
	}
	return out, nil
}

func (c *Client) TopicMix(ctx context.Context) ([]analytics.TopicPoint, error) {
	resp, err := c.analytics.GetTopicMix(ctx, &analyticsv1.GetTopicMixRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.TopicPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.TopicPoint{
			Topic: point.GetTopic(),
			Tag:   point.GetTag(),
			Count: point.GetCount(),
		})
	}
	return out, nil
}

func (c *Client) Intent(ctx context.Context) ([]analytics.CountPoint, error) {
	return c.counts(c.analytics.GetIntent(ctx, &analyticsv1.GetIntentRequest{}))
}

func (c *Client) Tone(ctx context.Context) ([]analytics.CountPoint, error) {
	return c.counts(c.analytics.GetTone(ctx, &analyticsv1.GetToneRequest{}))
}

func (c *Client) counts(resp *analyticsv1.GetCountResponse, err error) ([]analytics.CountPoint, error) {
	if err != nil {
		return nil, err
	}
	out := make([]analytics.CountPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.CountPoint{Label: point.GetLabel(), Count: point.GetCount()})
	}
	return out, nil
}

func (c *Client) ErrorResolution(ctx context.Context) ([]analytics.SharePoint, error) {
	resp, err := c.analytics.GetErrorResolution(ctx, &analyticsv1.GetErrorResolutionRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.SharePoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.SharePoint{Label: point.GetLabel(), Percentage: point.GetPercentage()})
	}
	return out, nil
}

func (c *Client) TagCatalog(ctx context.Context) ([]analytics.TagCatalogPoint, error) {
	resp, err := c.analytics.GetTagCatalog(ctx, &analyticsv1.GetTagCatalogRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.TagCatalogPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.TagCatalogPoint{
			Tag:       point.GetTag(),
			Questions: point.GetQuestions(),
			Accepted:  point.GetAccepted(),
		})
	}
	return out, nil
}

func (c *Client) YearlyTags(ctx context.Context) ([]analytics.YearlyTagPoint, error) {
	resp, err := c.analytics.GetYearlyTags(ctx, &analyticsv1.GetYearlyTagsRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.YearlyTagPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.YearlyTagPoint{
			Period:    point.GetPeriod(),
			Rank:      point.GetRank(),
			Tag:       point.GetTag(),
			Questions: point.GetQuestions(),
			Accepted:  point.GetAccepted(),
		})
	}
	return out, nil
}

func (c *Client) ResolvedByYear(ctx context.Context) ([]analytics.ResolvedYearPoint, error) {
	resp, err := c.analytics.GetResolvedByYear(ctx, &analyticsv1.GetResolvedByYearRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.ResolvedYearPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.ResolvedYearPoint{
			Period:     point.GetPeriod(),
			Questions:  point.GetQuestions(),
			Percentage: point.GetPercentage(),
		})
	}
	return out, nil
}

func (c *Client) YearLedger(ctx context.Context) ([]analytics.YearLedgerPoint, error) {
	resp, err := c.analytics.GetYearLedger(ctx, &analyticsv1.GetYearLedgerRequest{})
	if err != nil {
		return nil, err
	}
	out := make([]analytics.YearLedgerPoint, 0, len(resp.GetPoints()))
	for _, point := range resp.GetPoints() {
		out = append(out, analytics.YearLedgerPoint{
			Period:           point.GetPeriod(),
			Authors:          point.GetAuthors(),
			Mentions:         point.GetMentions(),
			Tags:             point.GetTags(),
			LeadingTag:       point.GetLeadingTag(),
			LeadingQuestions: point.GetLeadingQuestions(),
		})
	}
	return out, nil
}
