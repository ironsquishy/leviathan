package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/ironsquishy/leviathan/internal/buildinfo"
)

func TestVersionCmd(t *testing.T) {
	var buf bytes.Buffer

	cmd := newRootCmd()

	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("version returned error: %v", err)
	}

	want := "leviathan " + buildinfo.Version

	if got := buf.String(); !strings.Contains(got, want) {
		t.Fatalf("output %q does not contain %q", got, want)
	}
}

func TestVersionCmdJSON(t *testing.T) {
	var buf bytes.Buffer

	cmd := newRootCmd()
	cmd.SetOut(&buf)
	cmd.SetArgs([]string{"version", "--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("version --json returned error: %v", err)
	}

	var got versionInfo

	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("output is not valid  JSON: %v\n%s", err, buf.String())
	}

	if got.Version != buildinfo.Version {
		t.Fatalf("version = %q , want = %q", got.Version, buildinfo.Version)
	}
}

func TestVersionCmdRejectArgs(t *testing.T) {
	cmd := newRootCmd()

	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	cmd.SetArgs([]string{"version", "extra"})

	if err := cmd.Execute(); err == nil {
		t.Fatal("expected an error for extra args, got nil")
	}

}
