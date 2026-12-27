package backup

import (
	"context"
	"dockback/internal/storage"
	"errors"
	"time"
)

// VerifyUpload reads the exact published version. Never retry a write to
// resolve a failed read (the object may already be locked).
func VerifyUpload(ctx context.Context, be storage.Backend, key string, loc Location, digest string) error {
	if digest == "" {
		return errors.New("missing archive digest")
	}
	be = pinnedToVersion(be, key, loc.VersionID)
	for attempt := 0; ; attempt++ {
		state, err := inspectRemoteArchive(ctx, be, key, loc, digest)
		switch state {
		case remoteArchiveIntact:
			return nil
		case remoteArchiveDamaged:
			return errors.New("archive checksum mismatch")
		case remoteArchiveGone:
			err = errors.New("archive missing after upload")
		default:
			if err == nil {
				return errors.New("unreadable archive")
			}
			if !IsTransient(err) {
				return err
			}
		}
		if attempt >= 2 {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second << attempt):
		}
	}
}
