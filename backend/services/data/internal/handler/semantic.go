package handler

import (
	"context"

	semanticv1 "StackStats/gen/go/proto/semantic/v1"
	"StackStats/services/data/internal/repository"
)

type semanticStore interface {
	LoadSample(context.Context, string) (repository.SampleSnap, error)
	SaveSample(context.Context, string, int64, int, []repository.SampleItem, bool) error
	MarkSamplePublished(context.Context, string) error
	SaveLabel(context.Context, repository.Label) error
	LabeledIDs(context.Context) (map[int64]struct{}, error)
	HasLabel(context.Context, int64) (bool, error)
}

type SemanticHandler struct {
	semanticv1.UnimplementedSemanticServiceServer
	store semanticStore
}

func NewSemanticHandler(store semanticStore) *SemanticHandler {
	return &SemanticHandler{store: store}
}

func (h *SemanticHandler) GetSample(ctx context.Context, req *semanticv1.GetSampleRequest) (*semanticv1.SampleState, error) {
	snap, err := h.store.LoadSample(ctx, req.GetFile())
	if err != nil {
		return nil, err
	}
	items := make([]*semanticv1.SampleItem, 0, len(snap.Items))
	for _, item := range snap.Items {
		items = append(items, &semanticv1.SampleItem{
			Id: item.ID, Tag: item.Tag, Text: item.Text, Year: item.Year, Accepted: item.Accepted,
		})
	}
	return &semanticv1.SampleState{
		File:      req.GetFile(),
		Through:   snap.Through,
		Published: snap.Published,
		Size:      int32(snap.Size),
		Items:     items,
	}, nil
}

func (h *SemanticHandler) PutSample(ctx context.Context, req *semanticv1.PutSampleRequest) (*semanticv1.PutSampleResponse, error) {
	items := make([]repository.SampleItem, 0, len(req.GetItems()))
	for _, item := range req.GetItems() {
		items = append(items, repository.SampleItem{
			ID: item.GetId(), Tag: item.GetTag(), Text: item.GetText(),
			Year: item.GetYear(), Accepted: item.GetAccepted(),
		})
	}
	err := h.store.SaveSample(ctx, req.GetFile(), req.GetThrough(), int(req.GetSize()), items, req.GetItemsUnchanged())
	if err != nil {
		return nil, err
	}
	return &semanticv1.PutSampleResponse{}, nil
}

func (h *SemanticHandler) MarkSamplePublished(ctx context.Context, req *semanticv1.MarkSamplePublishedRequest) (*semanticv1.MarkSamplePublishedResponse, error) {
	if err := h.store.MarkSamplePublished(ctx, req.GetFile()); err != nil {
		return nil, err
	}
	return &semanticv1.MarkSamplePublishedResponse{}, nil
}

func (h *SemanticHandler) SaveLabel(ctx context.Context, req *semanticv1.SaveLabelRequest) (*semanticv1.SaveLabelResponse, error) {
	err := h.store.SaveLabel(ctx, repository.Label{
		PostID:   req.GetPostId(),
		Tag:      req.GetTag(),
		Year:     req.GetYear(),
		Accepted: req.GetAccepted(),
		Topic:    req.GetTopic(),
		Intent:   req.GetIntent(),
		Tone:     req.GetTone(),
		HasError: req.GetHasError(),
	})
	if err != nil {
		return nil, err
	}
	return &semanticv1.SaveLabelResponse{}, nil
}

func (h *SemanticHandler) LabeledPosts(ctx context.Context, _ *semanticv1.LabeledPostsRequest) (*semanticv1.LabeledPostsResponse, error) {
	ids, err := h.store.LabeledIDs(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]int64, 0, len(ids))
	for id := range ids {
		out = append(out, id)
	}
	return &semanticv1.LabeledPostsResponse{PostIds: out}, nil
}

func (h *SemanticHandler) HasLabel(ctx context.Context, req *semanticv1.HasLabelRequest) (*semanticv1.HasLabelResponse, error) {
	found, err := h.store.HasLabel(ctx, req.GetPostId())
	if err != nil {
		return nil, err
	}
	return &semanticv1.HasLabelResponse{Found: found}, nil
}
