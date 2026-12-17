package stats

import (
	"context"
	"fmt"

	semanticv1 "StackStats/gen/go/proto/semantic/v1"
	"StackStats/services/enricher/internal/consume"
	"StackStats/services/enricher/internal/topic"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn *grpc.ClientConn
	api  semanticv1.SemanticServiceClient
}

func Dial(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("dial stats: %w", err)
	}
	return &Client{conn: conn, api: semanticv1.NewSemanticServiceClient(conn)}, nil
}

func (c *Client) Close() error { return c.conn.Close() }

func (c *Client) HasLabel(ctx context.Context, postID int64) (bool, error) {
	resp, err := c.api.HasLabel(ctx, &semanticv1.HasLabelRequest{PostId: postID})
	if err != nil {
		return false, err
	}
	return resp.GetFound(), nil
}

func (c *Client) SaveLabel(ctx context.Context, msg consume.Message, fields topic.Fields) error {
	_, err := c.api.SaveLabel(ctx, &semanticv1.SaveLabelRequest{
		PostId:   msg.ID,
		Tag:      msg.Tag,
		Year:     msg.Year,
		Accepted: msg.Accepted,
		Topic:    fields.Topic,
		Intent:   fields.Intent,
		Tone:     fields.Tone,
		HasError: fields.HasError,
	})
	return err
}
