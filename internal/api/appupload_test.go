package api

import (
	"context"
	"dockback/internal/crypto"
	"dockback/internal/storage"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
)

type uploadProbe struct {
	storage.Backend
	calls int
	bad   bool
}

func (p *uploadProbe) Put(ctx context.Context, k string, r io.Reader) (int64, error) {
	p.calls++
	data, _ := io.ReadAll(r)
	if string(data) != "sample" {
		return 0, errors.New("retry did not rewind")
	}
	if p.calls == 1 {
		return 0, errors.New("502 bad gateway")
	}
	return 6, nil
}
func (p *uploadProbe) Get(ctx context.Context, k string) (io.ReadCloser, error) {
	s := "sample"
	if p.bad {
		s = "tamper"
	}
	return io.NopCloser(strings.NewReader(s)), nil
}
func TestAppUploadReadback(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "input")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString("sample")
	digest, _ := crypto.CipherSHA256(strings.NewReader("sample"))
	p := new(uploadProbe)
	if err = uploadAppArchive(context.Background(), p, "key", f, digest); err != nil || p.calls != 2 {
		t.Fatal(err, p.calls)
	}
	p.bad = true
	if err = uploadAppArchive(context.Background(), p, "key", f, digest); err == nil || !strings.Contains(err.Error(), "checksum") || p.calls != 3 {
		t.Fatal(err, p.calls)
	}
}
