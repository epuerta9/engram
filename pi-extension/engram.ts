// engram ↔ pi bridge extension.
//
// This is the THIN GLUE (the auxiliary). It does not implement memory — it hands
// events to your Go `engramd` daemon and injects what the daemon recalls. Your
// research lives entirely in Go, on the other side of these two HTTP calls.
//
// Install: drop this file in `./.pi/extensions/` (project) or `~/.pi/agent/extensions/`
// (global), run `engramd` (default 127.0.0.1:8744), then `/reload` in pi.
//
// NOTE: pi's ExtensionAPI surface evolves — verify the exact hook/event names and
// signatures against pi's docs/extensions.md and adjust the two marked spots.
// The shape (default-export factory receiving an ExtensionAPI, a before_agent_start
// hook, a per-message lifecycle event) is the documented model.

const ENGRAM = process.env.ENGRAM_ADDR
  ? `http://${process.env.ENGRAM_ADDR}`
  : "http://127.0.0.1:8744";

type Event = {
  session: string; seq: number; timeMs: number;
  kind: string; role: string; content: string;
};

async function record(e: Event): Promise<void> {
  try {
    await fetch(`${ENGRAM}/events`, {
      method: "POST", headers: { "content-type": "application/json" }, body: JSON.stringify(e),
    });
  } catch { /* memory is best-effort; never break the turn on a memory hiccup */ }
}

async function recall(session: string, text: string, budget = 1500): Promise<string> {
  try {
    const res = await fetch(`${ENGRAM}/recall`, {
      method: "POST", headers: { "content-type": "application/json" },
      body: JSON.stringify({ session, text, budget }),
    });
    const data = await res.json() as { items?: { layer: string; text: string }[] };
    if (!data.items?.length) return "";
    const lines = data.items.map((it) => `- (${it.layer}) ${it.text}`).join("\n");
    return `Relevant memory from earlier in this work:\n${lines}`;
  } catch {
    return "";
  }
}

// Default export: the extension factory. `api` is pi's ExtensionAPI.
export default function engramExtension(api: any) {
  let seq = 0;
  const session = () => api.session?.id ?? "default";

  // ── inject memory before each agent run ────────────────────────────────────
  // VERIFY: hook name "before_agent_start" + the config-mutation shape vs pi docs.
  api.hooks?.on?.("before_agent_start", async (config: any) => {
    const goal = config?.messages?.at(-1)?.content ?? "";
    const mem = await recall(session(), String(goal));
    if (mem) {
      config.messages = [{ role: "system", content: mem }, ...(config.messages ?? [])];
    }
    return config;
  });

  // ── ship every message/tool event to the Go memory ─────────────────────────
  // VERIFY: the lifecycle event name(s) you want ("message", "tool_result", …).
  api.events?.on?.("message", (m: any) => {
    void record({
      session: session(), seq: seq++, timeMs: Date.now(),
      kind: "message", role: m?.role ?? "assistant", content: String(m?.content ?? ""),
    });
  });

  api.commands?.register?.("engram:stats", async () => {
    const r = await fetch(`${ENGRAM}/stats`).then((x) => x.json()).catch(() => ({}));
    api.ui?.print?.(JSON.stringify(r, null, 2));
  });
}
