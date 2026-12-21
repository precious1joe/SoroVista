package rpc_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/sorotrail/sorovista/internal/rpc"
)

func ExampleNewHTTPClient() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"status":"healthy","latestLedger":42,"oldestLedger":1,"ledgerRetentionWindow":41}}`))
	}))
	defer srv.Close()

	client := rpc.NewHTTPClient(srv.URL, srv.Client())

	health, err := client.GetHealth(context.Background())
	if err != nil {
		fmt.Printf("error: %v\n", err)
		return
	}

	fmt.Printf("status: %s, latest ledger: %d\n", health.Status, health.LatestLedger)
	// Output:
	// status: healthy, latest ledger: 42
}
