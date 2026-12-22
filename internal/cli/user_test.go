package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestUserCreate(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("LEVIATHAN_DATA_DIR", dataDir)

	tests := []struct {
		name    string
		args    []string
		stdin   string
		wantOut string
		wantErr string
	}{
		{name: "first user is the Admiral", args: []string{"user", "create", "alice"}, stdin: "correct horse battery staple\n", wantOut: "created user alice (id 1, role ADMIRAL)"},
		{name: "later users are visitors", args: []string{"user", "create", "bob"}, stdin: "correct horse battery staple\n", wantOut: "role VISITOR"},
		{name: "role flag", args: []string{"user", "create", "carol", "--role", "crew"}, stdin: "correct horse battery staple\n", wantOut: "role CREW"},
		{name: "bad role flag", args: []string{"user", "create", "dave", "--role", "root"}, stdin: "correct horse battery staple\n", wantErr: `unknown role "root"`},
		{name: "second Admiral", args: []string{"user", "create", "dave", "--role", "admiral"}, stdin: "correct horse battery staple\n", wantErr: "already an Admiral"},
		{name: "change role", args: []string{"user", "role", "bob", "captain"}, wantOut: "bob is now CAPTAIN"},
		{name: "can't demote the Admiral", args: []string{"user", "role", "alice", "crew"}, wantErr: "make someone else Admiral first"},
		{name: "hand over Admiral", args: []string{"user", "role", "bob", "admiral"}, wantOut: "bob is now ADMIRAL"},
		{name: "old Admiral can now change", args: []string{"user", "role", "alice", "crew"}, wantOut: "alice is now CREW"},
		{name: "change role of unknown user", args: []string{"user", "role", "zed", "crew"}, wantErr: `no user named "zed"`},
		{name: "duplicate", args: []string{"user", "create", "alice"}, stdin: "correct horse battery staple\n", wantErr: `user "alice" already exists`},
		{name: "short password", args: []string{"user", "create", "erin"}, stdin: "short\n", wantErr: "at least 12 characters"},
		{name: "reset 2FA when it's off", args: []string{"user", "reset-2fa", "alice"}, wantErr: "alice doesn't have two-factor login on"},
		{name: "reset 2FA of unknown user", args: []string{"user", "reset-2fa", "zed"}, wantErr: `no user named "zed"`},
		{name: "missing username", args: []string{"user", "create"}, wantErr: "accepts 1 arg"},
	}

	// Cases run in order and share dataDir, so "duplicate" sees alice.
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			cmd := newRootCmd()
			cmd.SetArgs(tc.args)
			cmd.SetIn(strings.NewReader(tc.stdin))
			cmd.SetOut(&out)
			cmd.SetErr(&errOut)

			err := cmd.Execute()

			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("err = %v, want it to contain %q", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !strings.Contains(out.String(), tc.wantOut) {
				t.Fatalf("stdout = %q, want %q", out.String(), tc.wantOut)
			}
		})
	}
}
