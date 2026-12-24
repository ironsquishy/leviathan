package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/store"
)

const (
	minMemoryMB = 256
	minCPUCores = 0.1

	// gameOverheadMB is what a game needs on top of its own memory
	// setting. For Java that setting covers only a part of the program.
	gameOverheadMB = 512
)

// ErrInvalidLimit means a limit is too low, or more than the machine has.
var ErrInvalidLimit = errors.New("invalid limit")

// UpdateLimits sets how much memory and CPU a server may use. It replaces
// both: a 0 removes that limit. Docker gets the limits when a container is
// created, so this recreates it like UpdateSettings does, and a running
// server restarts. Needs server.config.
func (s *Servers) UpdateLimits(ctx context.Context, id int64, limits store.Limits) (Server, error) {
	if _, err := requirePermission(ctx, PermServerConfig); err != nil {
		return Server{}, err
	}

	r, err := s.store.GetServer(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return Server{}, ErrServerNotFound
	}
	if err != nil {
		return Server{}, err
	}
	if limits == r.Limits {
		return s.withStatus(ctx, r), nil // nothing changed, keep the container
	}

	// Check before the game is stopped, not when Docker refuses.
	if err := s.checkLimits(ctx, limits, r.Settings); err != nil {
		return Server{}, err
	}
	tmpl, err := games.Get(r.Game)
	if err != nil {
		return Server{}, err
	}

	ctx, cancel := context.WithTimeout(ctx, createTimeout) // may pull a new image
	defer cancel()

	next := r
	next.Limits = limits
	if err := s.replaceContainer(ctx, r, next, tmpl); err != nil {
		return Server{}, fmt.Errorf("update limits of %s: %w", r.Name, err)
	}
	s.audit.Record(ctx, Entry{Action: ActionServerLimits, Target: r.Name, Detail: describeLimits(limits)})

	r, err = s.store.GetServer(ctx, id)
	if err != nil {
		return Server{}, err
	}
	return s.withStatus(ctx, r), nil
}

// checkLimits returns ErrInvalidLimit when a server with these settings
// can't run within l on this machine.
func (s *Servers) checkLimits(ctx context.Context, l store.Limits, settings map[string]string) error {
	if l == (store.Limits{}) {
		return nil // no limits, and no need to ask Docker anything
	}

	if l.MemoryMB != 0 && l.MemoryMB < minMemoryMB {
		return fmt.Errorf("%w: memory must be at least %d MB", ErrInvalidLimit, minMemoryMB)
	}
	if l.CPUCores != 0 && l.CPUCores < minCPUCores {
		return fmt.Errorf("%w: CPU must be at least %g cores", ErrInvalidLimit, minCPUCores)
	}
	if err := checkGameMemory(l, settings); err != nil {
		return err
	}

	cores, memoryMB, err := s.docker.MachineSize(ctx)
	if err != nil {
		return err
	}
	if l.MemoryMB > memoryMB {
		return fmt.Errorf("%w: this machine has %d MB of memory", ErrInvalidLimit, memoryMB)
	}
	if l.CPUCores > float64(cores) {
		return fmt.Errorf("%w: this machine has %d CPU cores", ErrInvalidLimit, cores)
	}
	return nil
}

// checkGameMemory makes sure the limit leaves room for the game's own
// "memory" setting. Without that room Linux kills the game as soon as it
// fills up, Docker starts it again, and so on.
func checkGameMemory(l store.Limits, settings map[string]string) error {
	game := parseMemoryMB(settings["memory"])
	if l.MemoryMB == 0 || game == 0 {
		return nil
	}

	if need := game + gameOverheadMB; l.MemoryMB < need {
		return fmt.Errorf("%w: the game's memory setting is %s, so the memory limit must be at least %d MB",
			ErrInvalidLimit, settings["memory"], need)
	}
	return nil
}

// parseMemoryMB reads a Java-style size such as "2G" or "4096m" in MB. It
// returns 0 for anything else, including a game without the setting.
func parseMemoryMB(s string) int64 {
	number, unit := strings.ToUpper(s), int64(0)
	if n, ok := strings.CutSuffix(number, "G"); ok {
		number, unit = n, 1024
	} else if n, ok := strings.CutSuffix(number, "M"); ok {
		number, unit = n, 1
	}

	n, err := strconv.ParseInt(number, 10, 64)
	if err != nil {
		return 0
	}
	return n * unit
}

// describeLimits is the audit log text, like "memory 4096 MB, CPU no limit".
func describeLimits(l store.Limits) string {
	memory, cpu := "no limit", "no limit"
	if l.MemoryMB != 0 {
		memory = fmt.Sprintf("%d MB", l.MemoryMB)
	}
	if l.CPUCores != 0 {
		cpu = fmt.Sprintf("%g cores", l.CPUCores)
	}
	return "memory " + memory + ", CPU " + cpu
}
