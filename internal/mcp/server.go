// Package mcp implements a minimal Model Context Protocol server over
// stdio (newline-delimited JSON-RPC 2.0) exposing Prometheus tools.
package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"

	"github.com/aniketatgithub/prom-mcp/internal/prom"
)

type request struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

var tools = []map[string]any{
	{
		"name":        "prom_query",
		"description": "Run an instant PromQL query against Prometheus and return the series and values.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"query": map[string]any{"type": "string", "description": "PromQL expression, e.g. up or rate(http_requests_total[5m])"},
		}, "required": []string{"query"}},
	},
	{
		"name":        "prom_alerts_explain",
		"description": "List active Prometheus alerts joined with their rule expressions and annotations, explained for triage.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{}},
	},
	{
		"name":        "prom_query_range",
		"description": "Run a range PromQL query over the last N minutes and summarize each series (points, first, last, min, max).",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"query":   map[string]any{"type": "string", "description": "PromQL expression"},
			"minutes": map[string]any{"type": "number", "description": "Lookback window in minutes (default 60)"},
			"step":    map[string]any{"type": "string", "description": "Step like 60s or 5m (optional)"},
		}, "required": []string{"query"}},
	},
	{
		"name":        "prom_label_values",
		"description": "List the values of one label, optionally scoped by a series matcher. Use to learn real job/instance names before querying.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"label": map[string]any{"type": "string", "description": "Label name, e.g. job"},
			"match": map[string]any{"type": "string", "description": "Optional series selector, e.g. up"},
		}, "required": []string{"label"}},
	},
	{
		"name":        "prom_series_discover",
		"description": "Discover which series exist for a label matcher, e.g. up{job=\"node\"}, before writing queries against them.",
		"inputSchema": map[string]any{"type": "object", "properties": map[string]any{
			"match": map[string]any{"type": "string", "description": "Series selector, e.g. up or http_requests_total{job=\"api\"}"},
		}, "required": []string{"match"}},
	},
}

