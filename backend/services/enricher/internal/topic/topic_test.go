package topic

import "testing"

func TestParseLabel(t *testing.T) {
	got, err := Parse("```json\n{\"topic\":\"Pandas\",\"intent\":\"how-to\",\"tone\":\"Frustrated\",\"has_error\":false}\n```")
	if err != nil {
		t.Fatal(err)
	}
	if got.Topic != "pandas" || got.Intent != "how-to" || got.Tone != "frustrated" || got.HasError {
		t.Fatalf("fields: %+v", got)
	}
}

func TestParseRepairsLooseJSON(t *testing.T) {
	got, err := Parse(`{topic: "lists", intent: "how-to", tone: "neutral", has_error: false,}`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Topic != "lists" || got.Intent != "how-to" || got.HasError {
		t.Fatalf("fields: %+v", got)
	}
}

func TestParseRepairsEscapedQuotes(t *testing.T) {
	got, err := Parse(`{\"topic\":\"lists\",\"intent\":\"bug\",\"tone\":\"urgent\",\"has_error\":true}`)
	if err != nil {
		t.Fatal(err)
	}
	if got.Intent != "bug" || !got.HasError {
		t.Fatalf("fields: %+v", got)
	}
}

func TestParseRejectsUnknownIntent(t *testing.T) {
	_, err := Parse(`{"topic":"lists","intent":"homework","tone":"neutral","has_error":true}`)
	if err == nil {
		t.Fatal("expected invalid intent")
	}
}

func TestNormalize(t *testing.T) {
	got := Normalize("  \"Memory Management\"\nmore")
	if got != "memory management" {
		t.Fatalf("topic: %q", got)
	}
}

func TestDispositionRetriesOnce(t *testing.T) {
	ack, requeue := Disposition(nil, false)
	if !ack || requeue {
		t.Fatalf("success ack=%v requeue=%v", ack, requeue)
	}
	ack, requeue = Disposition(errSample, false)
	if ack || !requeue {
		t.Fatalf("first failure ack=%v requeue=%v", ack, requeue)
	}
	ack, requeue = Disposition(errSample, true)
	if ack || requeue {
		t.Fatalf("second failure ack=%v requeue=%v", ack, requeue)
	}
}

type sampleError struct{}

func (sampleError) Error() string { return "label failed" }

var errSample = sampleError{}
