# Troubleshooting

Find the cause of an unresolved icon name, a missing Font Awesome style, or unexpected classes in rendered SVG markup.

| Symptom | Cause | Fix |
| --- | --- | --- |
| The root package has no `Set` | Registration is per collection or style | Import a package such as `heroicons` or `fa/solid` and pass its `Set` to `icons.MustFromPackage` |
| `fa.Set` is undefined | `fa` contains the shared Font Awesome metadata | Use `solid.Set`, `regular.Set`, or `brands.Set` from the corresponding subpackage |
| `heroicon-home` is missing | The named key needs an optical style | Use `heroicon-o-home`, `heroicon-s-home`, `heroicon-m-home`, or `heroicon-c-home` |
| `feathericon-table` is missing | The pinned Feather PHP release omits the table SVG | Use `lucide-table` or `heroicon-o-table-cells` |
| A missing Tabler icon returns an error | The Go registry needs an explicit fallback | Use [the Tabler recipe](cookbook.md#configure-a-tabler-fallback) and render via the registry or generic Blade component |
| A Tabler, Bootstrap Icons, or Feather SVG has two `class` attributes | The renderer adds your class ahead of the source SVG's own class | For strict XML consumers, use the original file from `FS()` or choose a set whose artwork omits the class |
| `check-assets.py` can't find the revision | Your local twin checkout lacks the Git commit in `sets.toml` | Fetch the pinned commit in that checkout and rerun the checker |

Use the [set reference](sets.md) for prefixes and example names. For an exact list, browse the set's `svg/` directory or call `reg.Names(prefix)` after registering it with goblade-icons.
