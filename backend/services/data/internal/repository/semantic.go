package repository

import (
	"context"
	"errors"
	"fmt"
	"math"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const topTopics = 8

type SampleItem struct {
	ID       int64
	Tag      string
	Text     string
	Year     int32
	Accepted bool
}

type SampleSnap struct {
	Through   int64
	Size      int
	Published bool
	Items     []SampleItem
}

type TopicCount struct {
	Topic string
	Tag   string
	Count int64
}

type LabelCount struct {
	Label string
	Count int64
}

type LabelShare struct {
	Label      string
	Percentage float64
}

type Label struct {
	PostID   int64
	Tag      string
	Year     int32
	Accepted bool
	Topic    string
	Intent   string
	Tone     string
	HasError bool
}

func (s *Stats) LoadSample(ctx context.Context, file string) (SampleSnap, error) {
	var doc struct {
		Through   int64          `bson:"through"`
		Size      int32          `bson:"size"`
		Published bool           `bson:"published"`
		Items     []legacySample `bson:"items"`
	}
	err := s.samples.FindOne(ctx, bson.M{"_id": file}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return SampleSnap{}, nil
	}
	if err != nil {
		return SampleSnap{}, err
	}
	out := SampleSnap{Through: doc.Through, Size: int(doc.Size), Published: doc.Published}
	cur, err := s.sampleItems.Find(ctx, bson.M{"file": file})
	if err != nil {
		return SampleSnap{}, err
	}
	defer cur.Close(ctx)
	for cur.Next(ctx) {
		var item storedSample
		if err := cur.Decode(&item); err != nil {
			return SampleSnap{}, err
		}
		out.Items = append(out.Items, item.asItem())
	}
	if err := cur.Err(); err != nil {
		return SampleSnap{}, err
	}
	if len(out.Items) == 0 {
		for _, item := range doc.Items {
			out.Items = append(out.Items, item.asItem())
		}
	}
	return out, nil
}

func (s *Stats) SaveSample(ctx context.Context, file string, through int64, size int, items []SampleItem, itemsUnchanged bool) error {
	if file == "" || through < 0 || size < 0 {
		return fmt.Errorf("invalid sample")
	}
	var current struct {
		Through int64 `bson:"through"`
		Size    int32 `bson:"size"`
	}
	err := s.samples.FindOne(ctx, bson.M{"_id": file}).Decode(&current)
	missing := errors.Is(err, mongo.ErrNoDocuments)
	if err != nil && !missing {
		return err
	}
	grew := !missing && int(current.Size) < size
	if !missing && !grew && current.Through > through {
		return nil
	}
	set := bson.M{"through": through, "size": size}
	if grew {
		set["published"] = false
	}
	update := bson.M{"$set": set}
	if !itemsUnchanged {
		update["$unset"] = bson.M{"items": ""}
		if !grew {
			update["$setOnInsert"] = bson.M{"published": false}
		}
	}
	_, err = s.samples.UpdateOne(ctx, bson.M{"_id": file}, update, options.Update().SetUpsert(true))
	if err != nil || itemsUnchanged {
		return err
	}
	ids := make([]int64, 0, len(items))
	models := make([]mongo.WriteModel, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
		models = append(models, mongo.NewUpdateOneModel().
			SetFilter(bson.M{"_id": item.ID}).
			SetUpdate(bson.M{"$set": bson.M{
				"file": file, "tag": item.Tag, "text": item.Text,
				"year": item.Year, "accepted": item.Accepted,
			}}).
			SetUpsert(true))
	}
	if len(models) > 0 {
		if _, err := s.sampleItems.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(false)); err != nil {
			return err
		}
	}
	filter := bson.M{"file": file}
	if len(ids) > 0 {
		filter["_id"] = bson.M{"$nin": ids}
	}
	_, err = s.sampleItems.DeleteMany(ctx, filter)
	return err
}

func (s *Stats) MarkSamplePublished(ctx context.Context, file string) error {
	res, err := s.samples.UpdateOne(ctx, bson.M{"_id": file}, bson.M{"$set": bson.M{"published": true}})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return fmt.Errorf("sample %s is not stored", file)
	}
	return nil
}

