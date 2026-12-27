package api

import (
	"context"
	"dockback/internal/backup"
	"dockback/internal/storage"
	"fmt"
	"io"
	"os"
	"time"
)

func uploadAppArchive(ctx context.Context, be storage.Backend, key string, f *os.File, digest string) error {
	for attempt := 0; ; attempt++ {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		var err error
		var version string
		if v, ok := be.(storage.Versioned); ok {
			_, version, err = v.PutVersion(ctx, key, f)
		} else {
			_, err = be.Put(ctx, key, f)
		}
		if err == nil {
			if err = backup.VerifyUpload(ctx, be, key, backup.Location{VersionID: version}, digest); err != nil {
				return fmt.Errorf("uploaded but read-back failed: %w", err)
			}
			return nil
		}
		if attempt >= 2 || !backup.IsTransient(err) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << attempt):
		}
	}
}
