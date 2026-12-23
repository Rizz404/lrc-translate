package openaicompat

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmbedKeepsTheOrderAcrossBatches(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct{ Input []string }
		json.NewDecoder(r.Body).Decode(&req)
		calls++
		var data []map[string]any
		for i := len(req.Input) - 1; i >= 0; i-- { // out of order on purpose
			data = append(data, map[string]any{"index": i, "embedding": []float32{float32(len(req.Input[i]))}})
		}
		json.NewEncoder(w).Encode(map[string]any{"data": data})
	}))
	defer srv.Close()

	inputs := make([]string, embedBatch+1)
	for i := range inputs {
		inputs[i] = strings.Repeat("x", i%5+1)
	}
	got, err := New(srv.URL, "", "m").Embed(context.Background(), inputs)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || len(got) != len(inputs) || got[1][0] != 2 || got[embedBatch][0] != float32(embedBatch%5+1) {
		t.Errorf("calls=%d len=%d", calls, len(got))
	}
}

func TestEmbedErrorLeavesOutTheResponseBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"error":{"message":"a private lyric","code":"bad_input"}}`))
	}))
	defer srv.Close()

	_, err := New(srv.URL, "", "m").Embed(context.Background(), []string{"a private lyric"})
	if err == nil || strings.Contains(err.Error(), "a private lyric") || !strings.Contains(err.Error(), "bad_input") {
		t.Errorf("err = %v", err)
	}
}
