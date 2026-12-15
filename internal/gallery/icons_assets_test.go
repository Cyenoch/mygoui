package gallery

import (
	"context"
	"crypto/sha256"
	"fmt"
	"testing"
	"time"
)

func TestModelIntegrityAndCancellation(t *testing.T) {
	isolateAssetCache(t)
	valid := []byte("trained model")
	digest := fmt.Sprintf("%x", sha256.Sum256(valid))
	key := "asset." + digest
	if err := cacheWrite(key, cacheBytes([]byte("old model"), time.Now())); err != nil {
		t.Fatal(err)
	}
	api := iconAPI{get: func(context.Context, string, int) (webResponse, error) {
		return webResponse{status: 200, body: []byte("wrong model")}, nil
	}}
	if _, err := api.asset(t.Context(), "v2/model.bin", digest); err == nil {
		t.Fatal("accepted wrong model")
	}
	ctx, cancel := context.WithCancel(t.Context())
	api.get = func(context.Context, string, int) (webResponse, error) {
		cancel()
		return webResponse{status: 200, body: valid}, nil
	}
	if _, err := api.asset(ctx, "v2/model.bin", digest); err == nil {
		t.Fatal("accepted stale fetch")
	}
	calls := 0
	api.get = func(context.Context, string, int) (webResponse, error) {
		calls++
		return webResponse{status: 200, body: valid}, nil
	}
	for range 2 {
		if data, err := api.asset(t.Context(), "v2/model.bin", digest); err != nil || string(data) != string(valid) {
			t.Fatal(err)
		}
	}
	if calls != 1 {
		t.Fatalf("got %d network requests after cancellation", calls)
	}
}