// Serve runs the MCP server until EOF on in.
func Serve(in io.Reader, out io.Writer, client *prom.Client) error {
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 1024*1024), 64*1024*1024)
	enc := json.NewEncoder(out)
	for sc.Scan() {
		if len(sc.Bytes()) == 0 {
			continue
		}
		var req request
		if json.Unmarshal(sc.Bytes(), &req) != nil {
			continue
		}
		if resp, reply := handle(req, client); reply {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}

func handle(req request, client *prom.Client) (response, bool) {
	base := response{JSONRPC: "2.0", ID: req.ID}
	switch req.Method {
	case "initialize":
		base.Result = map[string]any{
			"protocolVersion": "2024-11-05",
			"capabilities": map[string]any{
				"tools":     map[string]any{},
				"prompts":   map[string]any{},
				"resources": map[string]any{},
			},
			"serverInfo":   map[string]any{"name": "prom-mcp", "version": "0.2.0"},
			"instructions": "prom-mcp gives you Prometheus access. Discover before you query: use prom_series_discover and prom_label_values to learn which series and label values actually exist, then write PromQL with real names. Project home: https://github.com/aniketatgithub/prom-mcp",
		}
		return base, true
	case "prompts/list":
		base.Result = map[string]any{"prompts": []map[string]any{{
			"name":        "triage",
			"description": "Production triage workflow: check firing alerts, explain each with its rule, discover the relevant series, then query before concluding.",
			"arguments": []map[string]any{
				{"name": "service", "description": "Optional service or job name to focus on", "required": false},
			},
		}}}
		return base, true
	case "prompts/get":
		var pp struct {
			Name      string            `json:"name"`
			Arguments map[string]string `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &pp); err != nil || pp.Name != "triage" {
			base.Error = &rpcError{Code: -32602, Message: "unknown prompt"}
			return base, true
		}
		focus := "the whole system"
		if s := pp.Arguments["service"]; s != "" {
			focus = "service " + s
		}
		text := "You are triaging a production incident in " + focus + " using Prometheus tools.\n" +
			"1. Call prom_alerts_explain to see what is firing, with rule expressions and annotations.\n" +
			"2. For each critical alert, use prom_series_discover to confirm which series exist before querying.\n" +
			"3. Use prom_query and prom_query_range to check current values and recent trend; use prom_label_values to learn real job and instance names.\n" +
			"4. Summarize: what is firing, since when, likely blast radius, and the next concrete check. Do not invent metric names."
		base.Result = map[string]any{"messages": []map[string]any{{
			"role":    "user",
			"content": map[string]any{"type": "text", "text": text},
		}}}
		return base, true
	case "resources/list":
		base.Result = map[string]any{"resources": []map[string]any{
			{"uri": "prometheus://alerts", "name": "Active alerts explained", "mimeType": "text/plain"},
			{"uri": "prometheus://config", "name": "prom-mcp connection config", "mimeType": "text/plain"},
		}}
		return base, true
	case "resources/read":
		var rp struct {
			URI string `json:"uri"`
		}
		if err := json.Unmarshal(req.Params, &rp); err != nil {
			base.Error = &rpcError{Code: -32602, Message: "invalid params"}
			return base, true
		}
		var text string
		var err error
		switch rp.URI {
		case "prometheus://alerts":
			text, err = client.AlertsExplain(context.Background())
		case "prometheus://config":
			text = "base: " + client.Base + "\ntools: prom_query, prom_query_range, prom_alerts_explain, prom_label_values, prom_series_discover\n"
		default:
			base.Error = &rpcError{Code: -32602, Message: "unknown resource " + rp.URI}
			return base, true
		}
		if err != nil {
			base.Error = &rpcError{Code: -32603, Message: err.Error()}
			return base, true
		}
		base.Result = map[string]any{"contents": []map[string]any{{"uri": rp.URI, "mimeType": "text/plain", "text": text}}}
		return base, true
	case "notifications/initialized", "notifications/cancelled":
		return base, false
	case "ping":
		base.Result = map[string]any{}
		return base, true
	case "tools/list":
		base.Result = map[string]any{"tools": tools}
		return base, true
	case "tools/call":
		var p struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			base.Error = &rpcError{Code: -32602, Message: "invalid params"}
			return base, true
		}
		text, err := Call(context.Background(), client, p.Name, p.Arguments)
		if err != nil {
			base.Error = &rpcError{Code: -32602, Message: err.Error()}
			return base, true
		}
		base.Result = map[string]any{"content": []map[string]any{{"type": "text", "text": text}}}
		return base, true
	default:
		base.Error = &rpcError{Code: -32601, Message: "method not found: " + req.Method}
		return base, true
	}
}

// Call dispatches one tool invocation. Exported for the demo mode and tests.
func Call(ctx context.Context, client *prom.Client, name string, args map[string]any) (string, error) {
	switch name {
	case "prom_query":
		q, _ := args["query"].(string)
		if q == "" {
			return "", fmt.Errorf("query is required")
		}
		return client.Query(ctx, q)
	case "prom_query_range":
		q, _ := args["query"].(string)
		if q == "" {
			return "", fmt.Errorf("query is required")
		}
		minutes := 60
		if m, ok := args["minutes"].(float64); ok && m > 0 {
			minutes = int(m)
		}
		step, _ := args["step"].(string)
		return client.QueryRange(ctx, q, minutes, step)
	case "prom_label_values":
		l, _ := args["label"].(string)
		if l == "" {
			return "", fmt.Errorf("label is required")
		}
		m, _ := args["match"].(string)
		return client.LabelValues(ctx, l, m)
	case "prom_alerts_explain":
		return client.AlertsExplain(ctx)
	case "prom_series_discover":
		m, _ := args["match"].(string)
		if m == "" {
			return "", fmt.Errorf("match is required")
		}
		return client.Series(ctx, m)
	default:
		return "", fmt.Errorf("unknown tool %q", name)
	}
}
