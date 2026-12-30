package service

import (
	"errors"
	"slices"
	"testing"

	"github.com/ironsquishy/leviathan/internal/docker"
	"github.com/ironsquishy/leviathan/internal/store"
)

func TestFreePorts(t *testing.T) {
	minecraft := []store.Port{{HostPort: 25565, ContainerPort: 25565, Protocol: "tcp"}}
	valheim := []store.Port{
		{HostPort: 2456, ContainerPort: 2456, Protocol: "udp"},
		{HostPort: 2457, ContainerPort: 2457, Protocol: "udp"},
	}

	tests := []struct {
		name    string
		want    []store.Port
		used    []portKey
		hosts   []int // expected host ports
		wantErr error
	}{
		{
			name:  "usual port when nothing uses it",
			want:  minecraft,
			hosts: []int{25565},
		},
		{
			name:  "next port when the usual one is taken",
			want:  minecraft,
			used:  []portKey{{25565, "tcp"}},
			hosts: []int{25566},
		},
		{
			name:  "skips every taken port",
			want:  minecraft,
			used:  []portKey{{25565, "tcp"}, {25566, "tcp"}, {25567, "tcp"}},
			hosts: []int{25568},
		},
		{
			name:  "the same number on another protocol doesn't clash",
			want:  minecraft,
			used:  []portKey{{25565, "udp"}},
			hosts: []int{25565},
		},
		{
			name:  "neighbouring ports move together",
			want:  valheim,
			used:  []portKey{{2456, "udp"}, {2457, "udp"}},
			hosts: []int{2458, 2459},
		},
		{
			name:  "a clash with either port moves both",
			want:  valheim,
			used:  []portKey{{2457, "udp"}},
			hosts: []int{2458, 2459},
		},
		{
			name:    "never past the last port number",
			want:    []store.Port{{HostPort: 65535, ContainerPort: 7777, Protocol: "tcp"}},
			used:    []portKey{{65535, "tcp"}},
			wantErr: ErrNoFreePorts,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			used := make(map[portKey]bool)
			for _, k := range tc.used {
				used[k] = true
			}

			got, err := freePorts(tc.want, used)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}

			var hosts []int
			for i, p := range got {
				hosts = append(hosts, p.HostPort)
				if p.ContainerPort != tc.want[i].ContainerPort {
					t.Errorf("container port changed: %d, want %d", p.ContainerPort, tc.want[i].ContainerPort)
				}
			}
			if !slices.Equal(hosts, tc.hosts) {
				t.Fatalf("host ports = %v, want %v", hosts, tc.hosts)
			}
		})
	}
}

func TestUsedPorts(t *testing.T) {
	servers := []store.Server{
		{Ports: []store.Port{{HostPort: 25565, Protocol: "tcp"}}},
		{Ports: []store.Port{{HostPort: 2456, Protocol: "udp"}, {HostPort: 2457, Protocol: "udp"}}},
	}

	// Another program's container, running on this machine.
	published := []docker.PortBinding{{HostPort: 8080, ContainerPort: 80, Protocol: "tcp"}}

	used := usedPorts(servers, published)

	for _, k := range []portKey{{25565, "tcp"}, {2456, "udp"}, {2457, "udp"}, {8080, "tcp"}} {
		if !used[k] {
			t.Errorf("%v not marked used", k)
		}
	}
	if used[portKey{25565, "udp"}] {
		t.Error("25565/udp marked used, but only tcp is")
	}
}
