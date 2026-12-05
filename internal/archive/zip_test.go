package archive

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestZipUnzipRoundTrip(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(src, "a", "b"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(src, "top.bin"), []byte("top"), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(src, "a", "b", "deep.bin"), []byte("deep"), 0o644))

	dst := filepath.Join(t.TempDir(), "out.zip")
	calls := 0
	require.NoError(t, ZipDir(context.Background(), src, dst, func() { calls++ }))
	require.Equal(t, 2, calls)
	_, err := os.Stat(dst + ".tmp")
	require.True(t, os.IsNotExist(err), "tmp file must be renamed away")

	n, err := FileCount(dst)
	require.NoError(t, err)
	require.Equal(t, 2, n)

	out := filepath.Join(t.TempDir(), "restored")
	require.NoError(t, Unzip(context.Background(), dst, out, nil))
	got, err := os.ReadFile(filepath.Join(out, "a", "b", "deep.bin"))
	require.NoError(t, err)
	require.Equal(t, "deep", string(got))
}

func TestZipDirCancelledLeavesNoFile(t *testing.T) {
	src := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(src, "x"), []byte("x"), 0o644))
	dst := filepath.Join(t.TempDir(), "out.zip")

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	require.ErrorIs(t, ZipDir(ctx, src, dst, nil), context.Canceled)
	for _, p := range []string{dst, dst + ".tmp"} {
		_, err := os.Stat(p)
		require.True(t, os.IsNotExist(err), p)
	}
}

func TestUnzipRejectsZipSlip(t *testing.T) {
	evil := filepath.Join(t.TempDir(), "evil.zip")
	f, err := os.Create(evil)
	require.NoError(t, err)
	zw := zip.NewWriter(f)
	w, err := zw.Create("../escape.txt")
	require.NoError(t, err)
	_, _ = w.Write([]byte("pwned"))
	require.NoError(t, zw.Close())
	require.NoError(t, f.Close())

	err = Unzip(context.Background(), evil, filepath.Join(t.TempDir(), "out"), nil)
	require.ErrorContains(t, err, "unsafe path")
}
