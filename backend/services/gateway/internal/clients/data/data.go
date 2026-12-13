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
