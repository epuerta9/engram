package engram

import (
	"context"
	"sort"
	"strings"
	"sync"
)

// Recency is the DUMB BASELINE: it keeps the last N events per session verbatim
// and "recalls" the most recent ones whose content shares a word with the query.
// No layering, no consolidation, no graph — that's the point. It exists so:
//
//  1. the daemon + pi extension run end-to-end on day one, and
//  2. the bench has a baseline your real memory has to beat.
//
// DO NOT make this smart. Build your GAM-style memory as a NEW type in its own
// file (e.g. core/gam.go) that also satisfies Memory, and swap it in. Then prove
// it beats Recency on the long-horizon bench. That delta is your result.
type Recency struct {
	mu  sync.Mutex
	max int
	ev  map[string][]Event // session → recent events (capped)
}

// NewRecency returns the baseline memory, keeping up to max events per session.
func NewRecency(max int) *Recency {
	if max <= 0 {
		max = 50
	}
	return &Recency{max: max, ev: map[string][]Event{}}
}

func (r *Recency) Record(_ context.Context, e Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := append(r.ev[e.Session], e)
	if len(s) > r.max {
		s = s[len(s)-r.max:]
	}
	r.ev[e.Session] = s
	return nil
}

func (r *Recency) Recall(_ context.Context, q Query) (Recall, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	want := tokenize(q.Text)
	type scored struct {
		it      Item
		recency int
	}
	var hits []scored
	evs := r.ev[q.Session]
	for i, e := range evs {
		overlap := 0
		for w := range tokenize(e.Content) {
			if want[w] {
				overlap++
			}
		}
		if overlap == 0 {
			continue
		}
		hits = append(hits, scored{
			it:      Item{Layer: LayerEpisodic, Text: e.Content, Score: float64(overlap), Sources: []int64{e.Seq}},
			recency: i,
		})
	}
	// best = most word-overlap, ties broken by most recent.
	sort.Slice(hits, func(a, b int) bool {
		if hits[a].it.Score != hits[b].it.Score {
			return hits[a].it.Score > hits[b].it.Score
		}
		return hits[a].recency > hits[b].recency
	})
	var out Recall
	budget := q.Budget
	if budget <= 0 {
		budget = 2000
	}
	for _, h := range hits {
		if budget-len(h.it.Text) < 0 {
			break
		}
		budget -= len(h.it.Text)
		out.Items = append(out.Items, h.it)
	}
	return out, nil
}

func (r *Recency) Stats() map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
	total := 0
	for _, s := range r.ev {
		total += len(s)
	}
	return map[string]any{"impl": "recency-baseline", "sessions": len(r.ev), "events": total}
}

func tokenize(s string) map[string]bool {
	out := map[string]bool{}
	for _, w := range strings.Fields(strings.ToLower(s)) {
		w = strings.Trim(w, ".,!?;:\"'()[]{}")
		if len(w) > 2 {
			out[w] = true
		}
	}
	return out
}
