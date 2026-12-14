# Getting started

Install goblade-icon-sets, register Heroicons with goblade-icons, and render a decorative home icon from Go or a Goblade template.

You need Go 1.27 or later. Run this in your application module:

```sh
go get github.com/bowerbird-si/goblade-icon-sets@v0.1.0 github.com/bowerbird-si/goblade-icons@v0.1.0
```

Save this as `main.go` and run `go run .`:

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/goblade-icon-sets/heroicons"
	"github.com/bowerbird-si/goblade-icons"
)

func main() {
	reg, err := icons.NewBuilder().
		Set(icons.MustFromPackage(heroicons.Set)).
		Build()
	if err != nil {
		panic(err)
	}
	icon, err := reg.SVG("heroicon-o-home", "size-6", icons.Attributes{})
	if err != nil {
		panic(err)
	}
	fmt.Println(icon.ToHTML())
}
```

The renderer prints the outline home SVG with `class="size-6"` (Heroicons artwork already includes `aria-hidden="true"`). Use `FromPackage` to handle unsupported data formats as errors. Use `MustFromPackage` for known packages at application startup.

## Use the same registry in Blade

Create your Goblade environment with `goblade.NewEnvironment(blade.Extensions(reg)...)`. Import `blade` from `github.com/bowerbird-si/goblade-icons/blade`. Then use the registered prefix in templates:

```blade
<x-heroicon-o-home class="size-6" />
{{ svg('heroicon-o-home', 'size-6') }}
```

Add more sets with another `Set` call on the builder. Find import paths and naming conventions in [The sets](sets.md), or open the [Cookbook](cookbook.md) for fallbacks and licence notices.
