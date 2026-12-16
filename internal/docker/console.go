package docker

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"time"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/client"
)

// maxLineLen is the longest log line passed on; longer ones end the stream.
const maxLineLen = 64 * 1024

// maxExecOutput caps how much command output is kept.
const maxExecOutput = 64 * 1024

// LogLines streams a container's output, one line per value, starting with
// its last tail lines and then following new output. The channel closes
// when ctx is cancelled, the container stops, or the stream fails.
func (c *Client) LogLines(ctx context.Context, id string, tail int) (<-chan string, error) {
	rc, err := c.api.ContainerLogs(ctx, id, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
		Follow:     true,
		Tail:       strconv.Itoa(tail),
	})
	if err != nil {
		return nil, wrap("logs", id, err)
	}

	// Without a TTY, Docker mixes stdout and stderr into one stream with
	// small headers. StdCopy splits it; both halves go into one pipe.
	pr, pw := io.Pipe()
	go func() {
		_, err := stdcopy.StdCopy(pw, pw, rc)
		pw.CloseWithError(err) // nil err: reader sees a normal EOF
	}()

	lines := make(chan string)
	go func() {
		defer close(lines)
		defer rc.Close() // also stops the StdCopy goroutine
		defer pr.Close()

		sc := bufio.NewScanner(pr)
		sc.Buffer(make([]byte, 0, 4096), maxLineLen)
		for sc.Scan() {
			select {
			case lines <- sc.Text():
			case <-ctx.Done():
				return
			}
		}
		// The stream ended. A cancelled ctx is the normal way out; anything
		// else (a line over 64 KB, Docker dropping the connection) is worth
		// a log line, since there's no caller left to return it to.
		if err := sc.Err(); err != nil && ctx.Err() == nil {
			slog.Warn("log stream ended early", "container", id, "err", err)
		}
	}()
	return lines, nil
}

// Exec runs cmd inside a running container and returns its combined
// output. A non-zero exit code is returned as an error, with the output.
func (c *Client) Exec(ctx context.Context, id string, cmd []string) (string, error) {
	created, err := c.api.ExecCreate(ctx, id, client.ExecCreateOptions{
		Cmd:          cmd, // run directly, no shell: user text can't inject commands
		AttachStdout: true,
		AttachStderr: true,
	})

	if err != nil {
		return "", wrap("exec", id, err)
	}

	// Attaching starts the command and hands us its raw connection.
	att, err := c.api.ExecAttach(ctx, created.ID, client.ExecAttachOptions{})
	if err != nil {
		return "", wrap("exec", id, err)
	}
	defer att.Close()

	// The raw connection ignores ctx, so give it the same deadline.
	if deadline, ok := ctx.Deadline(); ok {
		_ = att.Conn.SetDeadline(deadline)
	} else {
		_ = att.Conn.SetDeadline(time.Now().Add(time.Minute))
	}

	var out bytes.Buffer
	limited := &limitWriter{w: &out, n: maxExecOutput}
	if _, err := stdcopy.StdCopy(limited, limited, att.Reader); err != nil {
		return "", fmt.Errorf("exec in %s: read output: %w", id, err)
	}

	res, err := c.api.ExecInspect(ctx, created.ID, client.ExecInspectOptions{})
	if err != nil {
		return "", wrap("exec", id, err)
	}
	if res.ExitCode != 0 {
		return out.String(), fmt.Errorf("exec in %s: exit code %d: %s", id, res.ExitCode, bytes.TrimSpace(out.Bytes()))
	}
	return out.String(), nil
}

// limitWriter keeps the first n bytes and quietly drops the rest, so a
// chatty command can't use unbounded memory.
type limitWriter struct {
	w io.Writer
	n int
}

func (l *limitWriter) Write(p []byte) (int, error) {
	total := len(p)
	if l.n <= 0 {
		return total, nil
	}

	if len(p) > l.n {
		p = p[:l.n]
	}

	n, err := l.w.Write(p)
	l.n -= n
	if err != nil {
		return n, err
	}
	return total, nil // report everything as written, or StdCopy stops
}
