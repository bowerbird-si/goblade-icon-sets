# The sets

Find the Go import path, render prefix, artwork version, and licence for each of the ten registerable icon packages.

Paths below are relative to `github.com/bowerbird-si/goblade-icon-sets`. A render name joins the package's prefix and the SVG's filename without `.svg` with a hyphen. The [gallery](gallery.md) shows examples.

| Import path | Icons | Prefix | PHP source | Artwork |
| --- | ---: | --- | --- | --- |
| `heroicons` | 1,288 | `heroicon` | blade-ui-kit/blade-heroicons 2.7.0 | Heroicons 2.2.0 |
| `lucide` | 2,283 | `lucide` | mallardduck/blade-lucide-icons 2.0.38 | Lucide 1.66.0 |
| `lucidelab` | 393 | `lucidelab` | mallardduck/blade-lucide-icons 2.0.58 | Lucide Lab 0.2.0 and retained artwork |
| `phosphor` | 9,072 | `phosphor` | codeat3/blade-phosphor-icons 2.4.0 | Phosphor Icons 2.1.1 |
| `tabler` | 7,659 | `tabler` | secondnetwork/blade-tabler-icons v3.54.0 | Tabler Icons 3.54.0 and retained artwork |
| `bootstrapicons` | 2,078 | `bi` | davidhsianturi/blade-bootstrap-icons v2.2.0 | Bootstrap Icons 1.13.1 |
| `feather` | 286 | `feathericon` | brunocfalcao/blade-feather-icons v6.0.4 | Feather 4.29.2 |
| `fa/solid` | 2,002 | `fas` | owenvoke/blade-fontawesome v3.3.1 | Font Awesome Free 7.3.1 and retained artwork |
| `fa/regular` | 274 | `far` | owenvoke/blade-fontawesome v3.3.1 | Font Awesome Free 7.3.1 and retained artwork |
| `fa/brands` | 612 | `fab` | owenvoke/blade-fontawesome v3.3.1 | Font Awesome Free 7.3.1 and retained artwork |

## Heroicons

Use `heroicon-o-home` for outline (24 px), `heroicon-s-home` for solid (24 px), `heroicon-m-home` for mini (20 px), and `heroicon-c-home` for micro (16 px). Micro has 316 icons. The other three styles have 324 each. [Heroicons notice](../heroicons/NOTICE)

## Lucide and Lucide Lab

Use `lucide-map-pin` for the core collection and `lucidelab-airplane-small` for Lab. Lab retains 34 earlier icons. Some keys also appear in core with different artwork, such as `lucidelab-avocado`. [Lucide notice](../lucide/NOTICE) · [Lucide Lab notice](../lucidelab/NOTICE)

## Phosphor

The regular style uses `phosphor-house`. The other styles append `-thin`, `-light`, `-bold`, `-fill`, or `-duotone`. Each style has 1,512 icons. Duotone files retain the pinned artwork's opacity values. [Phosphor notice](../phosphor/NOTICE)

## Tabler

Use `tabler-home` for outline and `tabler-home-filled` for filled. The files behind `tabler-home-f` and `tabler-home-filled` carry the same artwork. An outline name can end in `-f` when F is part of the name, as in `tabler-letter-f`. The package preserves 22 legacy SVG files. Configure `section` as a [fallback](cookbook.md#configure-a-tabler-fallback) when you need the PHP wrapper's default. [Tabler notice](../tabler/NOTICE)

## Bootstrap Icons and Feather

Bootstrap Icons includes separate SVGs for variants such as `bi-alarm` and `bi-alarm-fill`. Feather uses names such as `feathericon-home`. Its pinned PHP release omits `table.svg`, so use another set for a table icon. [Bootstrap Icons notice](../bootstrapicons/NOTICE) · [Feather notice](../feather/NOTICE)

## Font Awesome Free

Import the styles you render and pass `solid.Set`, `regular.Set`, or `brands.Set` to the renderer. The registry names are `fa-solid`, `fa-regular`, and `fa-brands`. Use the prefixes in render names such as `fas-house`, `far-bell`, and `fab-github`.

The PHP wrapper adds `fill="currentColor"` to the SVG root and retains five earlier icons. The SVGs preserve that change and the original attribution comments. [Font Awesome notice](../fa/NOTICE)

## Artwork licences

Heroicons, Phosphor, Tabler, Bootstrap Icons, and Feather use MIT. Lucide uses ISC with MIT terms for artwork derived from Feather. Lucide Lab artwork uses ISC. Font Awesome Free artwork uses CC BY 4.0. Both the Go code and PHP wrappers use MIT. Use the per-set `NOTICE` and `LICENSES/` files for the terms and credits that apply to the artwork you ship. The module versions all packages together. [Root notice](../NOTICE) · [Provenance pins](../sets.toml)
