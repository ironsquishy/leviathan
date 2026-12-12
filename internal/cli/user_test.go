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
		{name: "creates a user", args: []string{"user", "create", "alice"}, stdin: "correct horse battery staple\n", wantOut: "created user alice"},
		{name: "duplicate", args: []string{"user", "create", "alice"}, stdin: "correct horse battery staple\n", wantErr: `user "alice" already exists`},
		{name: "short password", args: []string{"user", "create", "bob"}, stdin: "short\n", wantErr: "at least 12 characters"},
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
