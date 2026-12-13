package prom

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmptyInstant(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/label/__name__/values", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":["up","old","failed"]}`)
	})
	mux.HandleFunc("/api/v1/query", func(w http.ResponseWriter, r *http.Request) {
		switch r.FormValue("query") {
		case `up{job="node"}[1h]`:
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"matrix","result":[{"values":[[100,"1"],[200,"0"]]},{"values":[[150,"1"]]}]}}`)
		case "old[1h]":
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"matrix","result":[]}}`)
		case "failed[1h]":
			http.Error(w, "down", 503)
		default:
			fmt.Fprint(w, `{"status":"success","data":{"resultType":"vector","result":[]}}`)
		}
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	c := New(s.URL)
	for expr, want := range map[string]string{
		`up{job="node"}`: "Last seen: 1970-01-01T00:03:20Z",
		"old":            "No matching samples in the past hour",
		"failed":         "Last seen unknown",
		"missing":        "absent from the name index",
	} {
		got, err := c.Query(context.Background(), expr)
		if err != nil || !strings.Contains(got, want) {
			t.Errorf("%s: %s %v", expr, got, err)
		}
	}
}

func TestDiscoveryLookupFailure(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/series", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"status":"success","data":[{"__name__":"up"}]}`)
	})
	s := httptest.NewServer(mux)
	defer s.Close()
	got, err := New(s.URL).Series(context.Background(), "up")
	if err != nil || !strings.Contains(got, "freshness unknown") {
		t.Fatal(got, err)
	}
}
