package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

// Stubs so fakeDocker (servers_test.go) still satisfies containers.
func (*fakeDocker) LogLines(context.Context, string, int) (<-chan string, error) {
	return nil, errNotUsed
}
func (*fakeDocker) Exec(context.Context, string, []string) (string, error) { return "", errNotUsed }

// consoleDocker adds fake logs and exec on top of createDocker.
type consoleDocker struct {
	*createDocker
	logs    []string
	gotTail int
	gotCmd  []string
}

func (d *consoleDocker) LogLines(ctx context.Context, id string, tail int) (<-chan string, error) {
	if _, ok := d.states[id]; !ok {
		return nil, errors.New("no such container") // not docker.ErrNotFound on purpose
	}
	d.gotTail = tail
	ch := make(chan string, len(d.logs))
	for _, l := range d.logs {
		ch <- l
	}
	close(ch)
	return ch, nil
}

func (d *consoleDocker) Exec(ctx context.Context, id string, cmd []string) (string, error) {
	d.gotCmd = cmd
	return "ran: " + strings.Join(cmd, " ") + "\n", nil
}

// newConsoleTest creates one Minecraft and one Valheim server.
func newConsoleTest(t *testing.T) (*Servers, *consoleDocker) {
	t.Helper()
	_, cd, st := newCreateTest(t)
	d := &consoleDocker{createDocker: cd, logs: []string{"Starting", "Done!"}}
	svc := NewServers(st, d)

	if _, err := svc.Create(loggedIn(), CreateInput{Name: "mc", Game: "minecraft", Settings: acceptEULA()}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Create(loggedIn(), CreateInput{Name: "vh", Game: "valheim", Settings: map[string]string{"password": "hunter22"}}); err != nil {
		t.Fatal(err)
	}
	return svc, d
}

func TestLogs(t *testing.T) {
	svc, d := newConsoleTest(t)

	for _, tc := range []struct{ tail, want int }{{0, 200}, {50, 50}, {5000, 1000}} {
		lines, err := svc.Logs(loggedIn(), 1, tc.tail)
		if err != nil {
			t.Fatalf("Logs: %v", err)
		}
		var got []string
		for l := range lines { // ends when the fake closes the channel
			got = append(got, l)
		}
		if !slices.Equal(got, d.logs) {
			t.Errorf("lines = %v, want %v", got, d.logs)
		}
		if d.gotTail != tc.want {
			t.Errorf("tail %d: Docker got %d, want %d", tc.tail, d.gotTail, tc.want)
		}
	}

	if _, err := svc.Logs(context.Background(), 1, 0); !errors.Is(err, ErrUnauthenticated) {
		t.Errorf("not logged in: err = %v", err)
	}
	if _, err := svc.Logs(loggedIn(), 99, 0); !errors.Is(err, ErrServerNotFound) {
		t.Errorf("unknown server: err = %v", err)
	}
}

func TestSendCommand(t *testing.T) {
	svc, d := newConsoleTest(t)
	d.states["cid-leviathan-mc"] = "running"
	d.states["cid-leviathan-vh"] = "running"

	out, err := svc.SendCommand(loggedIn(), 1, "  say hello  ")
	if err != nil {
		t.Fatalf("SendCommand: %v", err)
	}
	// The whole command is one argument; no shell ever sees it.
	if !slices.Equal(d.gotCmd, []string{"rcon-cli", "say hello"}) {
		t.Errorf("cmd = %q", d.gotCmd)
	}
	if out != "ran: rcon-cli say hello\n" {
		t.Errorf("out = %q", out)
	}

	tests := []struct {
		name    string
		id      int64
		command string
		wantErr error
	}{
		{name: "empty", id: 1, command: "   ", wantErr: ErrInvalidCommand},
		{name: "two lines", id: 1, command: "say a\nstop", wantErr: ErrInvalidCommand},
		{name: "too long", id: 1, command: strings.Repeat("x", 300), wantErr: ErrInvalidCommand},
		{name: "game without console", id: 2, command: "help", wantErr: ErrNoConsole},
		{name: "unknown server", id: 99, command: "help", wantErr: ErrServerNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.SendCommand(loggedIn(), tc.id, tc.command); !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}

	d.states["cid-leviathan-mc"] = "exited"
	if _, err := svc.SendCommand(loggedIn(), 1, "help"); !errors.Is(err, ErrNotRunning) {
		t.Errorf("stopped server: err = %v, want ErrNotRunning", err)
	}
}
