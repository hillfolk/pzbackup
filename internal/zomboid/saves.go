// Package zomboid knows the on-disk layout of Project Zomboid saves:
//
//	<Zomboid>/Saves/<GameMode>/<WorldName>/...
//
// e.g. ~/Zomboid/Saves/Sandbox/2026-11-14_15-25-28/map_t.bin
package zomboid

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// World is a single save game folder.
type World struct {
	Mode string // game mode folder, e.g. "Sandbox", "Outbreak"
	Name string // world folder, e.g. "2026-11-14_15-25-28"
	Path string // absolute path to the world folder
}

// ID is the stable "<Mode>/<Name>" identifier used throughout the CLI.
func (w World) ID() string { return w.Mode + "/" + w.Name }

// DefaultSavesDir returns ~/Zomboid/Saves, the default save location on every
// desktop OS the game supports.
func DefaultSavesDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Zomboid", "Saves"), nil
}

// Discover lists every world under savesDir, sorted by ID. Hidden folders and
// stray files are ignored, as are leftovers from an interrupted restore.
func Discover(savesDir string) ([]World, error) {
	modes, err := os.ReadDir(savesDir)
	if err != nil {
		return nil, fmt.Errorf("read saves dir: %w", err)
	}
	var worlds []World
	for _, m := range modes {
		if !m.IsDir() || hidden(m.Name()) {
			continue
		}
		modeDir := filepath.Join(savesDir, m.Name())
		entries, err := os.ReadDir(modeDir)
		if err != nil {
			return nil, fmt.Errorf("read mode dir %s: %w", m.Name(), err)
		}
		for _, e := range entries {
			if !e.IsDir() || hidden(e.Name()) || strings.Contains(e.Name(), ".pzrestore-") {
				continue
			}
			worlds = append(worlds, World{
				Mode: m.Name(),
				Name: e.Name(),
				Path: filepath.Join(modeDir, e.Name()),
			})
		}
	}
	sort.Slice(worlds, func(i, j int) bool { return worlds[i].ID() < worlds[j].ID() })
	return worlds, nil
}

// Find returns the world with the given "<Mode>/<Name>" id.
func Find(worlds []World, id string) (World, bool) {
	for _, w := range worlds {
		if w.ID() == id {
			return w, true
		}
	}
	return World{}, false
}

// Fingerprint is a cheap summary of a world's contents. Two equal fingerprints
// mean "nothing observable changed", which is how we detect both "needs a new
// backup" and "the game wrote to the folder while we were zipping it".
type Fingerprint struct {
	Files   int       `json:"files"`
	Size    int64     `json:"size"`
	ModTime time.Time `json:"mod_time"` // newest mtime of any file
}

// Equal compares fingerprints; mtimes are compared with Equal so monotonic
// clock readings and JSON round-trips don't cause false mismatches.
func (f Fingerprint) Equal(o Fingerprint) bool {
	return f.Files == o.Files && f.Size == o.Size && f.ModTime.Equal(o.ModTime)
}

// Scan walks a world folder and returns its fingerprint.
func Scan(path string) (Fingerprint, error) {
	var fp Fingerprint
	err := filepath.WalkDir(path, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			// A file vanishing mid-walk means the game is saving; surface it so
			// the caller retries later instead of trusting a partial view.
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		fp.Files++
		fp.Size += info.Size()
		if mt := info.ModTime(); mt.After(fp.ModTime) {
			fp.ModTime = mt
		}
		return nil
	})
	if err != nil {
		return Fingerprint{}, fmt.Errorf("scan %s: %w", path, err)
	}
	if fp.Files == 0 {
		return Fingerprint{}, errors.New("world folder is empty")
	}
	return fp, nil
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }
