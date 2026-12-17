package qemu

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ImageSpec describes the base Arch cloud image used for builder VMs.
//
// The broker container is distroless and keeps its state in one volume; if the
// base image is absent it downloads it into that volume. When ChecksumURL is
// set, the first 64-hex token in that document (Arch publishes
// "<sha256>  <filename>") is verified before the image is moved into place.
type ImageSpec struct {
	Path        string
	URL         string
	ChecksumURL string
}

// EnsureImage makes sure Path exists as a regular non-empty file. It is a
// cheap stat in the common case; a first run downloads and verifies the
// official Arch cloud image.
func EnsureImage(ctx context.Context, spec ImageSpec) error {
	if spec.Path == "" {
		return fmt.Errorf("builder image path is empty")
	}
	if st, err := os.Stat(spec.Path); err == nil && st.Mode().IsRegular() && st.Size() > 0 {
		return nil
	}
	if spec.URL == "" {
		return fmt.Errorf("builder image %s is missing and no URL is configured", spec.Path)
	}
	if err := os.MkdirAll(filepath.Dir(spec.Path), 0o755); err != nil {
		return err
	}
	want := ""
	if spec.ChecksumURL != "" {
		var err error
		want, err = fetchChecksum(ctx, spec.ChecksumURL)
		if err != nil {
			return fmt.Errorf("fetch builder image checksum: %w", err)
		}
	}

	tmp := spec.Path + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	cleanup := func() {
		_ = f.Close()
		_ = os.Remove(tmp)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, spec.URL, nil)
	if err != nil {
		cleanup()
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		cleanup()
		return fmt.Errorf("download builder image: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		cleanup()
		return fmt.Errorf("download builder image: http %d", resp.StatusCode)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(f, h), resp.Body); err != nil {
		cleanup()
		return fmt.Errorf("download builder image: %w", err)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	got := hex.EncodeToString(h.Sum(nil))
	if want != "" && !strings.EqualFold(want, got) {
		_ = os.Remove(tmp)
		return fmt.Errorf("builder image checksum mismatch: got %s", got)
	}
	if err := os.Rename(tmp, spec.Path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func fetchChecksum(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("http %d", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return "", err
	}
	for _, f := range strings.Fields(string(b)) {
		if len(f) == 64 {
			if _, err := hex.DecodeString(f); err == nil {
				return f, nil
			}
		}
	}
	return "", fmt.Errorf("no sha256 token in checksum document")
}
