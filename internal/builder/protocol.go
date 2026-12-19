// Package builder is the host <-> QEMU builder RPC.
//
// The broker container is a distroless static Go binary: it has no shell and
// no Arch tooling. Actual work happens in an ephemeral Arch VM spawned by the
// broker. The broker talks to the guest agent over AF_VSOCK using one JSON
// request / one JSON response per connection:
//
//	{"id":"...","tool":"fs_read","args":{"path":"AGENTS.md"}}
//	{"id":"...","ok":true,"summary":"read AGENTS.md (123 bytes)","data":{...}}
//
// The protocol is intentionally tiny so that the distroless side needs no
// external programs. Everything tool-specific lives behind Handler on the
// guest side (see NewToolHandler, which reuses internal/tool).
package builder

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

const (
	// MaxRequestBytes bounds one request line (PR bodies and file edits fit).
	MaxRequestBytes = 8 << 20
	// MaxResponseBytes bounds one response line (truncated tool outputs fit).
	MaxResponseBytes = 32 << 20
)

// Request is one typed tool invocation from the broker.
type Request struct {
	ID   string          `json:"id,omitempty"`
	Tool string          `json:"tool"`
	Args json.RawMessage `json:"args,omitempty"`
}

// Response is the outcome of one tool invocation.
type Response struct {
	ID      string          `json:"id,omitempty"`
	OK      bool            `json:"ok"`
	Summary string          `json:"summary,omitempty"`
	Data    json.RawMessage `json:"data,omitempty"`
	Error   string          `json:"error,omitempty"`
}

// Handler runs one request. It must not panic; ServeConn recovers panics.
type Handler func(ctx context.Context, req Request) Response

// ServeConn reads one request from c, invokes h, writes one response and
// closes c. It is exported so tests can use net.Pipe without vsock.
func ServeConn(ctx context.Context, c net.Conn, h Handler) {
	defer c.Close()
	_ = c.SetReadDeadline(time.Now().Add(24 * time.Hour))
	_ = c.SetWriteDeadline(time.Now().Add(24 * time.Hour))

	r := bufio.NewReaderSize(c, 64<<10)
	line, err := readLimitedLine(r, MaxRequestBytes)
	if err != nil {
		writeResponse(c, Response{OK: false, Error: "read request: " + err.Error()})
		return
	}
	var req Request
	if err := json.Unmarshal(line, &req); err != nil {
		writeResponse(c, Response{OK: false, Error: "invalid JSON request: " + err.Error()})
		return
	}
	if req.Tool == "" {
		writeResponse(c, Response{ID: req.ID, OK: false, Error: "tool is required"})
		return
	}
	if len(req.Args) == 0 {
		req.Args = json.RawMessage(`{}`)
	}
	var resp Response
	func() {
		defer func() {
			if p := recover(); p != nil {
				resp = Response{ID: req.ID, OK: false, Error: fmt.Sprintf("tool panicked: %v", p)}
			}
		}()
		resp = h(ctx, req)
	}()
	resp.ID = req.ID
	writeResponse(c, resp)
}

func readLimitedLine(r *bufio.Reader, limit int) ([]byte, error) {
	var out []byte
	for {
		chunk, err := r.ReadSlice('\n')
		out = append(out, chunk...)
		if len(out) > limit {
			return nil, fmt.Errorf("request exceeds %d bytes", limit)
		}
		switch {
		case err == nil:
			return trimNewline(out), nil
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF) && len(out) > 0:
			return trimNewline(out), nil
		default:
			return nil, err
		}
	}
}

func trimNewline(b []byte) []byte {
	for len(b) > 0 && (b[len(b)-1] == '\n' || b[len(b)-1] == '\r') {
		b = b[:len(b)-1]
	}
	return b
}

func writeResponse(w io.Writer, resp Response) {
	b, err := json.Marshal(resp)
	if err != nil {
		b, _ = json.Marshal(Response{ID: resp.ID, OK: false, Error: "response marshal failed"})
	}
	if len(b) > MaxResponseBytes {
		b, _ = json.Marshal(Response{ID: resp.ID, OK: false, Error: fmt.Sprintf("response exceeds %d bytes", MaxResponseBytes)})
	}
	b = append(b, '\n')
	_, _ = w.Write(b)
}

// DialFunc opens a connection to the guest agent (vsock in production).
type DialFunc func(ctx context.Context) (net.Conn, error)

// Call sends one request to the guest and returns its response. The
// connection is closed after each call; a fresh VM session does not depend on
// connection reuse.
func Call(ctx context.Context, dial DialFunc, req Request) (Response, error) {
	c, err := dial(ctx)
	if err != nil {
		return Response{}, fmt.Errorf("dial builder: %w", err)
	}
	defer c.Close()

	// The guest may take a long time to build; only bound the write and the
	// initial response wait via ctx (the caller decides the deadline).
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-ctx.Done():
			_ = c.SetDeadline(time.Now())
		case <-done:
		}
	}()

	if len(req.Args) == 0 {
		req.Args = json.RawMessage(`{}`)
	}
	b, err := json.Marshal(req)
	if err != nil {
		return Response{}, fmt.Errorf("marshal request: %w", err)
	}
	b = append(b, '\n')
	if _, err := c.Write(b); err != nil {
		return Response{}, fmt.Errorf("write request: %w", err)
	}

	r := bufio.NewReaderSize(c, 64<<10)
	line, err := readLimitedLineWith(r, MaxResponseBytes)
	if err != nil {
		if ctx.Err() != nil {
			return Response{}, ctx.Err()
		}
		return Response{}, fmt.Errorf("read response: %w", err)
	}
	var resp Response
	if err := json.Unmarshal(line, &resp); err != nil {
		return Response{}, fmt.Errorf("invalid response JSON: %w", err)
	}
	return resp, nil
}

// readLimitedLineWith is readLimitedLine but keeps the limit separate so the
// response bound is obviously not the request bound.
func readLimitedLineWith(r *bufio.Reader, limit int) ([]byte, error) {
	return readLimitedLine(r, limit)
}
