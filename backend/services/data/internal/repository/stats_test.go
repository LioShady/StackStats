package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func TestApplyIsIdempotent(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	uri := os.Getenv("STATS_TEST_MONGO")
	if uri == "" {
		t.Skip("STATS_TEST_MONGO is not set")
	}
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		t.Skip(err)
	}
	if err := client.Ping(ctx, nil); err != nil {
		t.Skip(err)
	}
	db := client.Database("stack_ingest_test")
	t.Cleanup(func() {
		_ = db.Drop(context.Background())
		_ = client.Disconnect(context.Background())
	})
	stats := NewStats(db)
	if err := stats.EnsureIndexes(ctx); err != nil {
		t.Fatal(err)
	}
	first := Batch{
		File: "posts", StartOffset: 0, EndOffset: 100,
		Questions: []Question{{Year: 2008, OwnerUserID: 7, Accepted: true, Tags: []string{"go"}}},
	}
	if err := stats.Apply(ctx, first); err != nil {
		t.Fatal(err)
	}
	if err := stats.Apply(ctx, first); err != nil {
		t.Fatal(err)
	}
	activity, err := stats.Activity(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(activity) != 1 || activity[0].Users != 1 {
		t.Fatalf("activity after retry: %+v", activity)
	}
	if off, err := stats.Checkpoint(ctx, "posts"); err != nil || off != 100 {
		t.Fatalf("checkpoint %d err %v", off, err)
	}
	second := Batch{
		File: "posts", StartOffset: 100, EndOffset: 200,
		Questions: []Question{{Year: 2008, OwnerUserID: 7, Accepted: false, Tags: []string{"go"}}},
	}
	if err := stats.Apply(ctx, second); err != nil {
		t.Fatal(err)
	}
	activity, err = stats.Activity(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(activity) != 1 || activity[0].Users != 1 {
		t.Fatalf("author counted twice: %+v", activity)
	}
	tags, err := stats.TechnologyPopularity(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tags) != 1 || tags[0].Count != 2 || tags[0].Tag != "go" {
		t.Fatalf("tags: %+v", tags)
	}
	resolved, err := stats.ResolvedQuestions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(resolved) != 1 || resolved[0].Percentage != 50 {
		t.Fatalf("resolved: %+v", resolved)
	}
}

func TestDeltaFromCountsTagsAndDistinctAuthors(t *testing.T) {
	delta := deltaFrom([]Question{
		{Year: 2008, OwnerUserID: 7, Accepted: true, Tags: []string{"go", "sql"}},
		{Year: 2008, OwnerUserID: 7, Accepted: false, Tags: []string{"go"}},
		{Year: 2009, OwnerUserID: 0, Accepted: false, Tags: []string{"go"}},
	})
	go2008 := delta.tags[tagKey{tag: "go", year: 2008}]
	if go2008.questions != 2 || go2008.resolved != 1 {
		t.Fatalf("go 2008: %+v", go2008)
	}
	sql := delta.tags[tagKey{tag: "sql", year: 2008}]
	if sql.questions != 1 || sql.resolved != 1 {
		t.Fatalf("sql 2008: %+v", sql)
	}
	if _, ok := delta.authors[2008][7]; !ok {
		t.Fatal("missing author 7")
	}
	if len(delta.authors[2008]) != 1 {
		t.Fatalf("authors: %d", len(delta.authors[2008]))
	}
	if _, ok := delta.authors[2009]; ok {
		t.Fatal("anonymous question counted an author")
	}
}
