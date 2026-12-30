package service

import (
	"errors"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/store"
)

// maxPortShift is how far past a game's usual ports Leviathan looks for
// free ones: enough for dozens of pods of one game.
const maxPortShift = 100

// ErrNoFreePorts is returned when every port near the game's usual ones is
// taken by other pods.
var ErrNoFreePorts = errors.New("no free host ports near the game's usual ones")

// portKey is one host port with its protocol: 25565/tcp and 25565/udp are
// different ports.
type portKey struct {
	port     int
	protocol string
}

// usedPorts collects every host port that Leviathan's servers have
// reserved, plus those other running containers publish right now.
func usedPorts(servers []store.Server, published []docker.PortBinding) map[portKey]bool {
	used := make(map[portKey]bool)

	for _, srv := range servers {
		for _, p := range srv.Ports {
			used[portKey{p.HostPort, p.Protocol}] = true
		}
	}

	for _, p := range published {
		used[portKey{p.HostPort, p.Protocol}] = true
	}
	return used
}

// freePorts returns the game's ports with their host side moved up by the
// smallest amount that clashes with nothing in used. Every port moves by
// the same amount, so games that expect neighbouring ports (Valheim's
// 2456 and 2457) still get neighbours. The container side never changes:
// the game inside still listens where it always does.
func freePorts(want []store.Port, used map[portKey]bool) ([]store.Port, error) {
	for shift := 0; shift <= maxPortShift; shift++ {
		ports, ok := shiftPorts(want, shift, used)
		if ok {
			return ports, nil
		}
	}
	return nil, ErrNoFreePorts
}

// shiftPorts moves every host port up by shift. ok is false if any of
// them is taken or past the last port number.
func shiftPorts(want []store.Port, shift int, used map[portKey]bool) (ports []store.Port, ok bool) {
	ports = make([]store.Port, 0, len(want))
	for _, p := range want {
		p.HostPort += shift
		if p.HostPort > 65535 || used[portKey{p.HostPort, p.Protocol}] {
			return nil, false
		}
		ports = append(ports, p)
	}
	return ports, true
}
