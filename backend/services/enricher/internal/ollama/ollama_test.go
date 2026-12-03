package ollama

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLabelReadsTopic(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/chat" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":{"content":"{\"topic\":\"Linked Lists\",\"intent\":\"how-to\",\"tone\":\"neutral\",\"has_error\":false}"}}`))
	}))
	defer srv.Close()
	got, err := New(srv.URL, "llama3.2").Label(context.Background(), "How do I reverse a linked list?")
	if err != nil {
		t.Fatal(err)
	}
	if got.Topic != "linked lists" || got.Intent != "how-to" || got.Tone != "neutral" || got.HasError {
		t.Fatalf("fields: %+v", got)
	}
}
