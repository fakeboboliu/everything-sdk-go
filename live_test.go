package everything

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestLiveQuery(t *testing.T) {
	if os.Getenv("EVERYTHING_SDK_GO_LIVE") != "1" {
		t.Skip("set EVERYTHING_SDK_GO_LIVE=1 to run against a live Everything process")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	opts := DefaultQueryOptions
	opts.MaxResults = 1
	results, err := Query(ctx, "", &opts)
	if err != nil {
		t.Fatal(err)
	}
	if results.Len() > 1 {
		t.Fatalf("got %d results, want at most 1", results.Len())
	}
}
