// Command engramd serves an engram Memory over local HTTP so any agent harness
// can use it without importing Go. The pi extension (pi-extension/) is one client;
// curl is another; cmd/bench drives the Memory directly in-process.
//
// This is the AUXILIARY shell — plumbing around core.Memory. The interesting code
// lives in core/, behind Record/Recall. Swap the Memory in newMemory() to test
// your implementation against the live agent.
//
//	POST /events   {Event}   → 204         record one episodic event
//	POST /recall   {Query}   → {Recall}    get memory to inject before a turn
//	GET  /healthz            → 200 "ok"
//	GET  /stats              → {...}        impl introspection (if supported)
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	engram "github.com/epuerta9/engram/core"
)

// newMemory picks the Memory implementation. Start on the baseline; swap to your
// GAM-style memory once it exists (e.g. engram.NewGAM(...)).
func newMemory() engram.Memory {
	return engram.NewRecency(200)
}

func main() {
	addr := os.Getenv("ENGRAM_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8744"
	}
	mem := newMemory()

	mux := http.NewServeMux()

	mux.HandleFunc("POST /events", func(w http.ResponseWriter, r *http.Request) {
		var e engram.Event
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if err := mem.Record(r.Context(), e); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("POST /recall", func(w http.ResponseWriter, r *http.Request) {
		var q engram.Query
		if err := json.NewDecoder(r.Body).Decode(&q); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		rec, err := mem.Recall(r.Context(), q)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writeJSON(w, rec)
	})

	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("GET /stats", func(w http.ResponseWriter, _ *http.Request) {
		if s, ok := mem.(engram.Stats); ok {
			writeJSON(w, s.Stats())
			return
		}
		writeJSON(w, map[string]any{"impl": "unknown"})
	})

	log.Printf("engramd listening on http://%s  (memory: %T)", addr, mem)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
