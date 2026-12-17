package builder

import (
	"context"
	"encoding/json"
	"net"
	"testing"
)

func TestServeConnAndCall(t *testing.T) {
	// net.Pipe is a synchronous in-memory connection: exercise ServeConn as
	// the guest side and Call as the host side.
	client, server := net.Pipe()
	go ServeConn(context.Background(), server, func(_ context.Context, req Request) Response {
		if req.Tool == "echo" {
			return Response{OK: true, Summary: "echoed", Data: json.RawMessage(`{"args":` + string(req.Args) + `}`)}
		}
		return Response{OK: false, Error: "nope"}
	})
	resp, err := Call(context.Background(), func(context.Context) (net.Conn, error) { return client, nil },
		Request{ID: "1", Tool: "echo", Args: json.RawMessage(`{"x":1}`)})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}
	if !resp.OK || resp.ID != "1" || resp.Summary != "echoed" || string(resp.Data) != `{"args":{"x":1}}` {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestServeConnRejectsBadRequest(t *testing.T) {
	client, server := net.Pipe()
	go ServeConn(context.Background(), server, func(context.Context, Request) Response {
		t.Fatal("handler should not be called for bad JSON")
		return Response{}
	})
	if _, err := client.Write([]byte("not-json\n")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	n, err := client.Read(buf)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	var resp Response
	if err := json.Unmarshal(buf[:n], &resp); err != nil {
		t.Fatalf("response JSON: %v (%s)", err, buf[:n])
	}
	if resp.OK || resp.Error == "" {
		t.Fatalf("expected error response, got %+v", resp)
	}
}

func TestCallContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Call(ctx, func(ctx context.Context) (net.Conn, error) {
		return nil, ctx.Err()
	}, Request{Tool: "ping"})
	if err == nil {
		t.Fatal("expected context error")
	}
}
