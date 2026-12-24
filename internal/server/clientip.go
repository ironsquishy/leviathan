package server

import (
	"net/http"
	"net/netip"
	"slices"
	"strings"
)

// trustedProxies are the addresses of the reverse proxies in front of
// Leviathan. Only they are believed about who a visitor is.
type trustedProxies []netip.Prefix

// clientIP returns the address of the visitor behind r. Without a trusted
// proxy that's simply whoever connected.
//
// A proxy adds the address it got the request from to the end of the
// X-Forwarded-For header. Anyone can send that header with made-up
// addresses in front, so it's read from the end, and only for as long as
// a trusted proxy did the writing.
func (t trustedProxies) clientIP(r *http.Request) string {
	ip, ok := parseIP(r.RemoteAddr)
	if !ok {
		return r.RemoteAddr
	}

	// The header can appear more than once; together they form one list.
	hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")

	for _, hop := range slices.Backward(hops) {
		if !t.contains(ip) {
			break // ip is the visitor: what comes before is only their word
		}
		next, ok := parseIP(strings.TrimSpace(hop))
		if !ok {
			break // no header, or nonsense in it
		}
		ip = next
	}
	return ip.String()
}

func (t trustedProxies) contains(ip netip.Addr) bool {
	return slices.ContainsFunc(t, func(p netip.Prefix) bool { return p.Contains(ip) })
}

// parseIP reads an address with or without a port.
func parseIP(s string) (netip.Addr, bool) {
	ip, err := netip.ParseAddr(s)
	if err != nil {
		withPort, err := netip.ParseAddrPort(s)
		if err != nil {
			return netip.Addr{}, false
		}
		ip = withPort.Addr()
	}

	// One spelling per address: ::ffff:10.0.0.1 is 10.0.0.1, and the zone
	// (fe80::1%eth0) only means something on this machine.
	return ip.Unmap().WithZone(""), true
}
