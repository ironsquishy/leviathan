package docker

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestMeter(t *testing.T) {
	// What Docker answers for each container. "gone" isn't in it.
	answers := map[string]string{}
	broken := errors.New("docker is down")

	m := &Meter{read: func(_ context.Context, id string) (container.StatsResponse, error) {
		var r container.StatsResponse
		if id == "broken" {
			return r, broken
		}
		text, ok := answers[id]
		if !ok {
			return r, ErrNotFound
		}
		return r, json.Unmarshal([]byte(text), &r)
	}}
	read := func(ids ...string) (map[string]Stats, error) {
		return m.Read(context.Background(), ids)
	}

	// The readings come from stats_test.go. The first is a starting point.
	answers["mc"] = reading1
	if got, err := read("mc", "gone"); err != nil || len(got) != 0 {
		t.Fatalf("first read = %v, %v; want nothing yet", got, err)
	}

	// One failing container doesn't hide the others.
	answers["mc"] = reading2
	got, err := read("broken", "mc")
	if !errors.Is(err, broken) {
		t.Errorf("err = %v, want the broken container's error", err)
	}
	if s := got["mc"]; len(got) != 1 || s.CPUCores != 1.5 || s.MemoryUsed != 4000 || s.NetReceived != 200 {
		t.Errorf("second read = %+v", got)
	}

	// Stopped, then started: the next reading is a starting point again,
	// so the time it was off doesn't count.
	answers["mc"] = stopped
	if got, err := read("mc"); err != nil || len(got) != 0 {
		t.Errorf("stopped = %v, %v; want nothing", got, err)
	}
	answers["mc"] = reading3
	if got, err := read("mc"); err != nil || len(got) != 0 {
		t.Errorf("started again = %v, %v; want nothing yet", got, err)
	}

	if _, err := read(); err != nil || len(m.before) != 0 {
		t.Errorf("no containers: err = %v, %d readings kept, want 0", err, len(m.before))
	}
}
