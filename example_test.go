package iconsets_test

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/bowerbird-si/goblade-icon-sets/heroicons"
	"github.com/bowerbird-si/goblade-icon-sets/lucide"
)

func Example() {
	svg, err := fs.ReadFile(heroicons.FS(), "o-home.svg")
	if err != nil {
		panic(err)
	}
	fmt.Println(strings.HasPrefix(string(svg), "<svg"))
	// Output: true
}

func Example_lucideEntries() {
	format, name, prefix, _, _, _ := lucide.Set.IconSetMeta()
	fmt.Println(format, name, prefix)
	fmt.Println(len(lucide.Set.IconSetEntries()))
	// Output:
	// 1 lucide lucide
	// 2283
}
