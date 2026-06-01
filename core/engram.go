// Package engram is an event-driven, layered agent-memory core — a Go take on
// GAM-style hierarchical agentic memory (arXiv 2604.12285): raw episodic events
// are buffered, an event-triggered consolidation phase distills them into higher
// layers (semantic / core), and Recall returns the most relevant slice to inject
// before the next turn.
//
// ┌─────────────────────────────────────────────────────────────────────────┐
// │  THIS FILE IS THE CONTRACT (the boundary). The MECHANISM is yours.        │
// │  cmd/engramd (the daemon) and cmd/bench (the eval) talk to a Memory.      │
// │  baseline.go ships a deliberately-dumb recency Memory so the whole thing  │
// │  runs end-to-end today. Your job: build a Memory that BEATS it on the     │
// │  long-horizon bench — the layering, the consolidation, the graph. That    │
// │  is the research, and it's the part you hand-roll.                        │
// └─────────────────────────────────────────────────────────────────────────┘
package engram

import "context"

// Layer names a tier of memory. GAM/HiMem-style systems stratify; that stratify
// step is exactly where your event-driven decomposition lives.
type Layer string

const (
	LayerEpisodic Layer = "episodic" // raw, time-stamped events (the buffer / event log)
	LayerSemantic Layer = "semantic" // consolidated facts/knowledge distilled from episodes
	LayerCore     Layer = "core"     // durable task understanding, rules, goals
)

// Event is something that happened in an agent's life — a turn, a tool call, an
// observation. The episodic raw material; append-only. Time is passed in (not
// read from the clock) so a run is deterministically replayable for the bench.
type Event struct {
	Session string            `json:"session"`
	Seq     int64             `json:"seq"`    // monotonic within a session
	TimeMS  int64             `json:"timeMs"` // unix millis, supplied by the caller
	Kind    string            `json:"kind"`   // message | tool_call | tool_result | observation
	Role    string            `json:"role"`   // user | assistant | tool | system
	Content string            `json:"content"`
	Meta    map[string]string `json:"meta,omitempty"`
}

// Query asks for the memory worth injecting before a turn.
type Query struct {
	Session string `json:"session"`
	Text    string `json:"text"`   // the current goal/context to retrieve against
	Budget  int    `json:"budget"` // soft cap on total chars of returned items
}

// Item is one retrieved unit of memory, tagged with the layer it came from so the
// caller (and the bench) can see *what kind* of remembering happened.
type Item struct {
	Layer   Layer   `json:"layer"`
	Text    string  `json:"text"`
	Score   float64 `json:"score"`
	Sources []int64 `json:"sources,omitempty"` // event Seqs this item was distilled from
}

// Recall is the result of a Query: the slice of memory to inject, best first.
type Recall struct {
	Items []Item `json:"items"`
}

// Memory is the seam the daemon, the pi extension, and the bench all speak to.
//
//   - Record ingests one episodic event. This is where your event-driven
//     consolidation fires (synchronously, on a goroutine, or via an internal
//     bus — your call; that design IS the contribution).
//   - Recall returns the consolidated memory most relevant to the query.
//
// Keep it this small. Everything interesting happens *behind* these two methods.
type Memory interface {
	Record(ctx context.Context, e Event) error
	Recall(ctx context.Context, q Query) (Recall, error)
}

// Stats is optional introspection the bench/daemon can surface (events seen,
// items per layer, consolidations run). Implement it if useful; the daemon
// type-asserts for it and skips if absent.
type Stats interface {
	Stats() map[string]any
}
