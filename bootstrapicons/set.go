// Package bootstrapicons provides the Bootstrap Icons SVGs.
package bootstrapicons

import (
	"embed"
	"io/fs"

	"github.com/bowerbird-si/goblade-icon-sets"
	"github.com/bowerbird-si/goblade-icon-sets/internal/embedset"
)

const (
	// Format is the static set data format.
	Format = iconsets.Format
	// Name is the registry name of the set.
	Name = "bootstrap-icons"
	// Prefix selects the set in a rendered icon name.
	Prefix = "bi"
	// Source identifies the pinned PHP release and artwork version.
	Source = "davidhsianturi/blade-bootstrap-icons v2.2.0 (Bootstrap Icons 1.13.1)"
	// License gives the SPDX expression for the bundled code and artwork.
	License = "MIT"
)

// Notice contains the upstream attributions and licence terms.
//
//go:embed NOTICE
var Notice string

//go:embed all:svg
var embedded embed.FS

var data = embedset.Open(embedded)

// FS returns the read-only filesystem rooted at this set's SVG directory.
func FS() fs.FS { return data.FS() }

// Set carries metadata and SVG entries for goblade-icons.
var Set = set{}

type set struct{}

// IconSetMeta reports the data format, registry identifiers, source, licence, and notice.
func (set) IconSetMeta() (int, string, string, string, string, string) {
	return Format, Name, Prefix, Source, License, Notice
}

// IconSetEntries returns a fresh slice of key and SVG pairs in key order.
func (set) IconSetEntries() [][2]string { return data.Entries() }
