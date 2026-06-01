package engram

import (
	"context"
	"testing"
)

// ContractTest is the minimum any Memory must satisfy: an event you record is
// retrievable by a query that shares its words. Run YOUR implementation through
// it too — add `func TestGAM(t *testing.T){ ContractTest(t, NewGAM(...)) }`.
func ContractTest(t *testing.T, mem Memory) {
	t.Helper()
	ctx := context.Background()
	if err := mem.Record(ctx, Event{Session: "s", Seq: 1, Kind: "message", Role: "user",
		Content: "the deploy target is prod-eu-west"}); err != nil {
		t.Fatalf("record: %v", err)
	}
	rec, err := mem.Recall(ctx, Query{Session: "s", Text: "where do we deploy", Budget: 1000})
	if err != nil {
		t.Fatalf("recall: %v", err)
	}
	found := false
	for _, it := range rec.Items {
		if contains(it.Text, "prod-eu-west") {
			found = true
		}
	}
	if !found {
		t.Errorf("recall did not surface the recorded fact; got %+v", rec.Items)
	}
}

func TestRecencyContract(t *testing.T) { ContractTest(t, NewRecency(50)) }

// Recency must forget under enough distractors — this documents the baseline's
// weakness (the gap your memory is meant to close). If your impl is good, write
// the opposite test for it: the needle survives the haystack.
func TestRecencyForgetsUnderLoad(t *testing.T) {
	ctx := context.Background()
	m := NewRecency(20)
	_ = m.Record(ctx, Event{Session: "s", Seq: 1, Content: "secret code is alpha-7"})
	for i := int64(2); i <= 60; i++ {
		_ = m.Record(ctx, Event{Session: "s", Seq: i, Content: "noise about lunch"})
	}
	rec, _ := m.Recall(ctx, Query{Session: "s", Text: "what is the secret code", Budget: 1000})
	for _, it := range rec.Items {
		if contains(it.Text, "alpha-7") {
			t.Fatal("baseline unexpectedly remembered — bump distractors; it must forget")
		}
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && indexOf(s, sub) >= 0
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
