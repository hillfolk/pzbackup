package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/hillfolk/pzbackup/internal/zomboid"
)

func touch(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte("zip"), 0o644))
}

func TestListParsesAndSortsNewestFirst(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root)
	touch(t, filepath.Join(root, "Sandbox/W1/20261201-100000.zip"))
	touch(t, filepath.Join(root, "Sandbox/W1/20261203-100000_pre-restore.zip"))
	touch(t, filepath.Join(root, "Sandbox/W1/20261202-100000.2.zip"))
	touch(t, filepath.Join(root, "Outbreak/W2/20261204-100000.zip"))
	touch(t, filepath.Join(root, "Sandbox/W1/not-a-backup.zip"))
	touch(t, filepath.Join(root, "Sandbox/W1/20261205-100000.zip.tmp"))

	all, err := s.List("")
	require.NoError(t, err)
	require.Len(t, all, 4)
	require.Equal(t, "Outbreak/W2/20261204-100000", all[0].ID())

	w1, err := s.List("Sandbox/W1")
	require.NoError(t, err)
	require.Len(t, w1, 3)
	require.Equal(t, TagPreRestore, w1[0].Tag)
	require.Equal(t, "Sandbox/W1/20261202-100000.2", w1[1].ID())
}

func TestListMissingRootIsEmpty(t *testing.T) {
	all, err := NewStore(filepath.Join(t.TempDir(), "nope")).List("")
	require.NoError(t, err)
	require.Empty(t, all)
}

func TestResolve(t *testing.T) {
	root := t.TempDir()
	s := NewStore(root)
	touch(t, filepath.Join(root, "Sandbox/W1/20261201-100000.zip"))
	touch(t, filepath.Join(root, "Sandbox/W1/20261202-100000.zip"))

	b, err := s.Resolve("Sandbox/W1")
	require.NoError(t, err)
	require.Equal(t, "Sandbox/W1/20261202-100000", b.ID(), "world id resolves to newest")

	b, err = s.Resolve("Sandbox/W1/20261201-100000.zip")
	require.NoError(t, err)
	require.Equal(t, "Sandbox/W1/20261201-100000", b.ID())

	_, err = s.Resolve("Sandbox/Nope")
	require.Error(t, err)
}

func TestStateRoundTrip(t *testing.T) {
	s := NewStore(t.TempDir())
	st, err := s.LoadState()
	require.NoError(t, err)
	require.Empty(t, st)

	fp := zomboid.Fingerprint{Files: 3, Size: 42, ModTime: time.Now()}
	st["Sandbox/W1"] = fp
	require.NoError(t, s.SaveState(st))

	got, err := s.LoadState()
	require.NoError(t, err)
	require.True(t, got["Sandbox/W1"].Equal(fp), "JSON round-trip must preserve equality")
}
