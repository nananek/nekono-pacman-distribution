package builder

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/nananek/nekono-pacman-distribution/internal/tool"
)

// NewToolHandler adapts the existing closed tool registry (internal/tool) for
// the guest agent. The broker never exposes a shell: the only thing a client
// can do is call one of the registered typed tools, or the two read-only
// discovery helpers ping / list_tools.
func NewToolHandler(env *tool.Env, reg *tool.Registry) Handler {
	return func(ctx context.Context, req Request) Response {
		switch req.Tool {
		case "ping":
			return Response{OK: true, Summary: "pong"}
		case "list_tools":
			type item struct {
				Name   string          `json:"name"`
				Desc   string          `json:"desc"`
				Params json.RawMessage `json:"params,omitempty"`
			}
			names := append([]string(nil), reg.Names()...)
			sort.Strings(names)
			items := make([]item, 0, len(names))
			for _, n := range names {
				f, ok := reg.Get(n)
				if !ok {
					continue
				}
				items = append(items, item{Name: f.Name, Desc: f.Desc, Params: f.Params})
			}
			data, _ := json.Marshal(map[string]any{"tools": items})
			return Response{OK: true, Summary: fmt.Sprintf("%d tools", len(items)), Data: data}
		}

		f, ok := reg.Get(req.Tool)
		if !ok {
			return Response{OK: false, Error: fmt.Sprintf("unknown tool %q (call list_tools)", req.Tool)}
		}
		res, err := f.Run(ctx, req.Args)
		if err != nil {
			return Response{OK: false, Error: err.Error()}
		}
		var data json.RawMessage
		if res.Data != nil {
			b, merr := json.Marshal(res.Data)
			if merr != nil {
				return Response{OK: false, Error: fmt.Sprintf("marshal tool result: %v", merr)}
			}
			data = b
		}
		env.J.Emit("tool_call", map[string]any{"tool": req.Tool, "ok": true})
		return Response{OK: true, Summary: res.Summary, Data: data}
	}
}
