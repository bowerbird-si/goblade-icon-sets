package iconsets_test

import (
	"encoding/xml"
	"io/fs"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade-icon-sets"
	"github.com/bowerbird-si/goblade-icon-sets/bootstrapicons"
	"github.com/bowerbird-si/goblade-icon-sets/fa/brands"
	"github.com/bowerbird-si/goblade-icon-sets/fa/regular"
	"github.com/bowerbird-si/goblade-icon-sets/fa/solid"
	"github.com/bowerbird-si/goblade-icon-sets/feather"
	"github.com/bowerbird-si/goblade-icon-sets/heroicons"
	"github.com/bowerbird-si/goblade-icon-sets/lucide"
	"github.com/bowerbird-si/goblade-icon-sets/lucidelab"
	"github.com/bowerbird-si/goblade-icon-sets/phosphor"
	"github.com/bowerbird-si/goblade-icon-sets/tabler"
)

// This is the goblade-icons StaticSet interface, expressed without a dependency.
type staticSet interface {
	IconSetMeta() (int, string, string, string, string, string)
	IconSetEntries() [][2]string
}

func TestPackagedSets(t *testing.T) {
	if iconsets.Format != 1 {
		t.Fatalf("root data format = %d, want 1", iconsets.Format)
	}
	sets := []struct {
		name, prefix, license string
		count                 int
		set                   staticSet
		files                 fs.FS
	}{
		{"heroicons", "heroicon", "MIT", 1288, heroicons.Set, heroicons.FS()},
		{"lucide", "lucide", "MIT AND ISC", 2283, lucide.Set, lucide.FS()},
		{"lucide-lab", "lucidelab", "MIT AND ISC", 393, lucidelab.Set, lucidelab.FS()},
		{"phosphor", "phosphor", "MIT", 9072, phosphor.Set, phosphor.FS()},
		{"tabler", "tabler", "MIT", 7659, tabler.Set, tabler.FS()},
		{"bootstrap-icons", "bi", "MIT", 2078, bootstrapicons.Set, bootstrapicons.FS()},
		{"feather-icons", "feathericon", "MIT", 286, feather.Set, feather.FS()},
		{"fa-solid", "fas", "MIT AND CC-BY-4.0", 2002, solid.Set, solid.FS()},
		{"fa-regular", "far", "MIT AND CC-BY-4.0", 274, regular.Set, regular.FS()},
		{"fa-brands", "fab", "MIT AND CC-BY-4.0", 612, brands.Set, brands.FS()},
	}

	for _, want := range sets {
		t.Run(want.name, func(t *testing.T) {
			format, name, prefix, source, license, notice := want.set.IconSetMeta()
			if format != iconsets.Format || name != want.name || prefix != want.prefix || license != want.license {
				t.Fatalf("unexpected metadata: format=%d, name=%q, prefix=%q, licence=%q", format, name, prefix, license)
			}
			if strings.TrimSpace(source) == "" || !strings.HasPrefix(notice, source+"\n") {
				t.Fatal("missing source or corresponding notice")
			}

			other := make(chan [][2]string, 1)
			go func() { other <- want.set.IconSetEntries() }()
			entries := want.set.IconSetEntries()
			parallelEntries := <-other
			if len(entries) != want.count || len(parallelEntries) != want.count {
				t.Fatalf("got %d and %d entries, want %d", len(entries), len(parallelEntries), want.count)
			}
			first := entries[0]
			entries[0] = [2]string{"changed", "<svg/>"}
			if parallelEntries[0] != first || want.set.IconSetEntries()[0] != first {
				t.Fatal("a returned slice aliases another call or the cached entries")
			}
			entries[0] = first

			checkArtwork(t, want.files, entries)
		})
	}
}

func checkArtwork(t *testing.T, files fs.FS, entries [][2]string) {
	t.Helper()
	count := 0
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() {
			if !strings.HasSuffix(path, ".svg") {
				t.Errorf("unexpected embedded file %q", path)
			}
			count++
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if count != len(entries) {
		t.Fatalf("filesystem has %d files for %d entries", count, len(entries))
	}

	for i, entry := range entries {
		key, svg := entry[0], entry[1]
		if key == "" || (i > 0 && entries[i-1][0] >= key) {
			t.Fatalf("empty, duplicate, or unsorted key at index %d: %q", i, key)
		}
		path := key + ".svg"
		raw, err := fs.ReadFile(files, path)
		if err != nil {
			t.Fatal(err)
		}
		if svg != string(raw) {
			t.Fatalf("entry %q differs from its embedded file", key)
		}
		var root struct {
			XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
		}
		if err := xml.Unmarshal(raw, &root); err != nil {
			t.Fatalf("invalid SVG %q: %v", key, err)
		}
	}
}
