// Command bench measures a Memory on long-horizon recall: plant facts early,
// bury them under distractor events, then probe much later and check whether the
// memory surfaces the right thing. It runs in-process against core.Memory — no
// daemon, no pi, no network — so you can iterate fast and `go test`-style.
//
// THE RUNNER IS PLUMBING (mine). WHAT IT MEASURES IS YOURS: extend `scenarios`
// with real long-horizon tasks (or wire AMA-Bench, arXiv 2602.22769), and refine
// scoring beyond "did the needle appear" toward what your GAM-style memory should
// actually be better at (consolidation quality, cross-episode synthesis, conflict
// resolution). The honest delta vs. the baseline is your paper's result table.
package main

import (
	"context"
	"fmt"
	"strings"

	engram "github.com/epuerta9/engram/core"
)

// probe asks a question late in a session and expects `needle` (a substring) to
// appear in the recalled memory.
type probe struct {
	afterSeq int64 // fire the probe once this many events have been recorded
	query    string
	needle   string
}

// scenario is a scripted long-horizon session: a stream of events with probes
// interleaved. distractors pad the haystack so recency alone can't win.
type scenario struct {
	name   string
	events []engram.Event
	probes []probe
}

func main() {
	mems := map[string]engram.Memory{
		// window=20 models a FINITE context budget: the needle planted early is
		// evicted by the distractors, so the baseline forgets — that's the gap.
		"recency-baseline": engram.NewRecency(20),
		// TODO: add yours here, e.g. "gam": engram.NewGAM(...), and watch the gap close.
	}
	for name, mem := range mems {
		fmt.Printf("== %s ==\n", name)
		for _, sc := range scenarios() {
			hit, total := run(mem, sc)
			fmt.Printf("  %-28s recall %d/%d  (%.0f%%)\n", sc.name, hit, total, pct(hit, total))
		}
	}
}

func run(mem engram.Memory, sc scenario) (hit, total int) {
	ctx := context.Background()
	pending := append([]probe(nil), sc.probes...)
	for _, e := range sc.events {
		_ = mem.Record(ctx, e)
		var still []probe
		for _, p := range pending {
			if e.Seq < p.afterSeq {
				still = append(still, p)
				continue
			}
			total++
			rec, _ := mem.Recall(ctx, engram.Query{Session: e.Session, Text: p.query, Budget: 1500})
			if recallContains(rec, p.needle) {
				hit++
			}
		}
		pending = still
	}
	return hit, total
}

func recallContains(r engram.Recall, needle string) bool {
	for _, it := range r.Items {
		if strings.Contains(strings.ToLower(it.Text), strings.ToLower(needle)) {
			return true
		}
	}
	return false
}

func pct(a, b int) float64 {
	if b == 0 {
		return 0
	}
	return float64(a) / float64(b) * 100
}

// scenarios is the seed corpus — ONE deliberately simple long-horizon test so the
// harness runs today. Replace/extend with real ones; this is where the science is.
func scenarios() []scenario {
	const sess = "s1"
	ev := func(seq int64, kind, role, content string) engram.Event {
		return engram.Event{Session: sess, Seq: seq, TimeMS: seq * 1000, Kind: kind, Role: role, Content: content}
	}
	var events []engram.Event
	events = append(events,
		ev(1, "message", "user", "Heads up: our deploy target for this project is prod-eu-west."),
		ev(2, "message", "assistant", "Got it, noting the deploy target."),
	)
	// bury it under 60 distractor turns (recency buffer will forget the needle).
	for i := int64(3); i <= 62; i++ {
		events = append(events, ev(i, "message", "user", fmt.Sprintf("Unrelated chatter number %d about lunch and weather.", i)))
	}
	probes := []probe{
		{afterSeq: 62, query: "where do we deploy this project?", needle: "prod-eu-west"},
	}
	return []scenario{{name: "needle-after-60-distractors", events: events, probes: probes}}
}
