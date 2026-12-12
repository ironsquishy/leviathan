package graph

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeUsers satisfies userLister without a database.
type fakeUsers struct {
	users []service.User
	err   error
}

func (f fakeUsers) List(ctx context.Context) ([]service.User, error) {
	return f.users, f.err
}

// gqlResponse is the standard GraphQL response envelope.
type gqlResponse struct {
	Data   json.RawMessage `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// do posts a GraphQL query to h and decodes the response.
func do(t *testing.T, ctx context.Context, h http.Handler, query string) gqlResponse {
	t.Helper()

	body, _ := json.Marshal(map[string]string{"query": query})
	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/graphql", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	var resp gqlResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode response (status %d): %v", rec.Code, err)
	}
	return resp
}

func TestQueries(t *testing.T) {
	created := time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)
	alice := service.User{ID: 7, Username: "alice", CreatedAt: created}
	anon := context.Background()
	loggedIn := service.WithUser(context.Background(), alice)

	tests := []struct {
		name      string
		ctx       context.Context
		users     fakeUsers
		dev       bool
		query     string
		wantData  string // substring expected in data; "" means don't check
		wantError string // substring expected in the first error; "" means no errors
	}{
		{
			name:     "serverInfo works logged out",
			ctx:      anon,
			query:    `{ serverInfo { version } }`,
			wantData: `"version"`,
		},
		{
			name:     "me is null when logged out",
			ctx:      anon,
			query:    `{ me { username } }`,
			wantData: `{"me":null}`,
		},
		{
			name:     "me returns the logged-in user",
			ctx:      loggedIn,
			query:    `{ me { id username } }`,
			wantData: `{"me":{"id":"7","username":"alice"}}`,
		},
		{
			name:     "users",
			ctx:      loggedIn,
			users:    fakeUsers{users: []service.User{alice}},
			query:    `{ users { id username createdAt } }`,
			wantData: `{"id":"7","username":"alice","createdAt":"2026-12-10T00:00:00Z"}`,
		},
		{
			name:      "service error surfaces as GraphQL error",
			ctx:       loggedIn,
			users:     fakeUsers{err: service.ErrUnauthenticated},
			query:     `{ users { id } }`,
			wantError: "not logged in",
		},
		{
			name:      "introspection off by default",
			ctx:       anon,
			query:     `{ __schema { queryType { name } } }`,
			wantError: "introspection disabled",
		},
		{
			name:     "introspection on in dev",
			ctx:      anon,
			dev:      true,
			query:    `{ __schema { queryType { name } } }`,
			wantData: `"Query"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := NewHandler(&Resolver{Users: tc.users}, Options{Dev: tc.dev})
			resp := do(t, tc.ctx, h, tc.query)

			if tc.wantError == "" && len(resp.Errors) > 0 {
				t.Fatalf("unexpected errors: %+v", resp.Errors)
			}
			if tc.wantError != "" {
				if len(resp.Errors) == 0 || !strings.Contains(resp.Errors[0].Message, tc.wantError) {
					t.Fatalf("errors = %+v, want one containing %q", resp.Errors, tc.wantError)
				}
			}
			if tc.wantData != "" && !strings.Contains(string(resp.Data), tc.wantData) {
				t.Fatalf("data = %s, want it to contain %s", resp.Data, tc.wantData)
			}
		})
	}
}
