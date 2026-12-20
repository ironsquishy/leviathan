package store

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestAuditEvents(t *testing.T) {
	s, _ := openTestStore(t)
	ctx := context.Background()

	bob, err := s.CreateUser(ctx, "bob", "hash", "CREW")
	if err != nil {
		t.Fatal(err)
	}
	day := time.Date(2026, 12, 20, 9, 0, 0, 0, time.UTC)
	add := func(at time.Time, actorID int64, actor, action, target string) {
		t.Helper()
		e := AuditEvent{At: at, ActorID: actorID, ActorName: actor, Action: action, Target: target, IP: "10.0.0.2"}
		if _, err := s.InsertAuditEvent(ctx, e); err != nil {
			t.Fatal(err)
		}
	}
	add(day.AddDate(0, 0, -100), 0, "mallory", "auth.login_failed", "") // id 1, old
	add(day, bob, "bob", "auth.login", "")                              // id 2
	add(day.Add(time.Minute), bob, "bob", "server.start", "mc")         // id 3
	add(day.Add(2*time.Minute), bob, "bob", "server.stop", "mc")        // id 4

	ids := func(f AuditFilter) []int64 {
		t.Helper()
		events, err := s.ListAuditEvents(ctx, f)
		if err != nil {
			t.Fatal(err)
		}
		var out []int64
		for _, e := range events {
			out = append(out, e.ID)
		}
		return out
	}

	tests := []struct {
		name string
		f    AuditFilter
		want []int64
	}{
		{"newest first", AuditFilter{Limit: 10}, []int64{4, 3, 2, 1}},
		{"limit", AuditFilter{Limit: 2}, []int64{4, 3}},
		{"next page", AuditFilter{Limit: 2, Before: 3}, []int64{2, 1}},
		{"by action", AuditFilter{Limit: 10, Action: "server.start"}, []int64{3}},
		{"by actor", AuditFilter{Limit: 10, Actor: "mallory"}, []int64{1}},
		{"both", AuditFilter{Limit: 10, Actor: "bob", Action: "auth.login"}, []int64{2}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ids(tc.f); !slices.Equal(got, tc.want) {
				t.Fatalf("ids = %v, want %v", got, tc.want)
			}
		})
	}

	// Fields come back as stored; no user means ActorID 0.
	events, _ := s.ListAuditEvents(ctx, AuditFilter{Limit: 10})
	if e := events[1]; e.ActorID != bob || e.Target != "mc" || e.IP != "10.0.0.2" || !e.At.Equal(day.Add(time.Minute)) {
		t.Errorf("event 3 = %+v", e)
	}
	if events[3].ActorID != 0 {
		t.Errorf("failed login has actor id %d, want 0", events[3].ActorID)
	}

	// Pruning removes only the old one.
	n, err := s.DeleteAuditEventsBefore(ctx, day.AddDate(0, 0, -90))
	if err != nil || n != 1 {
		t.Fatalf("pruned %d, %v; want 1", n, err)
	}
	if got := ids(AuditFilter{Limit: 10}); !slices.Equal(got, []int64{4, 3, 2}) {
		t.Fatalf("after prune: %v", got)
	}
}
