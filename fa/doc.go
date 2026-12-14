// Package fa exposes shared Font Awesome Free metadata.
// Import solid, regular, or brands to use the SVGs for that style.
package fa

import (
	_ "embed"

	"github.com/bowerbird-si/goblade-icon-sets"
)

// Format is the format of the Font Awesome Free sets.
const Format = iconsets.Format

// Source identifies the pinned PHP release and artwork version.
const Source = "owenvoke/blade-fontawesome v3.3.1 (Font Awesome Free 7.3.1)"

// License is the SPDX expression for the bundled code and artwork.
const License = "MIT AND CC-BY-4.0"

// Notice contains the Font Awesome Free attribution and licence terms.
//
//go:embed NOTICE
var Notice string
