package stats

import (
	"context"
	"fmt"

	ingestv1 "StackStats/gen/go/proto/ingest/v1"
	semanticv1 "StackStats/gen/go/proto/semantic/v1"
	"StackStats/services/ingest/internal/ingest"
	"StackStats/services/ingest/internal/sample"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Client struct {
	conn     *grpc.ClientConn
	api      ingestv1.IngestServiceClient
	semantic semanticv1.SemanticServiceClient
	savedIDs map[int64]struct{}
	idsKnown bool
}

func Dial(addr string) (*Client, error) {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithDefaultCallOptions(
			grpc.MaxCallRecvMsgSize(64<<20),
			grpc.MaxCallSendMsgSize(64<<20),
		),
	)
	if err != nil {
		return nil, fmt.Errorf("dial stats: %w", err)
	}
	return &Client{
		conn:     conn,
		api:      ingestv1.NewIngestServiceClient(conn),
		semantic: semanticv1.NewSemanticServiceClient(conn),
	}, nil
}

func (c *Client) Load(ctx context.Context, file string) (sample.Snap, error) {
	resp, err := c.semantic.GetSample(ctx, &semanticv1.GetSampleRequest{File: file})
	if err != nil {
		return sample.Snap{}, err
	}
	items := make([]sample.Item, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		items = append(items, sample.Item{
			ID: item.GetId(), Tag: item.GetTag(), Text: item.GetText(),
			Year: item.GetYear(), Accepted: item.GetAccepted(),
		})
	}
	c.savedIDs = idSet(items)
	c.idsKnown = true
	return sample.Snap{
		Through: resp.GetThrough(), Size: int(resp.GetSize()), Published: resp.GetPublished(), Items: items,
	}, nil
}

func (c *Client) Save(ctx context.Context, file string, snap sample.Snap) error {
	ids := idSet(snap.Items)
	unchanged := c.idsKnown && sameIDs(c.savedIDs, ids)
	var items []*semanticv1.SampleItem
	if !unchanged {
		items = make([]*semanticv1.SampleItem, 0, len(snap.Items))
		for _, item := range snap.Items {
			items = append(items, &semanticv1.SampleItem{
				Id: item.ID, Tag: item.Tag, Text: item.Text, Year: item.Year, Accepted: item.Accepted,
			})
		}
	}
	_, err := c.semantic.PutSample(ctx, &semanticv1.PutSampleRequest{
		File: file, Through: snap.Through, Size: int32(snap.Size),
		Items: items, ItemsUnchanged: unchanged,
	})
	if err != nil {
		return err
	}
	c.savedIDs = ids
	c.idsKnown = true
	return nil
}

func idSet(items []sample.Item) map[int64]struct{} {
	out := make(map[int64]struct{}, len(items))
	for _, item := range items {
		out[item.ID] = struct{}{}
	}
	return out
}

func sameIDs(a, b map[int64]struct{}) bool {
	if len(a) != len(b) {
		return false
	}
	for id := range a {
		if _, ok := b[id]; !ok {
			return false
		}
	}
	return true
}

func (c *Client) LabeledIDs(ctx context.Context) (map[int64]struct{}, error) {
	resp, err := c.semantic.LabeledPosts(ctx, &semanticv1.LabeledPostsRequest{})
	if err != nil {
		return nil, err
	}
	out := make(map[int64]struct{}, len(resp.GetPostIds()))
	for _, id := range resp.GetPostIds() {
		out[id] = struct{}{}
	}
	return out, nil
}

func (c *Client) MarkPublished(ctx context.Context, file string) error {
	_, err := c.semantic.MarkSamplePublished(ctx, &semanticv1.MarkSamplePublishedRequest{File: file})
	return err
}

func (c *Client) Close() error {
	return c.conn.Close()
}

func (c *Client) Checkpoint(ctx context.Context, file string) (int64, error) {
	resp, err := c.api.GetCheckpoint(ctx, &ingestv1.GetCheckpointRequest{File: file})
	if err != nil {
		return 0, err
	}
	return resp.GetOffset(), nil
}

type Stream struct {
	stream grpc.BidiStreamingClient[ingestv1.IngestBatch, ingestv1.IngestAck]
}

func (c *Client) Open(ctx context.Context) (*Stream, error) {
	stream, err := c.api.Ingest(ctx)
	if err != nil {
		return nil, err
	}
	return &Stream{stream: stream}, nil
}

func (s *Stream) Apply(ctx context.Context, batch ingest.Batch) error {
	questions := make([]*ingestv1.Question, 0, len(batch.Questions))
	for _, q := range batch.Questions {
		questions = append(questions, &ingestv1.Question{
			Id:          q.ID,
			Year:        q.Year,
			OwnerUserId: q.OwnerUserID,
			Accepted:    q.Accepted,
			Tags:        q.Tags,
		})
	}
	err := s.stream.Send(&ingestv1.IngestBatch{
		File:        batch.File,
		StartOffset: batch.StartOffset,
		EndOffset:   batch.EndOffset,
		Questions:   questions,
	})
	if err != nil {
		return err
	}
	ack, err := s.stream.Recv()
	if err != nil {
		return err
	}
	if ack.GetEndOffset() != batch.EndOffset {
		return fmt.Errorf("ack offset %d, batch ended at %d", ack.GetEndOffset(), batch.EndOffset)
	}
	return nil
}

func (s *Stream) Close() error {
	return s.stream.CloseSend()
}
