package zomboid

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiscover(t *testing.T) {
	saves := t.TempDir()
	for _, d := range []string{
		"Sandbox/2026-11-14_15-25-28", "Sandbox/2026-11-12_01-02-57", "Outbreak/2026-11-19_18-58-47",
		"Sandbox/.hidden", "Sandbox/W.pzrestore-new",
	} {
		require.NoError(t, os.MkdirAll(filepath.Join(saves, d), 0o755))
	}
	require.NoError(t, os.WriteFile(filepath.Join(saves, "Sandbox", "stray.txt"), nil, 0o644))

	worlds, err := Discover(saves)
	require.NoError(t, err)
	var ids []string
	for _, w := range worlds {
		ids = append(ids, w.ID())
	}
	require.Equal(t, []string{
		"Outbreak/2026-11-19_18-58-47", "Sandbox/2026-11-12_01-02-57", "Sandbox/2026-11-14_15-25-28",
	}, ids)
}

func TestScanFingerprintChanges(t *testing.T) {
	dir := t.TempDir()
	_, err := Scan(dir)
	require.Error(t, err, "empty world is an error")

	require.NoError(t, os.WriteFile(filepath.Join(dir, "a.bin"), []byte("abc"), 0o644))
	fp1, err := Scan(dir)
	require.NoError(t, err)
	require.Equal(t, 1, fp1.Files)
	require.EqualValues(t, 3, fp1.Size)

	fp1b, err := Scan(dir)
	require.NoError(t, err)
	require.True(t, fp1.Equal(fp1b))

	require.NoError(t, os.WriteFile(filepath.Join(dir, "b.bin"), []byte("d"), 0o644))
	fp2, err := Scan(dir)
	require.NoError(t, err)
	require.False(t, fp1.Equal(fp2))
}
