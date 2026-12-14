# Generating the sets

The Go packages embed copies of reviewed SVGs from oxblade-icon-sets. Verify the artwork and attribution files against the pinned Git revision.

## Verify the Go copies

From the module root, use Python 3.11 or later and give the checker a local checkout of the Rust twin:

```sh
python3 scripts/check-assets.py ../oxblade-icon-sets
```

The checker reads the commit recorded in [sets.toml](../sets.toml) from Git. The checkout can be on any branch with that revision available locally. It compares all SVG bytes, counts, set notices, and licence files, and reports missing, changed, or extra files in the copied SVG and licence directories.

## Refresh a set

1. Review the upstream PHP archive and artwork changes in the Rust twin. Its generator verifies the pinned archive and licence checksums, validates SVG structure and attributed comments, and checks the expected icon count. [Rust generation guide](https://github.com/bowerbird-si/oxblade-icon-sets/blob/2f7aa66164d9f10a6c88dc0f7e23cf154b9497aa/docs/generating.md)
2. Update the Rust revision and upstream pins in [sets.toml](../sets.toml). The `twin_crate` fields identify source directories under the twin's `crates/`, and `directory` gives the corresponding Go package directory.
3. Copy the reviewed `svg/`, `NOTICE`, and `LICENSES/` from that revision. For Font Awesome, split `svg/<style>/` into `fa/<style>/svg/` and copy the shared notice into each style package as well as `fa/`. Keep the licence texts in `fa/LICENSES/`. Remove obsolete copied files and update package metadata, counts, and notices for changed sources.
4. Run the checker and `go test ./...`. Review the changes to the root and per-set notices alongside the artwork changes.
