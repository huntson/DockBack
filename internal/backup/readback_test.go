package backup

import (
	"context"
	"dockback/internal/crypto"
	"dockback/internal/storage"
	"io"
	"strings"
	"testing"
)

type readbackVersion struct {
	storage.Versioned
	storage.Backend
	got string
}

func (v *readbackVersion) GetVersion(ctx context.Context, k, id string) (io.ReadCloser, error) {
	v.got = id
	return io.NopCloser(strings.NewReader("one")), nil
}
func TestUploadReadbackPinned(t *testing.T) {
	d, _ := crypto.CipherSHA256(strings.NewReader("one"))
	be := new(readbackVersion)
	if err := VerifyUpload(context.Background(), be, "key", Location{VersionID: "original"}, d); err != nil || be.got != "original" {
		t.Fatal(err, be.got)
	}
}
