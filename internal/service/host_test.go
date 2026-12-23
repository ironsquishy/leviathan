package service

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/ironsquishy/leviathan/internal/hoststats"
)

// fakeHost numbers its samples 1, 2, 3... in CPUCount. The first failures
// reads return an error.
type fakeHost struct {
	reads    int
	failures int
}

func (f *fakeHost) Read(context.Context) (hoststats.Sample, error) {
	f.reads++
	if f.reads <= f.failures {
		return hoststats.Sample{}, errors.New("no /proc")
	}
	return hoststats.Sample{CPUCount: f.reads}, nil
}

func TestHostPermissions(t *testing.T) {
	h := NewHost(&fakeHost{})
	h.add(hoststats.Sample{CPUCount: 4})

	for _, role := range Roles() {
		// The stream ends with the test, so Watch leaves no goroutine.
		ctx, cancel := context.WithCancel(as(role))
		defer cancel()

		_, statsErr := h.Stats(ctx)
		_, historyErr := h.History(ctx)
		_, watchErr := h.Watch(ctx)
		allowed := role == RoleAdmiral || role == RoleCaptain || role == RoleOperator

		for name, err := range map[string]error{"stats": statsErr, "history": historyErr, "watch": watchErr} {
			if allowed && err != nil {
				t.Errorf("%s %s: %v, want allowed", role, name, err)
			}
			if !allowed && !errors.Is(err, ErrForbidden) {
				t.Errorf("%s %s: err = %v, want ErrForbidden", role, name, err)
			}
		}
	}

	if _, err := h.Stats(context.Background()); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("logged out: err = %v, want ErrUnauthenticated", err)
	}
}

// TestHostRun uses synctest: inside it time is fake and jumps forward when
// every goroutine is waiting, so an hour of samples takes no time at all.
func TestHostRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(as(RoleOperator))
		defer cancel()
		h := NewHost(&fakeHost{})
		go h.Run(ctx)

		// The first read is only a starting point.
		synctest.Wait()
		if _, err := h.Stats(ctx); !errors.Is(err, ErrNoHostStats) {
			t.Fatalf("before the first sample: err = %v, want ErrNoHostStats", err)
		}

		time.Sleep(hostSampleEvery)
		synctest.Wait()
		if s, err := h.Stats(ctx); err != nil || s.CPUCount != 2 {
			t.Fatalf("first sample = %d, %v; want number 2", s.CPUCount, err)
		}

		// After two hours, only the last hour is kept.
		time.Sleep(2 * time.Hour)
		synctest.Wait()
		all, err := h.History(ctx)
		if err != nil || len(all) != maxHostSamples {
			t.Fatalf("history has %d samples, %v; want %d", len(all), err, maxHostSamples)
		}
		newest, _ := h.Stats(ctx)
		if first, last := all[0].CPUCount, all[len(all)-1].CPUCount; last != newest.CPUCount || last-first != maxHostSamples-1 {
			t.Errorf("history runs from %d to %d, newest is %d", first, last, newest.CPUCount)
		}
	})
}

func TestHostRunSkipsFailedReads(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(as(RoleOperator))
		defer cancel()
		h := NewHost(&fakeHost{failures: 3})
		go h.Run(ctx)

		// Read 1 happens at once, reads 2 and 3 after 5 and 10 seconds.
		time.Sleep(2 * hostSampleEvery)
		synctest.Wait()
		if all, _ := h.History(ctx); len(all) != 0 {
			t.Fatalf("%d failed reads were stored", len(all))
		}

		// Read 4 works, so one bad moment doesn't stop the stats for good.
		time.Sleep(hostSampleEvery)
		synctest.Wait()
		if s, err := h.Stats(ctx); err != nil || s.CPUCount != 4 {
			t.Errorf("after recovering: sample %d, %v; want number 4", s.CPUCount, err)
		}
	})
}

func TestHostWatch(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(as(RoleOperator))
		h := NewHost(&fakeHost{})
		h.add(hoststats.Sample{CPUCount: 1})

		fast, err := h.Watch(ctx)
		if err != nil {
			t.Fatal(err)
		}
		slow, _ := h.Watch(ctx)

		// Both get the newest one at once, without waiting for the next.
		for name, ch := range map[string]<-chan hoststats.Sample{"fast": fast, "slow": slow} {
			if s := <-ch; s.CPUCount != 1 {
				t.Fatalf("%s: first = %d, want 1", name, s.CPUCount)
			}
		}

		// slow doesn't read for a while; fast still gets every sample.
		for n := 2; n <= 5; n++ {
			synctest.Wait()
			h.add(hoststats.Sample{CPUCount: n})
			if s := <-fast; s.CPUCount != n {
				t.Fatalf("fast got %d, want %d", s.CPUCount, n)
			}
		}
		<-slow // the one it was offered before it fell behind
		if s := <-slow; s.CPUCount != 5 {
			t.Errorf("slow then got %d, want 5, the newest", s.CPUCount)
		}

		cancel()
		if _, open := <-fast; open {
			t.Error("the channel is still open after cancel")
		}
	})
}

// TestHostWatchBeforeFirstSample opens a dashboard right after a restart.
// Watch must sleep until there is a sample, not loop at full speed.
func TestHostWatchBeforeFirstSample(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(as(RoleOperator))
		defer cancel()
		h := NewHost(&fakeHost{})
		ch, err := h.Watch(ctx)
		if err != nil {
			t.Fatal(err)
		}

		synctest.Wait() // returns only once Watch is asleep
		h.add(hoststats.Sample{CPUCount: 1})
		if s := <-ch; s.CPUCount != 1 {
			t.Fatalf("got %d, want 1", s.CPUCount)
		}
	})
}
