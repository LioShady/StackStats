package handler

import (
	"context"
	"errors"
	"io"

	ingestv1 "StackStats/gen/go/proto/ingest/v1"
	"StackStats/services/data/internal/repository"
)

type IngestHandler struct {
	ingestv1.UnimplementedIngestServiceServer
	stats *repository.Stats
}

func NewIngestHandler(stats *repository.Stats) *IngestHandler {
	return &IngestHandler{stats: stats}
}

func (h *IngestHandler) GetCheckpoint(ctx context.Context, req *ingestv1.GetCheckpointRequest) (*ingestv1.GetCheckpointResponse, error) {
	offset, err := h.stats.Checkpoint(ctx, req.GetFile())
	if err != nil {
		return nil, err
	}
	return &ingestv1.GetCheckpointResponse{Offset: offset}, nil
}

func (h *IngestHandler) Ingest(stream ingestv1.IngestService_IngestServer) error {
	for {
		batch, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		questions := make([]repository.Question, 0, len(batch.GetQuestions()))
		for _, q := range batch.GetQuestions() {
			questions = append(questions, repository.Question{
				Year:        q.GetYear(),
				OwnerUserID: q.GetOwnerUserId(),
				Accepted:    q.GetAccepted(),
				Tags:        q.GetTags(),
			})
		}
		err = h.stats.Apply(stream.Context(), repository.Batch{
			File:        batch.GetFile(),
			StartOffset: batch.GetStartOffset(),
			EndOffset:   batch.GetEndOffset(),
			Questions:   questions,
		})
		if err != nil {
			return err
		}
		if err := stream.Send(&ingestv1.IngestAck{EndOffset: batch.GetEndOffset()}); err != nil {
			return err
		}
	}
}
