package graph

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/99designs/gqlgen/client"
	"github.com/ironsquishy/leviathan/internal/games"
	"github.com/ironsquishy/leviathan/internal/graph/model"
	"github.com/ironsquishy/leviathan/internal/service"
)

// fakeUsers satisfies userService without a database.
type fakeUsers struct {
	users []service.User
	err   error
}

func (f fakeUsers) List(ctx context.Context) ([]service.User, error) {
	return f.users, f.err
}

func (f fakeUsers) SetRole(ctx context.Context, id int64, role service.Role) (service.User, error) {
	if f.err != nil {
		return service.User{}, f.err
	}
	return service.User{ID: id, Username: "bob", Role: role}, nil
}

func (f fakeUsers) Create(ctx context.Context, username string, role service.Role) (service.NewAccount, error) {
	if f.err != nil {
		return service.NewAccount{}, f.err
	}
	return service.NewAccount{User: service.User{ID: 9, Username: username, Role: role}, Passphrase: "k7mq-x2pd-9tva-hn4e"}, nil
}

func (f fakeUsers) ResetPassphrase(ctx context.Context, id int64) (service.NewAccount, error) {
	if f.err != nil {
		return service.NewAccount{}, f.err
	}
	return service.NewAccount{User: service.User{ID: id, Username: "bob"}, Passphrase: "abcd-efgh-jkmn-pqrs"}, nil
}

func (f fakeUsers) Delete(ctx context.Context, id int64) error { return f.err }

func (f fakeUsers) ChangePassphrase(ctx context.Context, current, next string) error { return f.err }

// fakeServers satisfies serverService. It records the id it was asked
// to start or stop.
type fakeServers struct {
	servers []service.Server
	err     error
	gotID   *int64
	gotData *bool    // deleteData passed to Delete
	logs    []string // lines Logs sends
}

func (f fakeServers) List(ctx context.Context) ([]service.Server, error) {
	return f.servers, f.err
}

func (f fakeServers) Start(ctx context.Context, id int64) (service.Server, error) {
	return f.act(id, service.StatusRunning)
}

func (f fakeServers) Stop(ctx context.Context, id int64) (service.Server, error) {
	return f.act(id, service.StatusStopped)
}

func (f fakeServers) Create(ctx context.Context, in service.CreateInput) (service.Server, error) {
	if f.err != nil {
		return service.Server{}, f.err
	}
	return service.Server{ID: 9, Name: in.Name, Game: in.Game, Status: service.StatusStopped, Settings: in.Settings}, nil
}

func (f fakeServers) Mods(ctx context.Context, id int64) ([]service.ModFile, error) {
	if f.err != nil {
		return nil, f.err
	}
	return []service.ModFile{{Name: "sodium.jar", Size: 1024, ModifiedAt: time.Date(2026, 12, 16, 9, 0, 0, 0, time.UTC)}}, nil
}

func (f fakeServers) DeleteMod(ctx context.Context, id int64, name string) error {
	if f.gotID != nil {
		*f.gotID = id
	}
	return f.err
}

func (f fakeServers) UpdateSettings(ctx context.Context, id int64, changes map[string]string) (service.Server, error) {
	if f.err != nil {
		return service.Server{}, f.err
	}
	return service.Server{ID: id, Name: "mc", Game: "minecraft", Status: service.StatusRunning, Settings: changes}, nil
}

func (f fakeServers) Delete(ctx context.Context, id int64, deleteData bool) error {
	if f.gotID != nil {
		*f.gotID = id
	}
	if f.gotData != nil {
		*f.gotData = deleteData
	}
	return f.err
}

func (f fakeServers) Logs(ctx context.Context, id int64, tail int) (<-chan string, error) {
	if f.err != nil {
		return nil, f.err
	}
	ch := make(chan string, len(f.logs))
	for _, l := range f.logs {
		ch <- l
	}
	close(ch) // like a server that stopped: the subscription ends
	return ch, nil
}

