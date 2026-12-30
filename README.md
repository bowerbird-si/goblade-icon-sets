# goblade-icon-sets

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-icon-sets/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-icon-sets/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-icon-sets) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-icon-sets/) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT AND ISC AND CC-BY-4.0](https://img.shields.io/badge/licence-MIT%20AND%20ISC%20AND%20CC--BY--4.0-blue?style=flat)](#status-and-licence) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Embedded SVG icon sets for Go and Goblade, copied byte for byte from pinned PHP Blade packages.
Import the collections you use and read their files with `io/fs`, or pass their `Set` values
to [goblade-icons](https://github.com/bowerbird-si/goblade-icons) to render them by name.

| Import path suffix | Prefix | Icons |
| --- | --- | ---: |
| `heroicons` | `heroicon` | 1,288 |
| `lucide` | `lucide` | 2,283 |
| `lucidelab` | `lucidelab` | 393 |
| `phosphor` | `phosphor` | 9,072 |
| `tabler` | `tabler` | 7,659 |
| `bootstrapicons` | `bi` | 2,078 |
| `feather` | `feathericon` | 286 |
| `fa/solid` | `fas` | 2,002 |
| `fa/regular` | `far` | 274 |
| `fa/brands` | `fab` | 612 |

The module has zero external dependencies. Importing one Font Awesome style embeds only that style's SVGs.

**Status** is alpha.

## Quick start

```sh
go get github.com/bowerbird-si/goblade-icon-sets@v0.2.0
```

```go
package main

import (
	"fmt"
	"io/fs"

	"github.com/bowerbird-si/goblade-icon-sets/heroicons"
)

func main() {
	svg, err := fs.ReadFile(heroicons.FS(), "o-home.svg")
	if err != nil {
		panic(err)
	}
	fmt.Println(string(svg))
}
```

Run it with `go run .` to print the original Heroicons outline home SVG. CI runs the same filesystem
lookup through the [Go example](example_test.go).

## Installation and configuration

For rendering, register the set with `icons.MustFromPackage(heroicons.Set)`. See [Getting started](docs/getting-started.md)
for a runnable renderer example and Blade setup, and [The sets](docs/sets.md) for sources, licences, and key conventions.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-icon-sets` | none | — | — | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
3 tests (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`oxblade-icon-sets`](https://github.com/bowerbird-si/oxblade-icon-sets) ([docs](https://oss.bowerbird.si/oxblade-icon-sets/)): the Rust version of this package.
- [`goblade-icons`](https://github.com/bowerbird-si/goblade-icons): inline SVG renderer and Blade integration for these icon sets.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): blade template engine for Go.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

- [Heroicons](https://github.com/tailwindlabs/heroicons) by Tailwind Labs (MIT), through [blade-ui-kit/blade-heroicons](https://github.com/driesvints/blade-heroicons) (MIT).
- [Lucide](https://github.com/lucide-icons/lucide) and [Lucide Lab](https://github.com/lucide-icons/lucide-lab) (ISC, with MIT for icons derived from Feather), through [mallardduck/blade-lucide-icons](https://github.com/mallardduck/blade-lucide-icons) (MIT).
- [Phosphor](https://github.com/phosphor-icons/core) by Phosphor Icons (MIT), through [codeat3/blade-phosphor-icons](https://github.com/codeat3/blade-phosphor-icons) (MIT).
- [Tabler Icons](https://github.com/tabler/tabler-icons) (MIT), through [secondnetwork/blade-tabler-icons](https://github.com/secondnetwork/blade-tabler-icons) (MIT).
- [Bootstrap Icons](https://github.com/twbs/icons) (MIT), through [davidhsianturi/blade-bootstrap-icons](https://github.com/davidhsianturi/blade-bootstrap-icons) (MIT).
- [Feather](https://github.com/feathericons/feather) (MIT), through [brunocfalcao/blade-feather-icons](https://github.com/brunocfalcao/blade-feather-icons) (MIT).
- [Font Awesome Free](https://github.com/FortAwesome/Font-Awesome) by Fonticons, Inc. (CC BY 4.0 for the icons), through [owenvoke/blade-fontawesome](https://github.com/owenvoke/blade-fontawesome) (MIT).

Full upstream notices and licence texts ship in [NOTICE](NOTICE), [LICENSES/](LICENSES/), and each set package (`<set>/NOTICE` and `<set>/LICENSES/`). Pinned commits and checksums are recorded in [sets.toml](sets.toml).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: `MIT AND ISC AND CC-BY-4.0`. See the [MIT licence](LICENSE). See [NOTICE](NOTICE) and [LICENSES/](LICENSES/) for third-party licences.
<!-- /kit:licence -->
