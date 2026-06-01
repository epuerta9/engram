# engram ↔ pi bridge

A thin [pi](https://github.com/earendil-works/pi) extension that gives any pi
session long-term memory backed by the `engramd` Go daemon. **No memory logic
lives here** — it injects what `engramd` recalls and ships events back. All the
research is in Go, behind two HTTP calls.

## Install

1. Run the daemon (defaults to `127.0.0.1:8744`):
   ```bash
   go run ./cmd/engramd
   ```
2. Put the extension where pi auto-discovers it:
   ```bash
   mkdir -p .pi/extensions && cp engram.ts .pi/extensions/      # project-local
   # or ~/.pi/agent/extensions/ for global
   ```
3. In pi, `/reload`. The session now records to and recalls from engram.

`/engram:stats` prints the daemon's introspection.

## Verify against pi's API

pi's `ExtensionAPI` evolves. Two spots in `engram.ts` are marked `VERIFY:` — the
`before_agent_start` hook (context injection) and the per-message lifecycle event
(event capture). Check the exact names/signatures in pi's
[`docs/extensions.md`](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md)
and adjust. The bridge is deliberately tiny so this is a 5-minute reconcile.

## The seam

```
pi  ──(before_agent_start)──►  POST /recall  ──►  inject items as a system message
pi  ──(message / tool event)──►  POST /events  ──►  engram consolidates
```

Because the contract is HTTP, the exact same daemon serves curl, the Go bench, or
a second harness — pi is just one client.
