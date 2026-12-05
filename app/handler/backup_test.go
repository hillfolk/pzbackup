package handler

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/hillfolk/pzbackup/internal/backup"
	"github.com/hillfolk/pzbackup/internal/progress"
	"github.com/hillfolk/pzbackup/internal/zomboid"
)

// makeSaves builds Saves/Sandbox/W1 and Saves/Outbreak/W2 with old mtimes so
// the --quiet window doesn't skip them.
func makeSaves(t *testing.T) string {
	t.Helper()
	saves := t.TempDir()
	old := time.Now().Add(-time.Hour)
	for _, f := range []string{
		"Sandbox/W1/map_t.bin", "Sandbox/W1/chunkdata/0_0.bin", "Outbreak/W2/players.db",
	} {
		p := filepath.Join(saves, f)
		require.NoError(t, os.MkdirAll(filepath.Dir(p), 0o755))
		require.NoError(t, os.WriteFile(p, []byte("data:"+f), 0o644))
		require.NoError(t, os.Chtimes(p, old, old))
	}
	return saves
}

func newHandler(saves, dest string) *BackupHandler {
	return &BackupHandler{SavesDir: saves, Store: backup.NewStore(dest), Keep: 10, Quiet: 10 * time.Second}
}

func TestBackupOnlyChangedWorlds(t *testing.T) {
	saves, dest := makeSaves(t), t.TempDir()
	h := newHandler(saves, dest)

	res, err := h.Run(context.Background(), &progress.RecordingReporter{})
	require.NoError(t, err)
	require.Len(t, res.BackedUp, 2, "first run backs up every world")

	res, err = h.Run(context.Background(), &progress.RecordingReporter{})
	require.NoError(t, err)
	require.Empty(t, res.BackedUp, "unchanged worlds are skipped")
	require.Equal(t, 2, res.Skipped)

	// Change W1 only.
	p := filepath.Join(saves, "Sandbox/W1/map_t.bin")
	require.NoError(t, os.WriteFile(p, []byte("new player position"), 0o644))
	old := time.Now().Add(-time.Minute)
	require.NoError(t, os.Chtimes(p, old, old))

	res, err = h.Run(context.Background(), &progress.RecordingReporter{})
	require.NoError(t, err)
	require.Len(t, res.BackedUp, 1)
	require.Equal(t, "Sandbox/W1", res.BackedUp[0].WorldID)
}

func TestBackupSkipsWorldStillBeingWritten(t *testing.T) {
	saves, dest := makeSaves(t), t.TempDir()
	// Touch W2 "now": the game is mid-save.
	now := time.Now()
	require.NoError(t, os.Chtimes(filepath.Join(saves, "Outbreak/W2/players.db"), now, now))

	res, err := newHandler(saves, dest).Run(context.Background(), &progress.RecordingReporter{})
	require.NoError(t, err)
	require.Len(t, res.BackedUp, 1)
	require.Equal(t, "Sandbox/W1", res.BackedUp[0].WorldID)
}

func TestRestoreRoundTripKeepsSafetyBackup(t *testing.T) {
	saves, dest := makeSaves(t), t.TempDir()
	h := newHandler(saves, dest)
	res, err := h.Run(context.Background(), &progress.RecordingReporter{})
	require.NoError(t, err)
	var w1 backup.Backup
	for _, b := range res.BackedUp {
		if b.WorldID == "Sandbox/W1" {
			w1 = b
		}
	}

	// Player dies; save is now "bad".
	bad := filepath.Join(saves, "Sandbox/W1/map_t.bin")
	require.NoError(t, os.WriteFile(bad, []byte("dead"), 0o644))

	world := zomboid.World{Mode: "Sandbox", Name: "W1", Path: filepath.Join(saves, "Sandbox/W1")}
	rh := &RestoreHandler{Backup: w1, World: world, Store: h.Store}
	require.NoError(t, rh.Handle(context.Background(), &progress.RecordingReporter{}))

	got, err := os.ReadFile(bad)
	require.NoError(t, err)
	require.Equal(t, "data:Sandbox/W1/map_t.bin", string(got))
	require.NotNil(t, rh.SafetyBk)
	require.Equal(t, backup.TagPreRestore, rh.SafetyBk.Tag)

	// No staging leftovers, and they'd be ignored by Discover anyway.
	worlds, err := zomboid.Discover(saves)
	require.NoError(t, err)
	require.Len(t, worlds, 2)
}

func TestHumanSize(t *testing.T) {
	require.Equal(t, "512 B", HumanSize(512))
	require.Equal(t, "1.5 KB", HumanSize(1536))
	require.Equal(t, "271.0 MB", HumanSize(271*1024*1024))
}