func (f fakeServers) SendCommand(ctx context.Context, id int64, command string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "you said: " + command, nil
}

func (f fakeServers) act(id int64, status service.Status) (service.Server, error) {
	if f.gotID != nil {
		*f.gotID = id
	}
	if f.err != nil {
		return service.Server{}, f.err
	}
	return service.Server{ID: id, Name: "mc", Game: "minecraft", Status: status}, nil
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
	alice := service.User{ID: 7, Username: "alice", Role: service.RoleOperator, CreatedAt: created}
	anon := context.Background()
	loggedIn := service.WithUser(context.Background(), alice)

	tests := []struct {
		name      string
		ctx       context.Context
		users     fakeUsers
		servers   fakeServers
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
			name:     "createUser returns the one-time passphrase",
			ctx:      loggedIn,
			query:    `mutation { createUser(username: "bob", role: CREW) { user { id username role } passphrase } }`,
			wantData: `{"createUser":{"user":{"id":"9","username":"bob","role":"CREW"},"passphrase":"k7mq-x2pd-9tva-hn4e"}}`,
		},
		{
			name:      "createUser refused",
			ctx:       loggedIn,
			users:     fakeUsers{err: service.ErrOutranked},
			query:     `mutation { createUser(username: "bob", role: CAPTAIN) { passphrase } }`,
			wantError: "below your own",
		},
		{
			name:     "resetPassphrase",
			ctx:      loggedIn,
			query:    `mutation { resetPassphrase(id: "3") { user { id } passphrase } }`,
			wantData: `{"resetPassphrase":{"user":{"id":"3"},"passphrase":"abcd-efgh-jkmn-pqrs"}}`,
		},
		{
			name:      "deleteUser rejects a bad id",
			ctx:       loggedIn,
			query:     `mutation { deleteUser(id: "abc") }`,
			wantError: "invalid id",
		},
		{
			name:     "changePassphrase",
			ctx:      loggedIn,
			query:    `mutation { changePassphrase(current: "old one here!", newPassphrase: "a new long passphrase") }`,
			wantData: `{"changePassphrase":true}`,
		},
		{
			name:      "service error surfaces as GraphQL error",
			ctx:       loggedIn,
			users:     fakeUsers{err: service.ErrUnauthenticated},
			query:     `{ users { id } }`,
			wantError: "not logged in",
		},
		{
			name: "servers",
			ctx:  loggedIn,
			servers: fakeServers{servers: []service.Server{{
				ID: 1, Name: "mc", Game: "minecraft", Status: service.StatusRunning, CreatedAt: created,
				Ports: []service.Port{{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}},
			}}},
			query:    `{ servers { id name status ports { hostPort protocol } } }`,
			wantData: `{"servers":[{"id":"1","name":"mc","status":"RUNNING","ports":[{"hostPort":25565,"protocol":"tcp"}]}]}`,
		},
		{
			name:     "startServer",
			ctx:      loggedIn,
			query:    `mutation { startServer(id: "1") { id status } }`,
			wantData: `{"startServer":{"id":"1","status":"RUNNING"}}`,
		},
		{
			name:     "stopServer",
			ctx:      loggedIn,
			query:    `mutation { stopServer(id: "1") { status } }`,
			wantData: `{"stopServer":{"status":"STOPPED"}}`,
		},
		{
			name:     "deleteServer",
			ctx:      loggedIn,
			query:    `mutation { deleteServer(id: "1") }`,
			wantData: `{"deleteServer":"1"}`,
		},
		{
			name:     "sendCommand",
			ctx:      loggedIn,
			query:    `mutation { sendCommand(id: "1", command: "say hi") }`,
			wantData: `{"sendCommand":"you said: say hi"}`,
		},
		{
			name:     "games say which have a console",
			ctx:      loggedIn,
			query:    `{ games { key hasConsole } }`,
			wantData: `{"key":"minecraft","hasConsole":true}`,
		},
		{
			name:     "games say which have mods",
			ctx:      loggedIn,
			query:    `{ games { key hasMods } }`,
			wantData: `{"key":"zomboid","hasMods":false}`,
		},
		{
			name:     "mods",
			ctx:      loggedIn,
			query:    `{ mods(serverId: "1") { name size modifiedAt } }`,
			wantData: `{"mods":[{"name":"sodium.jar","size":1024,"modifiedAt":"2026-12-16T09:00:00Z"}]}`,
		},
		{
			name:     "deleteMod",
			ctx:      loggedIn,
			query:    `mutation { deleteMod(serverId: "1", name: "sodium.jar") }`,
			wantData: `{"deleteMod":true}`,
		},
		{
			name:     "me shows role and permissions",
			ctx:      loggedIn,
			query:    `{ me { role permissions } }`,
			wantData: `{"me":{"role":"OPERATOR","permissions":["server.view","server.control","server.console","users.view","host.view"]}}`,
		},
		{
			name:     "roles",
			ctx:      loggedIn,
			query:    `{ roles { role permissions } }`,
			wantData: `{"role":"CREW","permissions":["server.view","server.control"]}`,
		},
		{
			name:      "roles needs login",
			ctx:       context.Background(),
			query:     `{ roles { role } }`,
			wantError: "not logged in",
		},
		{
			name:     "setUserRole",
			ctx:      loggedIn,
			query:    `mutation { setUserRole(id: "2", role: CAPTAIN) { id username role } }`,
			users:    fakeUsers{},
			wantData: `{"setUserRole":{"id":"2","username":"bob","role":"CAPTAIN"}}`,
		},
		{
			name:      "setUserRole passes errors through",
			ctx:       loggedIn,
			query:     `mutation { setUserRole(id: "1", role: VISITOR) { id } }`,
			users:     fakeUsers{err: service.ErrAdmiralRole},
			wantError: "the Admiral role can only be transferred",
		},
		{
			name:     "updateServerSettings",
			ctx:      loggedIn,
			query:    `mutation { updateServerSettings(id: "1", settings: [{key: "difficulty", value: "hard"}]) { id status settings { key value } } }`,
			wantData: `{"updateServerSettings":{"id":"1","status":"RUNNING","settings":[{"key":"difficulty","value":"hard"}]}}`,
		},
		{
			name:      "updateServerSettings rejects a repeated setting",
			ctx:       loggedIn,
			query:     `mutation { updateServerSettings(id: "1", settings: [{key: "motd", value: "a"}, {key: "motd", value: "b"}]) { id } }`,
			wantError: `setting "motd" given twice`,
		},
		{
			name:      "bad id",
			ctx:       loggedIn,
			query:     `mutation { startServer(id: "abc") { id } }`,
			wantError: "invalid id",
		},
		{
			name:      "service error",
			ctx:       loggedIn,
			servers:   fakeServers{err: service.ErrNoContainer},
			query:     `mutation { startServer(id: "3") { id } }`,
			wantError: "server has no container yet",
		},
		{
			name:     "games lists templates and their settings",
			ctx:      loggedIn,
			query:    `{ games { key settings { key type options min max } } }`,
			wantData: `{"key":"max_players","type":"INT","options":[],"min":1,"max":100}`,
		},
		{
			name:     "createServer",
			ctx:      loggedIn,
			query:    `mutation { createServer(input: {name: "mc", game: "minecraft", settings: [{key: "difficulty", value: "hard"}]}) { id name status settings { key value } } }`,
			wantData: `{"createServer":{"id":"9","name":"mc","status":"STOPPED","settings":[{"key":"difficulty","value":"hard"}]}}`,
		},
		{
			name:      "createServer rejects a repeated setting",
			ctx:       loggedIn,
			query:     `mutation { createServer(input: {name: "mc", game: "minecraft", settings: [{key: "motd", value: "a"}, {key: "motd", value: "b"}]}) { id } }`,
			wantError: `setting "motd" given twice`,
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
			h := NewHandler(&Resolver{Users: tc.users, Servers: tc.servers}, Options{Dev: tc.dev})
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

// TestStatusValues checks that every service status is a valid GraphQL
// enum value, so toModelServer's plain conversion is safe.
func TestStatusValues(t *testing.T) {
	all := []service.Status{
		service.StatusRunning, service.StatusStopped, service.StatusRestarting,
		service.StatusNotCreated, service.StatusMissing, service.StatusUnknown,
	}
	for _, s := range all {
		if !model.ServerStatus(s).IsValid() {
			t.Errorf("service status %q is not in the GraphQL ServerStatus enum", s)
		}
	}
	if len(all) != len(model.AllServerStatus) {
		t.Errorf("service has %d statuses, GraphQL enum has %d", len(all), len(model.AllServerStatus))
	}
}

func TestMutationPassesID(t *testing.T) {
	var got int64
	h := NewHandler(&Resolver{Servers: fakeServers{gotID: &got}}, Options{})
	ctx := service.WithUser(context.Background(), service.User{ID: 1})

	do(t, ctx, h, `mutation { stopServer(id: "42") { id } }`)

	if got != 42 {
		t.Fatalf("service got id %d, want 42", got)
	}
}

// TestSettingTypeValues checks the games package's setting types match the
// GraphQL SettingType enum, like TestStatusValues does for statuses.
func TestSettingTypeValues(t *testing.T) {
	all := []games.SettingType{games.TypeString, games.TypeInt, games.TypeBool, games.TypeEnum}
	for _, st := range all {
		if !model.SettingType(st).IsValid() {
			t.Errorf("setting type %q is not in the GraphQL SettingType enum", st)
		}
	}
	if len(all) != len(model.AllSettingType) {
		t.Errorf("games has %d types, GraphQL enum has %d", len(all), len(model.AllSettingType))
	}
}

func TestDeleteServerPassesArgs(t *testing.T) {
	tests := []struct {
		query    string
		wantData bool
	}{
		{query: `mutation { deleteServer(id: "7") }`, wantData: false}, // default
		{query: `mutation { deleteServer(id: "7", deleteData: true) }`, wantData: true},
	}
	for _, tc := range tests {
		var gotID int64
		var gotData bool
		h := NewHandler(&Resolver{Servers: fakeServers{gotID: &gotID, gotData: &gotData}}, Options{})
		ctx := service.WithUser(context.Background(), service.User{ID: 1})

		do(t, ctx, h, tc.query)

		if gotID != 7 || gotData != tc.wantData {
			t.Errorf("%s: service got id %d, deleteData %v; want 7, %v", tc.query, gotID, gotData, tc.wantData)
		}
	}
}

func TestServerLogsSubscription(t *testing.T) {
	logs := []string{"Starting server", "Done (3.2s)!"}
	h := NewHandler(&Resolver{Servers: fakeServers{logs: logs}}, Options{})

	// In the app, withSession puts the user in the request context; here a
	// small wrapper does the same for the WebSocket upgrade request.
	withUser := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(service.WithUser(r.Context(), service.User{ID: 1})))
	})

	// gqlgen's test client starts a real server and speaks the WebSocket
	// subscription protocol, like a browser would.
	sub := client.New(withUser).Websocket(`subscription { serverLogs(id: "1") }`)
	defer sub.Close()

	for _, want := range logs {
		var resp struct{ ServerLogs string }
		if err := sub.Next(&resp); err != nil {
			t.Fatalf("Next: %v", err)
		}
		if resp.ServerLogs != want {
			t.Errorf("got %q, want %q", resp.ServerLogs, want)
		}
	}
}

// TestRoleValues checks the service roles match the GraphQL Role enum.
func TestRoleValues(t *testing.T) {
	roles := service.Roles()
	for _, r := range roles {
		if !model.Role(r).IsValid() {
			t.Errorf("role %q is not in the GraphQL Role enum", r)
		}
	}
	if len(roles) != len(model.AllRole) {
		t.Errorf("service has %d roles, GraphQL enum has %d", len(roles), len(model.AllRole))
	}
}
