package prom

import (
	"context"
	"encoding/json"
	"net/url"
	"time"
)

// Compare complete label sets in one request. A zero-valued sample is live.
func (c *Client) activeSeries(ctx context.Context, selector string) map[string]bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	data, _, err := c.getOnce(ctx, "/api/v1/query", url.Values{"query": {selector}})
	var v struct {
		ResultType string
		Result     []Sample
	}
	if err != nil || json.Unmarshal(data, &v) != nil || v.ResultType != "vector" || v.Result == nil {
		return nil
	}
	active := make(map[string]bool, len(v.Result))
	for _, s := range v.Result {
		if s.Metric == nil {
			return nil
		}
		active[formatLabels(s.Metric)] = true
	}
	return active
}

// A raw range selector preserves actual sample times across series.
func (c *Client) lastSeen(ctx context.Context, selector string) string {
	const known = "Metric is indexed. No current samples for this selector. "
	data, _, err := c.getOnce(ctx, "/api/v1/query", url.Values{"query": {selector + "[1h]"}})
	type point [2]json.RawMessage
	var m struct {
		ResultType string
		Result     []struct{ Values, Histograms []point }
	}
	if err != nil || json.Unmarshal(data, &m) != nil || m.ResultType != "matrix" || m.Result == nil {
		return known + "Last seen unknown.\n"
	}
	var latest float64
	for _, s := range m.Result {
		for _, points := range [][]point{s.Values, s.Histograms} {
			if len(points) == 0 {
				continue
			}
			var ts float64
			if json.Unmarshal(points[len(points)-1][0], &ts) != nil {
				return known + "Last seen unknown.\n"
			}
			latest = max(latest, ts)
		}
	}
	if latest == 0 {
		return known + "No matching samples in the past hour.\n"
	}
	return known + "Last seen: " + time.Unix(int64(latest), 0).UTC().Format(time.RFC3339) + "\n"
}
