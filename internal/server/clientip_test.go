package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/service"
)

// testProxies trusts this machine and one Docker network.
var testProxies = trustedProxies{
	netip.MustParsePrefix("127.0.0.1/32"),
	netip.MustParsePrefix("::1/128"),
	netip.MustParsePrefix("172.18.0.0/16"),
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name    string
		remote  string
		headers []string // X-Forwarded-For
		want    string
	}{
		{"direct", "192.0.2.1:5000", nil, "192.0.2.1"},
		{"direct, IPv6", "[2001:db8::1]:5000", nil, "2001:db8::1"},
		{"direct, with a fake header", "192.0.2.1:5000", []string{"203.0.113.9"}, "192.0.2.1"},

		{"through a proxy", "127.0.0.1:5000", []string{"203.0.113.9"}, "203.0.113.9"},
		{"through a proxy, IPv6", "[::1]:5000", []string{"2001:db8::7"}, "2001:db8::7"},
		{"IPv4 written as IPv6", "[::ffff:127.0.0.1]:5000", []string{"::ffff:203.0.113.9"}, "203.0.113.9"},
		{"with a port", "127.0.0.1:5000", []string{"203.0.113.9:4711"}, "203.0.113.9"},

		// The visitor sent "1.2.3.4"; the proxy added the real address.
		{"through a proxy, with a fake address", "127.0.0.1:5000", []string{"1.2.3.4, 203.0.113.9"}, "203.0.113.9"},
		{"fake address in its own header", "127.0.0.1:5000", []string{"1.2.3.4", "203.0.113.9"}, "203.0.113.9"},
		{"fake proxy address", "127.0.0.1:5000", []string{"1.2.3.4, 127.0.0.1, 203.0.113.9"}, "203.0.113.9"},

		{"two proxies", "127.0.0.1:5000", []string{"203.0.113.9, 172.18.0.5"}, "203.0.113.9"},
		{"second proxy not trusted", "127.0.0.1:5000", []string{"203.0.113.9, 10.0.0.5"}, "10.0.0.5"},

		{"proxy without the header", "127.0.0.1:5000", nil, "127.0.0.1"},
		{"nonsense in the header", "127.0.0.1:5000", []string{"203.0.113.9, unknown"}, "127.0.0.1"},
		{"visitor on the same machine", "127.0.0.1:5000", []string{"127.0.0.1"}, "127.0.0.1"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tc.remote
			for _, h := range tc.headers {
				req.Header.Add("X-Forwarded-For", h)
			}
			if got := testProxies.clientIP(req); got != tc.want {
				t.Errorf("clientIP = %q, want %q", got, tc.want)
			}
		})
	}

	// With an empty list nobody is believed.
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "127.0.0.1:5000"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	if got := trustedProxies(nil).clientIP(req); got != "127.0.0.1" {
		t.Errorf("no trusted proxies: clientIP = %q, want 127.0.0.1", got)
	}
}

// TestLoginIPLimitBehindProxy: one visitor who guesses too often is
// blocked, and the others behind the same proxy are not.
func TestLoginIPLimitBehindProxy(t *testing.T) {
	h := New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: fakeAuth{}, GraphQL: http.NotFoundHandler(), TrustedProxies: testProxies})

	login := func(username, forwarded string) int {
		body := `{"username":"` + username + `","password":"wrong"}`
		req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Forwarded-For", forwarded)
		req.RemoteAddr = "127.0.0.1:1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	// A new made-up address each time doesn't help the attacker.
	for i := range maxFailsPerIP {
		login(fmt.Sprintf("user%d", i), fmt.Sprintf("1.2.3.%d, 203.0.113.9", i))
	}

	if code := login("new-user", "203.0.113.9"); code != http.StatusTooManyRequests {
		t.Errorf("attacker: code = %d, want 429", code)
	}
	if code := login("new-user", "198.51.100.4"); code != http.StatusUnauthorized {
		t.Errorf("friend: code = %d, want 401 (wrong password, not blocked)", code)
	}
}

// TestAuditIPBehindProxy: the service layer, and so the audit log, gets
// the visitor's address.
func TestAuditIPBehindProxy(t *testing.T) {
	var got string
	gql := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) { got = service.ClientIPFrom(r.Context()) })
	h := New(Deps{DB: fakeDB{}, Docker: fakeDB{}, Auth: fakeAuth{}, GraphQL: gql, TrustedProxies: testProxies})

	req := httptest.NewRequest(http.MethodPost, "/graphql", nil)
	req.RemoteAddr = "127.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	h.ServeHTTP(httptest.NewRecorder(), req)

	if got != "203.0.113.9" {
		t.Errorf("IP in the context = %q, want 203.0.113.9", got)
	}
}
