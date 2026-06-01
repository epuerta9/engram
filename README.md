# engram

**A Go take on event-driven, layered agent memory — and a rig to prove whether it
actually helps on long-horizon tasks.**

> Status: scaffold. The shell (daemon, bench, pi bridge) runs today on a
> deliberately-dumb baseline. The **memory mechanism is the open problem** — that's
> the part being hand-rolled. Treat this as a lab notebook, not a library.

## The idea

Long-horizon agents fail mostly because they *forget* — the relevant fact scrolls
out of the context window and never comes back. The recent literature
([GAM, arXiv 2604.12285](https://arxiv.org/html/2604.12285v1);
[HiMem, 2601.06377](https://arxiv.org/pdf/2601.06377)) converges on **layered,
event-triggered memory**: raw episodes are buffered, an event fires a
**consolidation** phase that distills episodes into semantic/core layers, and
retrieval pulls the relevant slice back into context before the next turn.

`engram` asks: **what does that look like as an event-sourced Go service?** Memory
is an append-only event log; consolidation is a phase you run over it; recall is a
query against the layers. Because it's event-sourced, a whole agent run is
**deterministically replayable** — which is exactly what you need to *measure*
whether a memory design helps, under fault injection, without a GPU in sight.

## The unique Go spin

- **Memory as a standalone, single-binary service.** `engramd` speaks plain HTTP.
  Any harness is a client; the research never leaves Go. (Compare frameworks that
  bake memory into a TS/Python monolith.)
- **Event-sourced → replayable → testable.** Every observation is an `Event` with a
  caller-supplied timestamp, so `cmd/bench` replays long-horizon sessions
  deterministically and scores recall. The proof rig is the point.
- **Harness-agnostic.** A ~50-line [pi](https://github.com/earendil-works/pi)
  extension bridges a real coding agent to the daemon (inject on
  `before_agent_start`, ship events per turn) — so you test against a *popular*
  harness instead of rebuilding one. pi is just one client of the same HTTP seam.

## Architecture

```
            ┌──────────────┐   POST /events (episode)   ┌───────────────────┐
 pi / bench │  any client  │ ─────────────────────────► │     engramd       │
   / curl   │ (harness)    │ ◄───────────────────────── │  (core.Memory)    │
            └──────────────┘   POST /recall → {Items}    └─────────┬─────────┘
                                                                   │
                          core/ ── the seam ──►   Record(Event)    │  Recall(Query)
                                                        │          │
                                       ┌── episodic buffer ──┐     │
                                       │  event-triggered    │  ◄──┘  best slice,
                                       │  consolidation ↓    │        layered, budgeted
                                       │  semantic / core    │
                                       └─────────────────────┘   ← YOU BUILD THIS
```

## Quickstart

```bash
go build ./...                 # builds the daemon, the bench, and the core
go test ./core/                # contract + baseline tests
go run ./cmd/bench             # long-horizon recall score (baseline forgets — that's the point)

go run ./cmd/engramd           # serve memory on 127.0.0.1:8744
curl -s localhost:8744/recall -d '{"session":"s","text":"deploy target","budget":500}'
```

Wire it to a real agent: build `engram.ts` into `./.pi/extensions/`, run `engramd`,
`/reload` in pi. See [`pi-extension/`](pi-extension/).

## What I'm testing

The single claim this repo exists to settle:

> **Does a layered, event-triggered memory beat a recency buffer on long-horizon
> recall — and by how much, and where does it break?**

`cmd/bench` plants facts, buries them under distractors, and probes much later.
The baseline (`core/Recency`) forgets; the question is whether the real thing
remembers *and* stays efficient and consistent.

## Findings

_(Fill this in as you go — this section is the paper. Keep it honest, like Vent's
"what we learned": what worked, what surprised you, what you'd fix.)_

- …

## What's mine vs. scaffolded

| You hand-roll (the contribution) | Scaffolded (replaceable plumbing) |
| --- | --- |
| the `Memory` implementation in `core/` — buffering, the event-triggered consolidation, the layers/graph, retrieval | `cmd/engramd` HTTP daemon |
| the bench **scenarios + metrics** (`cmd/bench`) — what "good long-horizon memory" means | the bench **runner** |
| the **Findings** | the `pi-extension/` bridge, README skeleton |

Build your memory as a new type in `core/` that satisfies `engram.Memory`, swap it
into `cmd/engramd/newMemory()` and `cmd/bench`, and prove the delta.

## Layout

```
core/            the Memory contract (engram.go) + the baseline to beat (baseline.go)
cmd/engramd/     HTTP daemon — memory as a service
cmd/bench/       in-process long-horizon recall eval
pi-extension/    TypeScript bridge: pi ↔ engramd
```
