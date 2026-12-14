// Package embedset loads the files embedded by each icon set package.
package embedset

import (
	"embed"
	"io/fs"
	"slices"
	"strings"
	"sync"
)

// Data holds a set's filesystem and its lazily loaded entries.
type Data struct {
	files   fs.FS
	entries func() [][2]string
}

// Open roots the filesystem at the embedded svg directory.
func Open(embedded embed.FS) Data {
	files, err := fs.Sub(embedded, "svg")
	if err != nil {
		panic(err)
	}
	return Data{files: files, entries: sync.OnceValue(func() [][2]string {
		return readEntries(files)
	})}
}

// FS returns the read-only filesystem of SVG files.
func (d Data) FS() fs.FS { return d.files }

// Entries returns a separate copy of the sorted pairs.
func (d Data) Entries() [][2]string { return slices.Clone(d.entries()) }

func readEntries(files fs.FS) [][2]string {
	var entries [][2]string
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".svg") {
			return err
		}
		svg, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		entries = append(entries, [2]string{strings.TrimSuffix(path, ".svg"), string(svg)})
		return nil
	})
	if err != nil {
		panic(err)
	}
	// A file and a directory may share a stem, so walk order can differ from key order.
	slices.SortFunc(entries, func(a, b [2]string) int { return strings.Compare(a[0], b[0]) })
	return entries
}
