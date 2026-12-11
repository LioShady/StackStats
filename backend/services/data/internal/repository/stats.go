package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	topTags        = 8
	catalogTags    = 40
	yearlyTagLimit = 5
)

type Question struct {
	Year        int32
	OwnerUserID int64
	Accepted    bool
	Tags        []string
}

type Batch struct {
	File        string
	StartOffset int64
	EndOffset   int64
	Questions   []Question
}

type YearCount struct {
	Year  int32
	Users int64
}

type TagYearCount struct {
	Year  int32
	Tag   string
	Count int64
}

type TagShare struct {
	Tag        string
	Percentage float64
}

type Stats struct {
	client       *mongo.Client
	batches      *mongo.Collection
	checkpoints  *mongo.Collection
	tagYears     *mongo.Collection
	authorYears  *mongo.Collection
	authorCounts *mongo.Collection
	samples      *mongo.Collection
	sampleItems  *mongo.Collection
	labels       *mongo.Collection
}

func NewStats(db *mongo.Database) *Stats {
	return &Stats{
		client:       db.Client(),
		batches:      db.Collection("ingest_batches"),
		checkpoints:  db.Collection("checkpoints"),
		tagYears:     db.Collection("tag_years"),
		authorYears:  db.Collection("author_years"),
		authorCounts: db.Collection("author_counts"),
		samples:      db.Collection("semantic_sample"),
		sampleItems:  db.Collection("semantic_sample_items"),
		labels:       db.Collection("semantic_labels"),
	}
}

func (s *Stats) EnsureIndexes(ctx context.Context) error {
	_, err := s.tagYears.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tag", Value: 1}, {Key: "year", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("tag year index: %w", err)
	}
	_, err = s.authorYears.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "year", Value: 1}, {Key: "user", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return fmt.Errorf("author index: %w", err)
	}
	_, err = s.sampleItems.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys: bson.D{{Key: "file", Value: 1}},
	})
	if err != nil {
		return fmt.Errorf("sample item index: %w", err)
	}
	return nil
}

func (s *Stats) Checkpoint(ctx context.Context, file string) (int64, error) {
	var doc struct {
		Offset int64 `bson:"offset"`
	}
	err := s.checkpoints.FindOne(ctx, bson.M{"_id": file}).Decode(&doc)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return 0, nil
	}
	if err != nil {
		return 0, err
	}
	return doc.Offset, nil
}

func (s *Stats) Apply(ctx context.Context, batch Batch) error {
	if batch.File == "" || batch.EndOffset < batch.StartOffset {
		return fmt.Errorf("invalid batch")
	}
	session, err := s.client.StartSession()
	if err != nil {
		return err
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (any, error) {
		id := fmt.Sprintf("%s:%d", batch.File, batch.StartOffset)
		err := s.batches.FindOne(sc, bson.M{"_id": id}).Err()
		if err == nil {
			return nil, nil
		}
		if !errors.Is(err, mongo.ErrNoDocuments) {
			return nil, err
		}
		if err := s.writeDelta(sc, deltaFrom(batch.Questions)); err != nil {
			return nil, err
		}
		if _, err := s.batches.InsertOne(sc, bson.M{"_id": id, "end": batch.EndOffset}); err != nil {
			return nil, err
		}
		_, err = s.checkpoints.UpdateOne(sc,
			bson.M{"_id": batch.File},
			bson.M{"$max": bson.M{"offset": batch.EndOffset}},
			options.Update().SetUpsert(true),
		)
		return nil, err
	})
	return err
}

func (s *Stats) Activity(ctx context.Context) ([]YearCount, error) {
	cur, err := s.authorCounts.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "_id", Value: 1}}))
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []YearCount
	for cur.Next(ctx) {
		var doc struct {
			Year  int32 `bson:"_id"`
			Users int64 `bson:"users"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, YearCount{Year: doc.Year, Users: doc.Users})
	}
	return out, cur.Err()
}

func (s *Stats) TechnologyPopularity(ctx context.Context) ([]TagYearCount, error) {
	top, err := s.rankTags(ctx, topTags)
	if err != nil || len(top) == 0 {
		return nil, err
	}
	names := make([]string, len(top))
	for i, tag := range top {
		names[i] = tag.Tag
	}
	cur, err := s.tagYears.Find(ctx,
		bson.M{"tag": bson.M{"$in": names}},
		options.Find().SetSort(bson.D{{Key: "year", Value: 1}, {Key: "tag", Value: 1}}),
	)
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []TagYearCount
	for cur.Next(ctx) {
		var doc struct {
			Tag       string `bson:"tag"`
			Year      int32  `bson:"year"`
			Questions int64  `bson:"questions"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, TagYearCount{Year: doc.Year, Tag: doc.Tag, Count: doc.Questions})
	}
	return out, cur.Err()
}

func (s *Stats) ResolvedQuestions(ctx context.Context) ([]TagShare, error) {
	top, err := s.rankTags(ctx, topTags)
	if err != nil || len(top) == 0 {
		return nil, err
	}
	out := make([]TagShare, 0, len(top))
	for _, tag := range top {
		if tag.Questions == 0 {
			continue
		}
		out = append(out, TagShare{Tag: tag.Tag, Percentage: share(tag.Resolved, tag.Questions)})
	}
	return out, nil
}

type TagStat struct {
	Tag       string
	Questions int64
	Accepted  float64
}

func (s *Stats) TagCatalog(ctx context.Context) ([]TagStat, error) {
	rows, err := s.rankTags(ctx, catalogTags)
	if err != nil {
		return nil, err
	}
	out := make([]TagStat, 0, len(rows))
	for _, row := range rows {
		out = append(out, TagStat{
			Tag:       row.Tag,
			Questions: row.Questions,
			Accepted:  share(row.Resolved, row.Questions),
		})
	}
	return out, nil
}

type YearTag struct {
	Year      int32
	Rank      int32
	Tag       string
	Questions int64
	Accepted  float64
}

func (s *Stats) YearlyTopTags(ctx context.Context) ([]YearTag, error) {
	cur, err := s.tagYears.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$year"},
			{Key: "tags", Value: bson.D{{Key: "$topN", Value: bson.D{
				{Key: "n", Value: yearlyTagLimit},
				{Key: "sortBy", Value: bson.D{{Key: "questions", Value: -1}, {Key: "tag", Value: 1}}},
				{Key: "output", Value: bson.D{
					{Key: "tag", Value: "$tag"},
					{Key: "questions", Value: "$questions"},
					{Key: "resolved", Value: "$resolved"},
				}},
			}}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
		bson.D{{Key: "$unwind", Value: bson.D{
			{Key: "path", Value: "$tags"},
			{Key: "includeArrayIndex", Value: "rank"},
		}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []YearTag
	for cur.Next(ctx) {
		var doc struct {
			Year int32 `bson:"_id"`
			Rank int64 `bson:"rank"`
			Tags struct {
				Tag       string `bson:"tag"`
				Questions int64  `bson:"questions"`
				Resolved  int64  `bson:"resolved"`
			} `bson:"tags"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, YearTag{
			Year:      doc.Year,
			Rank:      int32(doc.Rank) + 1,
			Tag:       doc.Tags.Tag,
			Questions: doc.Tags.Questions,
			Accepted:  share(doc.Tags.Resolved, doc.Tags.Questions),
		})
	}
	return out, cur.Err()
}

type YearLedgerRow struct {
	Year             int32
	Authors          int64
	Mentions         int64
	DistinctTags     int64
	LeadingTag       string
	LeadingQuestions int64
}

func (s *Stats) YearLedger(ctx context.Context) ([]YearLedgerRow, error) {
	authors, err := s.Activity(ctx)
	if err != nil {
		return nil, err
	}
	cur, err := s.tagYears.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$year"},
			{Key: "mentions", Value: bson.D{{Key: "$sum", Value: "$questions"}}},
			{Key: "tags", Value: bson.D{{Key: "$sum", Value: 1}}},
			{Key: "leader", Value: bson.D{{Key: "$top", Value: bson.D{
				{Key: "sortBy", Value: bson.D{{Key: "questions", Value: -1}, {Key: "tag", Value: 1}}},
				{Key: "output", Value: bson.D{{Key: "tag", Value: "$tag"}, {Key: "questions", Value: "$questions"}}},
			}}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)

	rows := map[int32]*YearLedgerRow{}
	var years []int32
	touch := func(year int32) *YearLedgerRow {
		row, ok := rows[year]
		if ok {
			return row
		}
		row = &YearLedgerRow{Year: year}
		rows[year] = row
		years = append(years, year)
		return row
	}
	for _, author := range authors {
		touch(author.Year).Authors = author.Users
	}
	for cur.Next(ctx) {
		var doc struct {
			Year     int32 `bson:"_id"`
			Mentions int64 `bson:"mentions"`
			Tags     int64 `bson:"tags"`
			Leader   struct {
				Tag       string `bson:"tag"`
				Questions int64  `bson:"questions"`
			} `bson:"leader"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		row := touch(doc.Year)
		row.Mentions = doc.Mentions
		row.DistinctTags = doc.Tags
		row.LeadingTag = doc.Leader.Tag
		row.LeadingQuestions = doc.Leader.Questions
	}
	if err := cur.Err(); err != nil {
		return nil, err
	}
	sort.Slice(years, func(i, j int) bool { return years[i] < years[j] })
	out := make([]YearLedgerRow, len(years))
	for i, year := range years {
		out[i] = *rows[year]
	}
	return out, nil
}

type YearShare struct {
	Year       int32
	Questions  int64
	Percentage float64
}

func (s *Stats) ResolvedByYear(ctx context.Context) ([]YearShare, error) {
	cur, err := s.tagYears.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$year"},
			{Key: "questions", Value: bson.D{{Key: "$sum", Value: "$questions"}}},
			{Key: "resolved", Value: bson.D{{Key: "$sum", Value: "$resolved"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "_id", Value: 1}}}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []YearShare
	for cur.Next(ctx) {
		var doc struct {
			Year      int32 `bson:"_id"`
			Questions int64 `bson:"questions"`
			Resolved  int64 `bson:"resolved"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, YearShare{
			Year:       doc.Year,
			Questions:  doc.Questions,
			Percentage: share(doc.Resolved, doc.Questions),
		})
	}
	return out, cur.Err()
}

func share(part, total int64) float64 {
	if total == 0 {
		return 0
	}
	return math.Round(float64(part)/float64(total)*1000) / 10
}

type tagTotal struct {
	Tag       string
	Questions int64
	Resolved  int64
}

func (s *Stats) rankTags(ctx context.Context, limit int) ([]tagTotal, error) {
	cur, err := s.tagYears.Aggregate(ctx, mongo.Pipeline{
		bson.D{{Key: "$group", Value: bson.D{
			{Key: "_id", Value: "$tag"},
			{Key: "questions", Value: bson.D{{Key: "$sum", Value: "$questions"}}},
			{Key: "resolved", Value: bson.D{{Key: "$sum", Value: "$resolved"}}},
		}}},
		bson.D{{Key: "$sort", Value: bson.D{{Key: "questions", Value: -1}, {Key: "_id", Value: 1}}}},
		bson.D{{Key: "$limit", Value: limit}},
	})
	if err != nil {
		return nil, err
	}
	defer cur.Close(ctx)
	var out []tagTotal
	for cur.Next(ctx) {
		var doc struct {
			Tag       string `bson:"_id"`
			Questions int64  `bson:"questions"`
			Resolved  int64  `bson:"resolved"`
		}
		if err := cur.Decode(&doc); err != nil {
			return nil, err
		}
		out = append(out, tagTotal{Tag: doc.Tag, Questions: doc.Questions, Resolved: doc.Resolved})
	}
	return out, cur.Err()
}

type tagKey struct {
	tag  string
	year int32
}

type tagVal struct {
	questions int64
	resolved  int64
}

type counted struct {
	tags    map[tagKey]tagVal
	authors map[int32]map[int64]struct{}
}

func deltaFrom(questions []Question) counted {
	out := counted{
		tags:    map[tagKey]tagVal{},
		authors: map[int32]map[int64]struct{}{},
	}
	for _, q := range questions {
		if q.Year == 0 {
			continue
		}
		for _, tag := range q.Tags {
			if tag == "" {
				continue
			}
			key := tagKey{tag: tag, year: q.Year}
			val := out.tags[key]
			val.questions++
			if q.Accepted {
				val.resolved++
			}
			out.tags[key] = val
		}
		if q.OwnerUserID > 0 {
			users := out.authors[q.Year]
			if users == nil {
				users = map[int64]struct{}{}
				out.authors[q.Year] = users
			}
			users[q.OwnerUserID] = struct{}{}
		}
	}
	return out
}

func (s *Stats) writeDelta(ctx context.Context, delta counted) error {
	if len(delta.tags) > 0 {
		models := make([]mongo.WriteModel, 0, len(delta.tags))
		for key, val := range delta.tags {
			models = append(models, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"tag": key.tag, "year": key.year}).
				SetUpdate(bson.M{"$inc": bson.M{"questions": val.questions, "resolved": val.resolved}}).
				SetUpsert(true))
		}
		if _, err := s.tagYears.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(true)); err != nil {
			return err
		}
	}
	if len(delta.authors) == 0 {
		return nil
	}
	models := make([]mongo.WriteModel, 0)
	years := make([]int32, 0)
	for year, users := range delta.authors {
		for user := range users {
			years = append(years, year)
			models = append(models, mongo.NewUpdateOneModel().
				SetFilter(bson.M{"year": year, "user": user}).
				SetUpdate(bson.M{"$setOnInsert": bson.M{"year": year, "user": user}}).
				SetUpsert(true))
		}
	}
	res, err := s.authorYears.BulkWrite(ctx, models, options.BulkWrite().SetOrdered(true))
	if err != nil {
		return err
	}
	fresh := map[int32]int64{}
	for idx := range res.UpsertedIDs {
		if int(idx) < 0 || int(idx) >= len(years) {
			continue
		}
		fresh[years[int(idx)]]++
	}
	for year, n := range fresh {
		_, err := s.authorCounts.UpdateOne(ctx,
			bson.M{"_id": year},
			bson.M{"$inc": bson.M{"users": n}},
			options.Update().SetUpsert(true),
		)
		if err != nil {
			return err
		}
	}
	return nil
}
