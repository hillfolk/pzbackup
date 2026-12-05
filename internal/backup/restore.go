package backup

import (
	"context"
	"fmt"
	"os"

	"github.com/hillfolk/pzbackup/internal/archive"
)

// RestoreInto replaces worldPath with the contents of b.
//
// The swap is staged so the live save is never left half-written:
//  1. extract to   <world>.pzrestore-new
//  2. rename live  <world> -> <world>.pzrestore-old   (if it exists)
//  3. rename new   -> <world>
//  4. delete old
//
// If anything fails before step 3, the live world is untouched.
func RestoreInto(ctx context.Context, b Backup, worldPath string, onFile func()) error {
	staging := worldPath + ".pzrestore-new"
	old := worldPath + ".pzrestore-old"
	if err := os.RemoveAll(staging); err != nil {
		return err
	}
	if err := archive.Unzip(ctx, b.Path, staging, onFile); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("extract backup: %w", err)
	}

	hadLive := fileExists(worldPath)
	if hadLive {
		if err := os.RemoveAll(old); err != nil {
			return err
		}
		if err := os.Rename(worldPath, old); err != nil {
			_ = os.RemoveAll(staging)
			return fmt.Errorf("move current save aside: %w", err)
		}
	}
	if err := os.Rename(staging, worldPath); err != nil {
		if hadLive {
			_ = os.Rename(old, worldPath) // roll back
		}
		return fmt.Errorf("move restored save into place: %w", err)
	}
	if hadLive {
		return os.RemoveAll(old)
	}
	return nil
}
