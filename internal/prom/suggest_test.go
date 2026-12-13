package prom

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetricHints(t *testing.T) {
	const typo = "http_request_duratoin_seconds"
	const real = "http_request_duration_seconds"
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/label/__name__/values", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":["http_request_duration_seconds","up","abc3","abc2","abc2","abc1","abc4"]}`)
	})
	mux.HandleFunc("/api/v1/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":[]}`)
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[]}}`)
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	c := New(s.URL)
	ctx := context.Background()
	for _, call := range []func(context.Context, string) (string, error){
		c.Query, c.Series, func(ctx context.Context, expr string) (string, error) { return c.QueryRange(ctx, expr, 5, "15s") },
	} {
		for _, expr := range []string{typo, typo + `{job="api"}`} {
			got, err := call(ctx, expr)
			if err != nil || !strings.Contains(got, "Did you mean: "+real+"?") {
				t.Errorf("%s: %q, %v", expr, got, err)
			}
		}
	}
	for _, expr := range []string{"abc1", "sum(abc0)", `abc2{job="missing"}`, "unrelated"} {
		if got := c.metricHint(ctx, expr); got != "" {
			t.Errorf("%s: %q", expr, got)
		}
	}
	if got := c.metricHint(ctx, "abc0"); got != "Did you mean: abc1, abc2, abc3?\n" {
		t.Error(got)
	}
}

func TestHintFailurePreservesQuery(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/query", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[]}}`)
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	got, err := New(s.URL).Query(context.Background(), "missing")
	if err != nil || got != "query: missing\nresultType: vector, 0 series\n" {
		t.Fatal(got, err)
	}
}
