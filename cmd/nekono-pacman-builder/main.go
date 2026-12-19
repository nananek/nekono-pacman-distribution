// Command nekono-pacman-builder runs inside the ephemeral Arch builder VM.
//
// It is a small vsock server in front of the repo's closed typed-tool surface
// (internal/tool). It has no LLM loop and no shell endpoint: the broker
// container forwards one JSON tool request at a time from the SSH session to
// this process. The VM image, repo and secrets are provisioned by the broker.
package main

import (
	"context"
	"errors"
	"flag"
	"io"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/mdlayher/vsock"

	"github.com/nananek/nekono-pacman-distribution/internal/builder"
	"github.com/nananek/nekono-pacman-distribution/internal/cfg"
	"github.com/nananek/nekono-pacman-distribution/internal/journal"
	"github.com/nananek/nekono-pacman-distribution/internal/tool"
)

func main() {
	repo := flag.String("repo", "/work", "repository root inside the VM")
	configPath := flag.String("config", "/work/.agent/builder.json", "builder config (optional; defaults if missing)")
	vsockPort := flag.Uint("vsock-port", 7000, "AF_VSOCK port to listen on")
	flag.Parse()

	root, err := filepath.Abs(*repo)
	if err != nil {
		log.Fatalf("repo: %v", err)
	}
	c := cfg.Default()
	if *configPath != "" {
		if loaded, err := cfg.Load(*configPath); err == nil {
			c = loaded
		} else if !errors.Is(err, fs.ErrNotExist) {
			log.Fatalf("config %s: %v", *configPath, err)
		} else {
			log.Printf("config %s not found; using built-in defaults", *configPath)
		}
	}
	scratch, err := os.MkdirTemp("", "nekono-pacman-builder-")
	if err != nil {
		log.Fatalf("scratch: %v", err)
	}
	defer os.RemoveAll(scratch)

	env := &tool.Env{
		RepoRoot: root,
		Scratch:  scratch,
		Cfg:      c,
		J:        journal.New(io.Discard, os.Stderr),
	}
	reg := tool.NewRegistry()
	for _, f := range tool.All(env) {
		reg.Add(f)
	}
	handler := builder.NewToolHandler(env, reg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ln, err := vsock.Listen(uint32(*vsockPort), nil)
	if err != nil {
		log.Fatalf("vsock listen :%d: %v", *vsockPort, err)
	}
	defer ln.Close()
	go func() {
		<-ctx.Done()
		_ = ln.Close()
	}()
	log.Printf("nekono-pacman-builder listening on vsock :%d (repo=%s, tools=%d)", *vsockPort, root, len(reg.Names()))
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("vsock accept: %v", err)
			continue
		}
		go builder.ServeConn(ctx, conn, handler)
	}
}
