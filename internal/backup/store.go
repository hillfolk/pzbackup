// Package backup manages the backup directory:
//
//	<Root>/<Mode>/<World>/<YYYYMMDD-HHMMSS>[_<tag>].zip
//	<Root>/.state.json   last backed-up fingerprint per world
package backup

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/hillfolk/pzbackup/internal/archive"
	"github.com/hillfolk/pzbackup/internal/zomboid"
)

const (
	timeLayout = "20060102-150405"
	stateFile  = ".state.json"

	// TagPreRestore marks the safety backup taken right before a restore.
	TagPreRestore = "pre-restore"
)

// Backup is one zip file in the store.
type Backup struct {
	WorldID string    // "<Mode>/<World>"
	Path    string    // absolute path to the .zip
	Created time.Time // parsed from the file name (local time)
	Tag     string    // optional suffix, e.g. "pre-restore"
	Size    int64
}

// ID is "<Mode>/<World>/<file name without .zip>", the handle `restore` accepts.
func (b Backup) ID() string {
	return b.WorldID + "/" + strings.TrimSuffix(filepath.Base(b.Path), ".zip")
}

// Store is a backup directory.
type Store struct {
	Root string
	now  func() time.Time
}

func NewStore(root string) *Store { return &Store{Root: root, now: time.Now} }

// DefaultRoot returns ~/Backup/Zomboid.
func DefaultRoot() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Backup", "Zomboid"), nil
}

// Create zips world into the store. tag may be empty.
func (s *Store) Create(ctx context.Context, w zomboid.World, tag string, onFile func()) (Backup, error) {
	dir := filepath.Join(s.Root, w.Mode, w.Name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Backup{}, err
	}
	created := s.now().Truncate(time.Second)
	path := s.uniquePath(dir, created, tag)
	if err := archive.ZipDir(ctx, w.Path, path, onFile); err != nil {
		return Backup{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return Backup{}, err
	}
	return Backup{WorldID: w.ID(), Path: path, Created: created, Tag: tag, Size: info.Size()}, nil
}

// uniquePath avoids clobbering a backup taken within the same second.
func (s *Store) uniquePath(dir string, t time.Time, tag string) string {
	base := t.Format(timeLayout)
	if tag != "" {
		base += "_" + tag
	}
	p := filepath.Join(dir, base+".zip")
	for i := 2; fileExists(p); i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s.%d.zip", base, i))
	}
	return p
}

// List returns backups newest-first. worldID filters to one world when non-empty.
func (s *Store) List(worldID string) ([]Backup, error) {
	var out []Backup
	err := filepath.WalkDir(s.Root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && path == s.Root {
				return fs.SkipAll // no backups yet
			}
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".zip" {
			return nil
		}
		b, ok := s.parse(path)
		if !ok || (worldID != "" && b.WorldID != worldID) {
			return nil
		}
		if info, err := d.Info(); err == nil {
			b.Size = info.Size()
		}
		out = append(out, b)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Created.After(out[j].Created) })
	return out, err
}

// parse turns <Root>/<Mode>/<World>/<stamp>[_tag][.n].zip into a Backup.
func (s *Store) parse(path string) (Backup, bool) {
	rel, err := filepath.Rel(s.Root, path)
	if err != nil {
		return Backup{}, false
	}
	parts := strings.Split(filepath.ToSlash(rel), "/")
	if len(parts) != 3 {
		return Backup{}, false
	}
	name := strings.TrimSuffix(parts[2], ".zip")
	if i := strings.IndexByte(name, '.'); i >= 0 { // drop ".2" collision suffix
		name = name[:i]
	}
	stamp, tag, _ := strings.Cut(name, "_")
	created, err := time.ParseInLocation(timeLayout, stamp, time.Local)
	if err != nil {
		return Backup{}, false
	}
	return Backup{WorldID: parts[0] + "/" + parts[1], Path: path, Created: created, Tag: tag}, true
}

// Resolve accepts either a backup ID ("Sandbox/World/20261205-093000") or a
// world ID ("Sandbox/World", meaning its newest backup).
func (s *Store) Resolve(ref string) (Backup, error) {
	all, err := s.List("")
	if err != nil {
		return Backup{}, err
	}
	ref = strings.TrimSuffix(strings.Trim(ref, "/"), ".zip")
	for _, b := range all {
		if b.ID() == ref {
			return b, nil
		}
	}
	for _, b := range all { // newest-first, so first match is latest
		if b.WorldID == ref {
			return b, nil
		}
	}
	return Backup{}, fmt.Errorf("no backup matches %q (see `pzbackup list`)", ref)
}

// Delete removes a backup file.
func (s *Store) Delete(b Backup) error { return os.Remove(b.Path) }

// State is the last fingerprint we successfully backed up, per world ID.
type State map[string]zomboid.Fingerprint

func (s *Store) LoadState() (State, error) {
	data, err := os.ReadFile(filepath.Join(s.Root, stateFile))
	if errors.Is(err, fs.ErrNotExist) {
		return State{}, nil
	}
	if err != nil {
		return nil, err
	}
	st := State{}
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("parse %s: %w", stateFile, err)
	}
	return st, nil
}

func (s *Store) SaveState(st State) error {
	if err := os.MkdirAll(s.Root, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.Root, stateFile+".tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.Root, stateFile))
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
