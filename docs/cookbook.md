# Cookbook

Read embedded files directly, configure the Tabler fallback, and collect attribution from the sets registered by your application.

## Read one SVG without a renderer

Import just the set package when you want the original SVG bytes, for example to write a file at build time or serve it through a static asset handler.

```go
package main

import (
	"io/fs"
	"os"

	"github.com/bowerbird-si/goblade-icon-sets/fa/solid"
)

func main() {
	data, err := fs.ReadFile(solid.FS(), "house.svg")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile("house.svg", data, 0644); err != nil {
		panic(err)
	}
}
```

The filesystem is relative to the set's `svg/` directory. Only the imported Solid package contributes Font Awesome SVGs to this binary. Include the artwork's attribution and terms when distributing the file. [Font Awesome notice](../fa/NOTICE)

## Configure a Tabler fallback

Reproduce the PHP wrapper's `tabler-section` fallback for unknown Tabler keys rendered through the registry.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/goblade-icon-sets/tabler"
	"github.com/bowerbird-si/goblade-icons"
)

func main() {
	set := icons.MustFromPackage(tabler.Set).Fallback("section")
	reg, err := icons.NewBuilder().Set(set).Build()
	if err != nil {
		panic(err)
	}
	svg, err := reg.Icon("tabler-missing-name")
	if err != nil {
		panic(err)
	}
	fmt.Println(svg.ToHTML())
}
```

The fallback key is relative to the set. In Blade, use the generic `<x-icon name="tabler-missing-name" />` form, the `svg` helper, or the `@svg` directive when you want fallbacks. Prefix components require exact names.

## Collect attribution for a distribution

Read the registry notices when building an application's third-party notices page or file. Register the sets used by the app so the registry has their provenance.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/goblade-icon-sets/fa/brands"
	"github.com/bowerbird-si/goblade-icon-sets/fa/solid"
	"github.com/bowerbird-si/goblade-icon-sets/lucide"
	"github.com/bowerbird-si/goblade-icons"
)

func main() {
	reg, err := icons.NewBuilder().
		Set(icons.MustFromPackage(lucide.Set)).
		Set(icons.MustFromPackage(solid.Set)).
		Set(icons.MustFromPackage(brands.Set)).
		Build()
	if err != nil {
		panic(err)
	}
	for _, notice := range reg.Notices() {
		fmt.Printf("%s (%s)\n\n%s\n", notice.Title, notice.SPDX, notice.Text)
	}
}
```

The Solid and Brands packages share one deduplicated Font Awesome notice in the registry. Keep the corresponding licence texts with the notices. If your build removes Font Awesome comments or transforms the artwork, provide equivalent credit, the CC BY 4.0 licence link, and a description of the changes in your distribution. [Font Awesome notice](../fa/NOTICE) · [Licence text](../fa/LICENSES/CC-BY-4.0.txt)
