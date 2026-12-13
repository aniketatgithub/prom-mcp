package prom

import (
	"context"
	"encoding/json"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Only suggest replacements for a single metric, never a PromQL expression.
var simpleSelector = regexp.MustCompile(`^([a-zA-Z_:][a-zA-Z0-9_:]*)(\{[^{}]*\})?$`)

func (c *Client) metricHint(ctx context.Context, expr string) string {
	return c.lookupMetric(ctx, expr, false)
}

func (c *Client) emptyInstant(ctx context.Context, expr string) string {
	return c.lookupMetric(ctx, expr, true)
}

func (c *Client) lookupMetric(ctx context.Context, expr string, instant bool) string {
	match := simpleSelector.FindStringSubmatch(strings.TrimSpace(expr))
	if match == nil || len(match[1]) > 256 {
		return ""
	}
	name := match[1]
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	data, _, err := c.getOnce(ctx, "/api/v1/label/__name__/values", nil)
	var names []string
	if err != nil || json.Unmarshal(data, &names) != nil || names == nil {
		return ""
	}
	type candidate struct {
		name     string
		distance int
	}
	var best []candidate
	for _, other := range names {
		if name == other {
			if instant {
				return c.lastSeen(ctx, strings.TrimSpace(expr))
			}
			return ""
		}
		if ctx.Err() != nil {
			return ""
		}
		d := editDistance(name, other)
		if d > 3 || d >= len(name) {
			continue
		}
		i := sort.Search(len(best), func(i int) bool {
			return best[i].distance > d || (best[i].distance == d && best[i].name >= other)
		})
		if i >= 3 || (i < len(best) && best[i].name == other) {
			continue
		}
		best = append(best, candidate{})
		copy(best[i+1:], best[i:])
		best[i] = candidate{other, d}
		best = best[:min(len(best), 3)]
	}
	prefix := ""
	if instant {
		prefix = "Metric absent from the name index.\n"
	}
	if len(best) == 0 {
		return prefix
	}
	var suggestions []string
	for _, item := range best {
		suggestions = append(suggestions, item.name)
	}
	return prefix + "Did you mean: " + strings.Join(suggestions, ", ") + "?\n"
}

// editDistance computes Levenshtein distance, returning 4 for distances above 3.
func editDistance(a, b string) int {
	if len(a) > len(b)+3 || len(b) > len(a)+3 {
		return 4
	}
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 0; i < len(a); i++ {
		prev := row[0]
		row[0] = i + 1
		low := row[0]
		for j := 0; j < len(b); j++ {
			cost := 0
			if a[i] != b[j] {
				cost = 1
			}
			next := min(row[j]+1, row[j+1]+1, prev+cost)
			prev, row[j+1] = row[j+1], next
			low = min(low, next)
		}
		if low > 3 {
			return 4
		}
	}
	return min(row[len(b)], 4)
}
