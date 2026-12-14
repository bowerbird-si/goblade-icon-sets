# Icon set data for Go

goblade-icon-sets provides the original SVGs from eight pinned PHP Blade icon collections. Go applications can read the files directly or register ten static sets with goblade-icons.

## Public API

The root package `iconsets` exports the module's `Version` and the data `Format`, currently 1. Each registerable package exports `Format`, `Name`, `Prefix`, `Source`, `License`, and `Notice`. The [set reference](../docs/sets.md) lists the import paths and prefixes.

Each package's zero-size `Set` implements the renderer's structural contract:

```go
type StaticSet interface {
	IconSetMeta() (format int, name, prefix, source, license, notice string)
	IconSetEntries() [][2]string
}
```

For example, use `icons.MustFromPackage(heroicons.Set)` when building a goblade-icons registry. `IconSetMeta()` supplies the package metadata and embedded notice. The renderer handles naming, rendering, defaults, and fallbacks.

A set's `FS()` returns a read-only filesystem rooted at its embedded `svg/` directory. For example, `fs.ReadFile(heroicons.FS(), "o-home.svg")` reads the pinned artwork. Missing paths return the usual filesystem errors. `IconSetEntries()` returns pairs of slash-separated paths without the `.svg` extension and their unchanged SVG text. The table is sorted by key and built on first use. Calls may run concurrently, and every call returns a separate slice backed by immutable SVG strings.

## Embedding and dependencies

The module uses the Go standard library. The module root carries no SVG payload. Each set embeds its own directory, and each Font Awesome style is a separate package so an import of `fa/solid` embeds only Solid SVGs. The `fa` parent exposes shared provenance and notice metadata.

There is no code generation at build time or filesystem access outside the embedded assets at runtime. The first entry-table request reads the package's embedded SVGs once. Subsequent requests copy the slice of pairs.

## Provenance

[sets.toml](../sets.toml) records the source commits, source archive checksums, and artwork licences. The SVGs, notices, and licence files are copied byte for byte from the pinned oxblade-icon-sets revision recorded there. The twin's generator verifies the original upstream archives and artwork licences. The [generation guide](../docs/generating.md) covers refreshing and verifying the Go copies.
