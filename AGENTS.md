# goblade-icon-sets

SVG icon data for Go and Goblade. The [design spec](design/SPEC.md) defines the embedding and registry contracts.

This package follows the bowerbird-si [package standards](https://github.com/bowerbird-si/package-kit/blob/8b416dfc6a2a946a566c0adb7120f54e441435e9/STANDARDS.md)
at the kit commit pinned in `kit.toml`. The skills in `.agents/skills/` teach the workflows; read the
matching one before you start:

| Task | Skill |
| --- | --- |
| The spec, decisions, build order | `new-package` |
| `docs/` | `package-docs` |
| The README, badges, claims | `readme` |
| Version bumps, changelog, deprecations | `versioning` |
| Releases | `release-package` |
| Review before a release | `review-port` |
| Kit upgrades | `adopt-kit` |
| Outside issues and pull requests | `triage-contributions` |
| Framework gaps | `upstream-contribution` |

## Rules

- `scripts/kit ci` passes before every pull request.
- Every public item has a doc comment, with an example.
- `design/SPEC.md` is the authority on behaviour. Record each open choice in `design/decisions/`.
- Vendored skills in `.agents/skills/` are never edited here; `kit upgrade` replaces them.
- No telemetry, no network calls the package's purpose doesn't need.
- Maintainers' commits and pull requests carry no AI attribution: no `Co-Authored-By:` trailer naming an AI
  tool and no "Generated with …" line. `.claude/settings.json` turns Claude Code's off, and `oss-check` fails
  such a commit when its Git author name is `Bowerbird SI`. Outside contributions are welcome however they
  were written. When merging one, a maintainer may remove AI attribution from a message, keeping the original
  author and every human co-author trailer.

## SVG updates

- Keep the data module dependency-free. Registration and rendering belong to `goblade-icons`.
- Treat SVGs, notices, and licence files as upstream assets. Copy them byte for byte from the pinned Rust twin.
- Follow [Generating the sets](docs/generating.md) when refreshing artwork. Keep filenames, counts, and attribution in sync with the upstream pins.

## Layout

| Path | What |
| --- | --- |
| `doc.go` | Module version and data format in package `iconsets` |
| `heroicons/`, `lucide/`, `lucidelab/`, `phosphor/`, `tabler/`, `bootstrapicons/`, `feather/` | Standalone SVG sets |
| `fa/` | Font Awesome Free notices and separate Solid, Regular, and Brands packages |
| `internal/embedset/` | Shared embedded filesystem and lazy entries |
| `sets.toml`, `license-sources/` | Upstream pins and licence provenance |
| `docs/` | User documentation, published on oss.bowerbird.si |
| `design/` | Specs, decisions, threat model |
| `kit.toml` | The kit pin and settings |