func (s *Stats) SaveLabel(ctx context.Context, label Label) error {
	if label.PostID <= 0 || label.Topic == "" || label.Intent == "" || label.Tone == "" {
		return fmt.Errorf("invalid label")
	}
	_, err := s.labels.UpdateOne(ctx,
		bson.M{"_id": label.PostID},
		bson.M{"$set": bson.M{
			"tag": label.Tag, "year": label.Year, "accepted": label.Accepted,
			"topic": label.Topic, "intent": label.Intent, "tone": label.Tone,
			"has_error": label.HasError,
		}},
		options.Update().SetUpsert(true),
	)
	return err
}

func (s *Stats) LabeledIDs(ctx context.Context) (map[int64]struct{}, error) {
	cur, err := s.labels.Find(ctx, bson.D{}, options.Find().SetProjection(bson.M{"_id": 1}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	out := map[int64]struct{}{}
	for cur.Next(ctx) {
		var doc struct {
			ID int64 `bson:"_id"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out[doc.ID] = struct{}{}
	}
	return out, cur.Err()
}

func (s *Stats) HasLabel(ctx context.Context, postID int64) (bool, error) {
	err := s.labels.FindOne(ctx, bson.M{"_id": postID}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
	if errors.Is(err, mongo.ErrNoDocuments) {
		return false, nil
	}
	return err == nil, err
}

func (s *Stats) TopicMix(ctx context.Context) ([]TopicCount, error) {
	cur, err := s.labels.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: bson.D{{Key: "topic", Value: "$topic"}, {Key: "tag", Value: "$tag"}}},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}, {Key: "_id.topic", Value: 1}, {Key: "_id.tag", Value: 1}}}},
		bson.D{{Key: "$limit", Value: topTopics}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []TopicCount
	for cur.Next(ctx) {
		var doc struct {
			ID struct {
				Topic string `bson:"topic"`
				Tag   string `bson:"tag"`
			} `bson:"_id"`
			Count int64 `bson:"count"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, TopicCount{Topic: doc.ID.Topic, Tag: doc.ID.Tag, Count: doc.Count})
	}
	return out, cur.Err()
}

func (s *Stats) IntentMix(ctx context.Context) ([]LabelCount, error) {
	return s.countField(ctx, "intent")
}

func (s *Stats) ToneMix(ctx context.Context) ([]LabelCount, error) {
	return s.countField(ctx, "tone")
}

func (s *Stats) ErrorResolution(ctx context.Context) ([]LabelShare, error) {
	cur, err := s.labels.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$has_error"},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "accepted", Value: bson.D{{Key: "$sum", Value: bson.D{{Key: "$cond", Value: bson.A{"$accepted", 1, 0}}}}}},
		}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []LabelShare
	for cur.Next(ctx) {
		var doc struct {
			HasError bool  `bson:"_id"`
			Count    int64 `bson:"count"`
			Accepted int64 `bson:"accepted"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		if doc.Count == 0 {
			continue
		}
		label := "Without an error"
		if doc.HasError {
			label = "With an error"
		}
		pct := math.Round(float64(doc.Accepted)/float64(doc.Count)*1000) / 10
		out = append(out, LabelShare{Label: label, Percentage: pct})
	}
	return out, cur.Err()
}

func (s *Stats) countField(ctx context.Context, field string) ([]LabelCount, error) {
	cur, err := s.labels.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$" + field},
			{Key: "count", Value: bson.D{{Key: "$sum", Value: 1}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "count", Value: -1}, {Key: "_id", Value: 1}}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []LabelCount
	for cur.Next(ctx) {
		var doc struct {
			Label string `bson:"_id"`
			Count int64  `bson:"count"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		if doc.Label == "" {
			continue
		}
		out = append(out, LabelCount{Label: doc.Label, Count: doc.Count})
	}
	return out, cur.Err()
}

type storedSample struct {
	ID       int64  `bson:"_id"`
	Tag      string `bson:"tag"`
	Text     string `bson:"text"`
	Year     int32  `bson:"year"`
	Accepted bool   `bson:"accepted"`
}

type legacySample struct {
	ID       int64  `bson:"id"`
	Tag      string `bson:"tag"`
	Text     string `bson:"text"`
	Year     int32  `bson:"year"`
	Accepted bool   `bson:"accepted"`
}

func (item legacySample) asItem() SampleItem {
	return SampleItem{ID: item.ID, Tag: item.Tag, Text: item.Text, Year: item.Year, Accepted: item.Accepted}
}

func (item storedSample) asItem() SampleItem {
	return SampleItem{ID: item.ID, Tag: item.Tag, Text: item.Text, Year: item.Year, Accepted: item.Accepted}
}
