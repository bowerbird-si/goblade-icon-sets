# Icon gallery

Preview Heroicons and Lucide glyphs, copy exact Blade icon names, and jump to the complete name indexes and licence notices.

The previews use the pinned Heroicons and Lucide SVGs. Each glyph inherits the surrounding text colour through `currentColor`.

<div class="icon-sets-bar">
<div class="icon-set-summary">
<p class="icon-set-summary__head"><a href="#heroicons">Heroicons</a> <code>heroicons</code></p>
<p class="icon-set-summary__meta">1,288 icons · 4 styles (outline, solid, mini, micro) · prefix <code>heroicon</code> · MIT</p>
<p class="icon-set-summary__links"><a href="#heroicons">Preview</a> <a href="../heroicons/svg">All 1,288 SVGs</a> <a href="../heroicons/NOTICE">NOTICE</a></p>
</div>
<div class="icon-set-summary">
<p class="icon-set-summary__head"><a href="#lucide">Lucide</a> <code>lucide</code></p>
<p class="icon-set-summary__meta">2,283 icons (no Lucide Lab) · 24 px outline · prefix <code>lucide</code> · ISC &amp; Feather MIT</p>
<p class="icon-set-summary__links"><a href="#lucide">Preview</a> <a href="../lucide/svg">All 2,283 SVGs</a> <a href="../lucide/NOTICE">NOTICE</a></p>
</div>
</div>

<style data-pagefind-ignore>
.icon-sets-bar {
  display: grid;
  gap: 12px;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  margin: 1em 0 1.5em;
}
.icon-set-summary {
  padding: 14px 16px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--paper);
}
.prose .icon-set-summary__head {
  margin: 0 0 6px;
  font-weight: 600;
  font-size: 1rem;
  display: flex;
  flex-wrap: wrap;
  align-items: baseline;
  gap: 6px 10px;
}
.prose .icon-set-summary__meta {
  margin: 0 0 10px;
  font-size: 0.88rem;
  color: var(--ink-muted);
}
.prose .icon-set-summary__links {
  margin: 0;
  font-size: 0.88rem;
  display: flex;
  flex-wrap: wrap;
  gap: 4px 12px;
}
.prose .icon-grid,
.prose .icon-compare__grid {
  list-style: none;
  margin: 0.9em 0 1.4em;
  padding: 0;
  display: grid;
  gap: 10px;
  grid-template-columns: repeat(auto-fill, minmax(156px, 1fr));
}
.prose .icon-compare__grid {
  margin: 0;
  grid-template-columns: repeat(4, minmax(0, 1fr));
}
.prose .icon-grid li,
.prose .icon-compare__grid li {
  margin-top: 0;
}
.icon-compare {
  display: grid;
  gap: 12px;
  margin: 0.9em 0 1.5em;
}
.icon-compare__group {
  padding: 12px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--paper);
}
.prose .icon-compare__title {
  margin: 0 0 10px;
  font: 600 0.85rem/1.3 var(--mono);
  color: var(--ink-muted);
}
.icon-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding: 12px 10px;
  border: 1px solid var(--line);
  border-radius: var(--radius);
  background: var(--paper);
  min-width: 0;
}
.icon-compare__group .icon-card {
  background: var(--canvas);
}
.icon-card__well {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 40px;
  height: 40px;
  border-radius: 8px;
  border: 1px solid var(--line);
  background: var(--canvas);
  color: var(--ink);
  flex: none;
}
.icon-compare__group .icon-card__well {
  background: var(--paper);
}
.icon-glyph {
  display: inline-flex;
  align-items: center;
  justify-content: center;
}
.icon-glyph svg {
  display: block;
  flex: none;
}
.icon-glyph--24 svg { width: 24px; height: 24px; }
.icon-glyph--20 svg { width: 20px; height: 20px; }
.icon-glyph--16 svg { width: 16px; height: 16px; }
.prose .icon-card__name {
  font-size: 0.76rem;
  line-height: 1.35;
  padding: 0.16em 0.42em;
  text-align: center;
  max-width: 100%;
  overflow-wrap: anywhere;
  user-select: all;
}
.icon-card__meta {
  font-size: 0.74rem;
  line-height: 1.25;
  color: var(--ink-muted);
  text-align: center;
}
@media (max-width: 640px) {
  .icon-sets-bar {
    grid-template-columns: 1fr;
  }
  .prose .icon-compare__grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}
@media (max-width: 420px) {
  .prose .icon-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }
  .icon-card {
    padding: 10px 8px;
  }
}
</style>

## Using these names in Blade

Click any icon name below to select the full Blade name. Pass the same name to `reg.SVG` in Go or use it in a Goblade template:

```blade
<x-heroicon-o-home class="size-6" />
<x-heroicon-s-bell class="size-6" />
<x-heroicon-m-check-circle class="size-5" />
<x-heroicon-c-plus class="size-4" />
<x-lucide-map-pin class="size-5" />
```

You can also pass the same name to the helper (`svg('lucide-map-pin', 'size-5')`), the `@svg` directive, or `<x-icon name="lucide-map-pin" class="size-5" />`. See [Getting started](getting-started.md) to register the sets and [The sets](sets.md) for versions and naming rules.

## Heroicons


### Four styles compared

Heroicons ships up to four optical styles per icon: `heroicon-o-*` (outline, 24 px), `heroicon-s-*` (solid, 24 px), `heroicon-m-*` (mini, 20 px) and `heroicon-c-*` (micro, 16 px). Each preview below renders at its native pixel size inside a 40 px box so you can compare stroke weight and scale directly.

<div class="icon-compare" data-pagefind-ignore>
  <section class="icon-compare__group" aria-label="Heroicons home in four styles">
    <p class="icon-compare__title">home</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m2.25 12 8.954-8.955c.44-.439 1.152-.439 1.591 0L21.75 12M4.5 9.75v10.125c0 .621.504 1.125 1.125 1.125H9.75v-4.875c0-.621.504-1.125 1.125-1.125h2.25c.621 0 1.125.504 1.125 1.125V21h4.125c.621 0 1.125-.504 1.125-1.125V9.75M8.25 21h8.25"/></svg></span></span><code class="icon-card__name">heroicon-o-home</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path d="M11.47 3.841a.75.75 0 0 1 1.06 0l8.69 8.69a.75.75 0 1 0 1.06-1.061l-8.689-8.69a2.25 2.25 0 0 0-3.182 0l-8.69 8.69a.75.75 0 1 0 1.061 1.06l8.69-8.689Z"/><path d="m12 5.432 8.159 8.159c.03.03.06.058.091.086v6.198c0 1.035-.84 1.875-1.875 1.875H15a.75.75 0 0 1-.75-.75v-4.5a.75.75 0 0 0-.75-.75h-3a.75.75 0 0 0-.75.75V21a.75.75 0 0 1-.75.75H5.625a1.875 1.875 0 0 1-1.875-1.875v-6.198a2.29 2.29 0 0 0 .091-.086L12 5.432Z"/></svg></span></span><code class="icon-card__name">heroicon-s-home</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9.293 2.293a1 1 0 0 1 1.414 0l7 7A1 1 0 0 1 17 11h-1v6a1 1 0 0 1-1 1h-2a1 1 0 0 1-1-1v-3a1 1 0 0 0-1-1H9a1 1 0 0 0-1 1v3a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1v-6H3a1 1 0 0 1-.707-1.707l7-7Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-home</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path d="M8.543 2.232a.75.75 0 0 0-1.085 0l-5.25 5.5A.75.75 0 0 0 2.75 9H4v4a1 1 0 0 0 1 1h1a1 1 0 0 0 1-1v-1a1 1 0 1 1 2 0v1a1 1 0 0 0 1 1h1a1 1 0 0 0 1-1V9h1.25a.75.75 0 0 0 .543-1.268l-5.25-5.5Z"/></svg></span></span><code class="icon-card__name">heroicon-c-home</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
  <section class="icon-compare__group" aria-label="Heroicons magnifying-glass in four styles">
    <p class="icon-compare__title">magnifying-glass</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m21 21-5.197-5.197m0 0A7.5 7.5 0 1 0 5.196 5.196a7.5 7.5 0 0 0 10.607 10.607Z"/></svg></span></span><code class="icon-card__name">heroicon-o-magnifying-glass</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M10.5 3.75a6.75 6.75 0 1 0 0 13.5 6.75 6.75 0 0 0 0-13.5ZM2.25 10.5a8.25 8.25 0 1 1 14.59 5.28l4.69 4.69a.75.75 0 1 1-1.06 1.06l-4.69-4.69A8.25 8.25 0 0 1 2.25 10.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-magnifying-glass</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9 3.5a5.5 5.5 0 1 0 0 11 5.5 5.5 0 0 0 0-11ZM2 9a7 7 0 1 1 12.452 4.391l3.328 3.329a.75.75 0 1 1-1.06 1.06l-3.329-3.328A7 7 0 0 1 2 9Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-magnifying-glass</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9.965 11.026a5 5 0 1 1 1.06-1.06l2.755 2.754a.75.75 0 1 1-1.06 1.06l-2.755-2.754ZM10.5 7a3.5 3.5 0 1 1-7 0 3.5 3.5 0 0 1 7 0Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-c-magnifying-glass</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
  <section class="icon-compare__group" aria-label="Heroicons bell in four styles">
    <p class="icon-compare__title">bell</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M14.857 17.082a23.848 23.848 0 0 0 5.454-1.31A8.967 8.967 0 0 1 18 9.75V9A6 6 0 0 0 6 9v.75a8.967 8.967 0 0 1-2.312 6.022c1.733.64 3.56 1.085 5.455 1.31m5.714 0a24.255 24.255 0 0 1-5.714 0m5.714 0a3 3 0 1 1-5.714 0"/></svg></span></span><code class="icon-card__name">heroicon-o-bell</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M5.25 9a6.75 6.75 0 0 1 13.5 0v.75c0 2.123.8 4.057 2.118 5.52a.75.75 0 0 1-.297 1.206c-1.544.57-3.16.99-4.831 1.243a3.75 3.75 0 1 1-7.48 0 24.585 24.585 0 0 1-4.831-1.244.75.75 0 0 1-.298-1.205A8.217 8.217 0 0 0 5.25 9.75V9Zm4.502 8.9a2.25 2.25 0 1 0 4.496 0 25.057 25.057 0 0 1-4.496 0Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-bell</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M10 2a6 6 0 0 0-6 6c0 1.887-.454 3.665-1.257 5.234a.75.75 0 0 0 .515 1.076 32.91 32.91 0 0 0 3.256.508 3.5 3.5 0 0 0 6.972 0 32.903 32.903 0 0 0 3.256-.508.75.75 0 0 0 .515-1.076A11.448 11.448 0 0 1 16 8a6 6 0 0 0-6-6ZM8.05 14.943a33.54 33.54 0 0 0 3.9 0 2 2 0 0 1-3.9 0Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-bell</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M12 5a4 4 0 0 0-8 0v2.379a1.5 1.5 0 0 1-.44 1.06L2.294 9.707a1 1 0 0 0-.293.707V11a1 1 0 0 0 1 1h2a3 3 0 1 0 6 0h2a1 1 0 0 0 1-1v-.586a1 1 0 0 0-.293-.707L12.44 8.44A1.5 1.5 0 0 1 12 7.38V5Zm-5.5 7a1.5 1.5 0 0 0 3 0h-3Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-c-bell</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
  <section class="icon-compare__group" aria-label="Heroicons cog-6-tooth in four styles">
    <p class="icon-compare__title">cog-6-tooth</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M9.594 3.94c.09-.542.56-.94 1.11-.94h2.593c.55 0 1.02.398 1.11.94l.213 1.281c.063.374.313.686.645.87.074.04.147.083.22.127.325.196.72.257 1.075.124l1.217-.456a1.125 1.125 0 0 1 1.37.49l1.296 2.247a1.125 1.125 0 0 1-.26 1.431l-1.003.827c-.293.241-.438.613-.43.992a7.723 7.723 0 0 1 0 .255c-.008.378.137.75.43.991l1.004.827c.424.35.534.955.26 1.43l-1.298 2.247a1.125 1.125 0 0 1-1.369.491l-1.217-.456c-.355-.133-.75-.072-1.076.124a6.47 6.47 0 0 1-.22.128c-.331.183-.581.495-.644.869l-.213 1.281c-.09.543-.56.94-1.11.94h-2.594c-.55 0-1.019-.398-1.11-.94l-.213-1.281c-.062-.374-.312-.686-.644-.87a6.52 6.52 0 0 1-.22-.127c-.325-.196-.72-.257-1.076-.124l-1.217.456a1.125 1.125 0 0 1-1.369-.49l-1.297-2.247a1.125 1.125 0 0 1 .26-1.431l1.004-.827c.292-.24.437-.613.43-.991a6.932 6.932 0 0 1 0-.255c.007-.38-.138-.751-.43-.992l-1.004-.827a1.125 1.125 0 0 1-.26-1.43l1.297-2.247a1.125 1.125 0 0 1 1.37-.491l1.216.456c.356.133.751.072 1.076-.124.072-.044.146-.086.22-.128.332-.183.582-.495.644-.869l.214-1.28Z"/><path stroke-linecap="round" stroke-linejoin="round" d="M15 12a3 3 0 1 1-6 0 3 3 0 0 1 6 0Z"/></svg></span></span><code class="icon-card__name">heroicon-o-cog-6-tooth</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M11.078 2.25c-.917 0-1.699.663-1.85 1.567L9.05 4.889c-.02.12-.115.26-.297.348a7.493 7.493 0 0 0-.986.57c-.166.115-.334.126-.45.083L6.3 5.508a1.875 1.875 0 0 0-2.282.819l-.922 1.597a1.875 1.875 0 0 0 .432 2.385l.84.692c.095.078.17.229.154.43a7.598 7.598 0 0 0 0 1.139c.015.2-.059.352-.153.43l-.841.692a1.875 1.875 0 0 0-.432 2.385l.922 1.597a1.875 1.875 0 0 0 2.282.818l1.019-.382c.115-.043.283-.031.45.082.312.214.641.405.985.57.182.088.277.228.297.35l.178 1.071c.151.904.933 1.567 1.85 1.567h1.844c.916 0 1.699-.663 1.85-1.567l.178-1.072c.02-.12.114-.26.297-.349.344-.165.673-.356.985-.57.167-.114.335-.125.45-.082l1.02.382a1.875 1.875 0 0 0 2.28-.819l.923-1.597a1.875 1.875 0 0 0-.432-2.385l-.84-.692c-.095-.078-.17-.229-.154-.43a7.614 7.614 0 0 0 0-1.139c-.016-.2.059-.352.153-.43l.84-.692c.708-.582.891-1.59.433-2.385l-.922-1.597a1.875 1.875 0 0 0-2.282-.818l-1.02.382c-.114.043-.282.031-.449-.083a7.49 7.49 0 0 0-.985-.57c-.183-.087-.277-.227-.297-.348l-.179-1.072a1.875 1.875 0 0 0-1.85-1.567h-1.843ZM12 15.75a3.75 3.75 0 1 0 0-7.5 3.75 3.75 0 0 0 0 7.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-cog-6-tooth</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M7.84 1.804A1 1 0 0 1 8.82 1h2.36a1 1 0 0 1 .98.804l.331 1.652a6.993 6.993 0 0 1 1.929 1.115l1.598-.54a1 1 0 0 1 1.186.447l1.18 2.044a1 1 0 0 1-.205 1.251l-1.267 1.113a7.047 7.047 0 0 1 0 2.228l1.267 1.113a1 1 0 0 1 .206 1.25l-1.18 2.045a1 1 0 0 1-1.187.447l-1.598-.54a6.993 6.993 0 0 1-1.929 1.115l-.33 1.652a1 1 0 0 1-.98.804H8.82a1 1 0 0 1-.98-.804l-.331-1.652a6.993 6.993 0 0 1-1.929-1.115l-1.598.54a1 1 0 0 1-1.186-.447l-1.18-2.044a1 1 0 0 1 .205-1.251l1.267-1.114a7.05 7.05 0 0 1 0-2.227L1.821 7.773a1 1 0 0 1-.206-1.25l1.18-2.045a1 1 0 0 1 1.187-.447l1.598.54A6.992 6.992 0 0 1 7.51 3.456l.33-1.652ZM10 13a3 3 0 1 0 0-6 3 3 0 0 0 0 6Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-cog-6-tooth</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M6.455 1.45A.5.5 0 0 1 6.952 1h2.096a.5.5 0 0 1 .497.45l.186 1.858a4.996 4.996 0 0 1 1.466.848l1.703-.769a.5.5 0 0 1 .639.206l1.047 1.814a.5.5 0 0 1-.14.656l-1.517 1.09a5.026 5.026 0 0 1 0 1.694l1.516 1.09a.5.5 0 0 1 .141.656l-1.047 1.814a.5.5 0 0 1-.639.206l-1.703-.768c-.433.36-.928.649-1.466.847l-.186 1.858a.5.5 0 0 1-.497.45H6.952a.5.5 0 0 1-.497-.45l-.186-1.858a4.993 4.993 0 0 1-1.466-.848l-1.703.769a.5.5 0 0 1-.639-.206l-1.047-1.814a.5.5 0 0 1 .14-.656l1.517-1.09a5.033 5.033 0 0 1 0-1.694l-1.516-1.09a.5.5 0 0 1-.141-.656L2.46 3.593a.5.5 0 0 1 .639-.206l1.703.769c.433-.36.928-.65 1.466-.848l.186-1.858Zm-.177 7.567-.022-.037a2 2 0 0 1 3.466-1.997l.022.037a2 2 0 0 1-3.466 1.997Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-c-cog-6-tooth</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
  <section class="icon-compare__group" aria-label="Heroicons check-circle in four styles">
    <p class="icon-compare__title">check-circle</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M9 12.75 11.25 15 15 9.75M21 12a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z"/></svg></span></span><code class="icon-card__name">heroicon-o-check-circle</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M2.25 12c0-5.385 4.365-9.75 9.75-9.75s9.75 4.365 9.75 9.75-4.365 9.75-9.75 9.75S2.25 17.385 2.25 12Zm13.36-1.814a.75.75 0 1 0-1.22-.872l-3.236 4.53L9.53 12.22a.75.75 0 0 0-1.06 1.06l2.25 2.25a.75.75 0 0 0 1.14-.094l3.75-5.25Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-check-circle</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M10 18a8 8 0 1 0 0-16 8 8 0 0 0 0 16Zm3.857-9.809a.75.75 0 0 0-1.214-.882l-3.483 4.79-1.88-1.88a.75.75 0 1 0-1.06 1.061l2.5 2.5a.75.75 0 0 0 1.137-.089l4-5.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-check-circle</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M8 15A7 7 0 1 0 8 1a7 7 0 0 0 0 14Zm3.844-8.791a.75.75 0 0 0-1.188-.918l-3.7 4.79-1.649-1.833a.75.75 0 1 0-1.114 1.004l2.25 2.5a.75.75 0 0 0 1.15-.043l4.25-5.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-c-check-circle</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
  <section class="icon-compare__group" aria-label="Heroicons trash in four styles">
    <p class="icon-compare__title">trash</p>
    <ul class="icon-compare__grid">
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m14.74 9-.346 9m-4.788 0L9.26 9m9.968-3.21c.342.052.682.107 1.022.166m-1.022-.165L18.16 19.673a2.25 2.25 0 0 1-2.244 2.077H8.084a2.25 2.25 0 0 1-2.244-2.077L4.772 5.79m14.456 0a48.108 48.108 0 0 0-3.478-.397m-12 .562c.34-.059.68-.114 1.022-.165m0 0a48.11 48.11 0 0 1 3.478-.397m7.5 0v-.916c0-1.18-.91-2.164-2.09-2.201a51.964 51.964 0 0 0-3.32 0c-1.18.037-2.09 1.022-2.09 2.201v.916m7.5 0a48.667 48.667 0 0 0-7.5 0"/></svg></span></span><code class="icon-card__name">heroicon-o-trash</code><span class="icon-card__meta">Outline · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M16.5 4.478v.227a48.816 48.816 0 0 1 3.878.512.75.75 0 1 1-.256 1.478l-.209-.035-1.005 13.07a3 3 0 0 1-2.991 2.77H8.084a3 3 0 0 1-2.991-2.77L4.087 6.66l-.209.035a.75.75 0 0 1-.256-1.478A48.567 48.567 0 0 1 7.5 4.705v-.227c0-1.564 1.213-2.9 2.816-2.951a52.662 52.662 0 0 1 3.369 0c1.603.051 2.815 1.387 2.815 2.951Zm-6.136-1.452a51.196 51.196 0 0 1 3.273 0C14.39 3.05 15 3.684 15 4.478v.113a49.488 49.488 0 0 0-6 0v-.113c0-.794.609-1.428 1.364-1.452Zm-.355 5.945a.75.75 0 1 0-1.5.058l.347 9a.75.75 0 1 0 1.499-.058l-.346-9Zm5.48.058a.75.75 0 1 0-1.498-.058l-.347 9a.75.75 0 0 0 1.5.058l.345-9Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-trash</code><span class="icon-card__meta">Solid · 24 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--20"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 20 20" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M8.75 1A2.75 2.75 0 0 0 6 3.75v.443c-.795.077-1.584.176-2.365.298a.75.75 0 1 0 .23 1.482l.149-.022.841 10.518A2.75 2.75 0 0 0 7.596 19h4.807a2.75 2.75 0 0 0 2.742-2.53l.841-10.52.149.023a.75.75 0 0 0 .23-1.482A41.03 41.03 0 0 0 14 4.193V3.75A2.75 2.75 0 0 0 11.25 1h-2.5ZM10 4c.84 0 1.673.025 2.5.075V3.75c0-.69-.56-1.25-1.25-1.25h-2.5c-.69 0-1.25.56-1.25 1.25v.325C8.327 4.025 9.16 4 10 4ZM8.58 7.72a.75.75 0 0 0-1.5.06l.3 7.5a.75.75 0 1 0 1.5-.06l-.3-7.5Zm4.34.06a.75.75 0 1 0-1.5-.06l-.3 7.5a.75.75 0 1 0 1.5.06l.3-7.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-m-trash</code><span class="icon-card__meta">Mini · 20 px</span></li>
      <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--16"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M5 3.25V4H2.75a.75.75 0 0 0 0 1.5h.3l.815 8.15A1.5 1.5 0 0 0 5.357 15h5.285a1.5 1.5 0 0 0 1.493-1.35l.815-8.15h.3a.75.75 0 0 0 0-1.5H11v-.75A2.25 2.25 0 0 0 8.75 1h-1.5A2.25 2.25 0 0 0 5 3.25Zm2.25-.75a.75.75 0 0 0-.75.75V4h3v-.75a.75.75 0 0 0-.75-.75h-1.5ZM6.05 6a.75.75 0 0 1 .787.713l.275 5.5a.75.75 0 0 1-1.498.075l-.275-5.5A.75.75 0 0 1 6.05 6Zm3.9 0a.75.75 0 0 1 .712.787l-.275 5.5a.75.75 0 0 1-1.498-.075l.275-5.5a.75.75 0 0 1 .786-.711Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-c-trash</code><span class="icon-card__meta">Micro · 16 px</span></li>
    </ul>
  </section>
</div>

### Curated Heroicons

Twenty-eight everyday Heroicons in outline (`heroicon-o-*`) and solid (`heroicon-s-*`) styles, all at their native 24 px grid.

<ul class="icon-grid" data-pagefind-ignore>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M3.75 6.75h16.5M3.75 12h16.5m-16.5 5.25h16.5"/></svg></span></span><code class="icon-card__name">heroicon-o-bars-3</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M6 18 18 6M6 6l12 12"/></svg></span></span><code class="icon-card__name">heroicon-o-x-mark</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m8.25 4.5 7.5 7.5-7.5 7.5"/></svg></span></span><code class="icon-card__name">heroicon-o-chevron-right</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M13.5 4.5 21 12m0 0-7.5 7.5M21 12H3"/></svg></span></span><code class="icon-card__name">heroicon-o-arrow-right</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5M16.5 12 12 16.5m0 0L7.5 12m4.5 4.5V3"/></svg></span></span><code class="icon-card__name">heroicon-o-arrow-down-tray</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M3 16.5v2.25A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75V16.5m-13.5-9L12 3m0 0 4.5 4.5M12 3v13.5"/></svg></span></span><code class="icon-card__name">heroicon-o-arrow-up-tray</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M12 4.5v15m7.5-7.5h-15"/></svg></span></span><code class="icon-card__name">heroicon-o-plus</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m16.862 4.487 1.687-1.688a1.875 1.875 0 1 1 2.652 2.652L10.582 16.07a4.5 4.5 0 0 1-1.897 1.13L6 18l.8-2.685a4.5 4.5 0 0 1 1.13-1.897l8.932-8.931Zm0 0L19.5 7.125M18 14v4.75A2.25 2.25 0 0 1 15.75 21H5.25A2.25 2.25 0 0 1 3 18.75V8.25A2.25 2.25 0 0 1 5.25 6H10"/></svg></span></span><code class="icon-card__name">heroicon-o-pencil-square</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M8.25 7.5V6.108c0-1.135.845-2.098 1.976-2.192.373-.03.748-.057 1.123-.08M15.75 18H18a2.25 2.25 0 0 0 2.25-2.25V6.108c0-1.135-.845-2.098-1.976-2.192a48.424 48.424 0 0 0-1.123-.08M15.75 18.75v-1.875a3.375 3.375 0 0 0-3.375-3.375h-1.5a1.125 1.125 0 0 1-1.125-1.125v-1.5A3.375 3.375 0 0 0 6.375 7.5H5.25m11.9-3.664A2.251 2.251 0 0 0 15 2.25h-1.5a2.251 2.251 0 0 0-2.15 1.586m5.8 0c.065.21.1.433.1.664v.75h-6V4.5c0-.231.035-.454.1-.664M6.75 7.5H4.875c-.621 0-1.125.504-1.125 1.125v12c0 .621.504 1.125 1.125 1.125h9.75c.621 0 1.125-.504 1.125-1.125V16.5a9 9 0 0 0-9-9Z"/></svg></span></span><code class="icon-card__name">heroicon-o-clipboard-document</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M12 3c2.755 0 5.455.232 8.083.678.533.09.917.556.917 1.096v1.044a2.25 2.25 0 0 1-.659 1.591l-5.432 5.432a2.25 2.25 0 0 0-.659 1.591v2.927a2.25 2.25 0 0 1-1.244 2.013L9.75 21v-6.568a2.25 2.25 0 0 0-.659-1.591L3.659 7.409A2.25 2.25 0 0 1 3 5.818V4.774c0-.54.384-1.006.917-1.096A48.32 48.32 0 0 1 12 3Z"/></svg></span></span><code class="icon-card__name">heroicon-o-funnel</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M10.5 6h9.75M10.5 6a1.5 1.5 0 1 1-3 0m3 0a1.5 1.5 0 1 0-3 0M3.75 6H7.5m3 12h9.75m-9.75 0a1.5 1.5 0 0 1-3 0m3 0a1.5 1.5 0 0 0-3 0m-3.75 0H7.5m9-6h3.75m-3.75 0a1.5 1.5 0 0 1-3 0m3 0a1.5 1.5 0 0 0-3 0m-9.75 0h9.75"/></svg></span></span><code class="icon-card__name">heroicon-o-adjustments-horizontal</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M13.19 8.688a4.5 4.5 0 0 1 1.242 7.244l-4.5 4.5a4.5 4.5 0 0 1-6.364-6.364l1.757-1.757m13.35-.622 1.757-1.757a4.5 4.5 0 0 0-6.364-6.364l-4.5 4.5a4.5 4.5 0 0 0 1.242 7.244"/></svg></span></span><code class="icon-card__name">heroicon-o-link</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M21.75 6.75v10.5a2.25 2.25 0 0 1-2.25 2.25h-15a2.25 2.25 0 0 1-2.25-2.25V6.75m19.5 0A2.25 2.25 0 0 0 19.5 4.5h-15a2.25 2.25 0 0 0-2.25 2.25m19.5 0v.243a2.25 2.25 0 0 1-1.07 1.916l-7.5 4.615a2.25 2.25 0 0 1-2.36 0L3.32 8.91a2.25 2.25 0 0 1-1.07-1.916V6.75"/></svg></span></span><code class="icon-card__name">heroicon-o-envelope</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M15.75 6a3.75 3.75 0 1 1-7.5 0 3.75 3.75 0 0 1 7.5 0ZM4.501 20.118a7.5 7.5 0 0 1 14.998 0A17.933 17.933 0 0 1 12 21.75c-2.676 0-5.216-.584-7.499-1.632Z"/></svg></span></span><code class="icon-card__name">heroicon-o-user</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M6.75 3v2.25M17.25 3v2.25M3 18.75V7.5a2.25 2.25 0 0 1 2.25-2.25h13.5A2.25 2.25 0 0 1 21 7.5v11.25m-18 0A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75m-18 0v-7.5A2.25 2.25 0 0 1 5.25 9h13.5A2.25 2.25 0 0 1 21 11.25v7.5"/></svg></span></span><code class="icon-card__name">heroicon-o-calendar</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M12 6v6h4.5m4.5 0a9 9 0 1 1-18 0 9 9 0 0 1 18 0Z"/></svg></span></span><code class="icon-card__name">heroicon-o-clock</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M19.5 14.25v-2.625a3.375 3.375 0 0 0-3.375-3.375h-1.5A1.125 1.125 0 0 1 13.5 7.125v-1.5a3.375 3.375 0 0 0-3.375-3.375H8.25m0 12.75h7.5m-7.5 3H12M10.5 2.25H5.625c-.621 0-1.125.504-1.125 1.125v17.25c0 .621.504 1.125 1.125 1.125h12.75c.621 0 1.125-.504 1.125-1.125V11.25a9 9 0 0 0-9-9Z"/></svg></span></span><code class="icon-card__name">heroicon-o-document-text</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M2.25 12.75V12A2.25 2.25 0 0 1 4.5 9.75h15A2.25 2.25 0 0 1 21.75 12v.75m-8.69-6.44-2.12-2.12a1.5 1.5 0 0 0-1.061-.44H4.5A2.25 2.25 0 0 0 2.25 6v12a2.25 2.25 0 0 0 2.25 2.25h15A2.25 2.25 0 0 0 21.75 18V9a2.25 2.25 0 0 0-2.25-2.25h-5.379a1.5 1.5 0 0 1-1.06-.44Z"/></svg></span></span><code class="icon-card__name">heroicon-o-folder</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="m6.75 7.5 3 2.25-3 2.25m4.5 0h3m-9 8.25h13.5A2.25 2.25 0 0 0 21 18V6a2.25 2.25 0 0 0-2.25-2.25H5.25A2.25 2.25 0 0 0 3 6v12a2.25 2.25 0 0 0 2.25 2.25Z"/></svg></span></span><code class="icon-card__name">heroicon-o-command-line</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" stroke-width="1.5" stroke="currentColor" aria-hidden="true" data-slot="icon"><path stroke-linecap="round" stroke-linejoin="round" d="M17.25 6.75 22.5 12l-5.25 5.25m-10.5 0L1.5 12l5.25-5.25m7.5-3-4.5 16.5"/></svg></span></span><code class="icon-card__name">heroicon-o-code-bracket</code><span class="icon-card__meta">Outline · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M12.516 2.17a.75.75 0 0 0-1.032 0 11.209 11.209 0 0 1-7.877 3.08.75.75 0 0 0-.722.515A12.74 12.74 0 0 0 2.25 9.75c0 5.942 4.064 10.933 9.563 12.348a.749.749 0 0 0 .374 0c5.499-1.415 9.563-6.406 9.563-12.348 0-1.39-.223-2.73-.635-3.985a.75.75 0 0 0-.722-.516l-.143.001c-2.996 0-5.717-1.17-7.734-3.08Zm3.094 8.016a.75.75 0 1 0-1.22-.872l-3.236 4.53L9.53 12.22a.75.75 0 0 0-1.06 1.06l2.25 2.25a.75.75 0 0 0 1.14-.094l3.75-5.25Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-shield-check</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M12 1.5a5.25 5.25 0 0 0-5.25 5.25v3a3 3 0 0 0-3 3v6.75a3 3 0 0 0 3 3h10.5a3 3 0 0 0 3-3v-6.75a3 3 0 0 0-3-3v-3c0-2.9-2.35-5.25-5.25-5.25Zm3.75 8.25v-3a3.75 3.75 0 1 0-7.5 0v3h7.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-lock-closed</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9.401 3.003c1.155-2 4.043-2 5.197 0l7.355 12.748c1.154 2-.29 4.5-2.599 4.5H4.645c-2.309 0-3.752-2.5-2.598-4.5L9.4 3.003ZM12 8.25a.75.75 0 0 1 .75.75v3.75a.75.75 0 0 1-1.5 0V9a.75.75 0 0 1 .75-.75Zm0 8.25a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-exclamation-triangle</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M2.25 12c0-5.385 4.365-9.75 9.75-9.75s9.75 4.365 9.75 9.75-4.365 9.75-9.75 9.75S2.25 17.385 2.25 12Zm8.706-1.442c1.146-.573 2.437.463 2.126 1.706l-.709 2.836.042-.02a.75.75 0 0 1 .67 1.34l-.04.022c-1.147.573-2.438-.463-2.127-1.706l.71-2.836-.042.02a.75.75 0 1 1-.671-1.34l.041-.022ZM12 9a.75.75 0 1 0 0-1.5.75.75 0 0 0 0 1.5Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-information-circle</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M6.32 2.577a49.255 49.255 0 0 1 11.36 0c1.497.174 2.57 1.46 2.57 2.93V21a.75.75 0 0 1-1.085.67L12 18.089l-7.165 3.583A.75.75 0 0 1 3.75 21V5.507c0-1.47 1.073-2.756 2.57-2.93Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-bookmark</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9 4.5a.75.75 0 0 1 .721.544l.813 2.846a3.75 3.75 0 0 0 2.576 2.576l2.846.813a.75.75 0 0 1 0 1.442l-2.846.813a3.75 3.75 0 0 0-2.576 2.576l-.813 2.846a.75.75 0 0 1-1.442 0l-.813-2.846a3.75 3.75 0 0 0-2.576-2.576l-2.846-.813a.75.75 0 0 1 0-1.442l2.846-.813A3.75 3.75 0 0 0 7.466 7.89l.813-2.846A.75.75 0 0 1 9 4.5ZM18 1.5a.75.75 0 0 1 .728.568l.258 1.036c.236.94.97 1.674 1.91 1.91l1.036.258a.75.75 0 0 1 0 1.456l-1.036.258c-.94.236-1.674.97-1.91 1.91l-.258 1.036a.75.75 0 0 1-1.456 0l-.258-1.036a2.625 2.625 0 0 0-1.91-1.91l-1.036-.258a.75.75 0 0 1 0-1.456l1.036-.258a2.625 2.625 0 0 0 1.91-1.91l.258-1.036A.75.75 0 0 1 18 1.5ZM16.5 15a.75.75 0 0 1 .712.513l.394 1.183c.15.447.5.799.948.948l1.183.395a.75.75 0 0 1 0 1.422l-1.183.395c-.447.15-.799.5-.948.948l-.395 1.183a.75.75 0 0 1-1.422 0l-.395-1.183a1.5 1.5 0 0 0-.948-.948l-1.183-.395a.75.75 0 0 1 0-1.422l1.183-.395c.447-.15.799-.5.948-.948l.395-1.183A.75.75 0 0 1 16.5 15Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-sparkles</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path d="M12 2.25a.75.75 0 0 1 .75.75v2.25a.75.75 0 0 1-1.5 0V3a.75.75 0 0 1 .75-.75ZM7.5 12a4.5 4.5 0 1 1 9 0 4.5 4.5 0 0 1-9 0ZM18.894 6.166a.75.75 0 0 0-1.06-1.06l-1.591 1.59a.75.75 0 1 0 1.06 1.061l1.591-1.59ZM21.75 12a.75.75 0 0 1-.75.75h-2.25a.75.75 0 0 1 0-1.5H21a.75.75 0 0 1 .75.75ZM17.834 18.894a.75.75 0 0 0 1.06-1.06l-1.59-1.591a.75.75 0 1 0-1.061 1.06l1.59 1.591ZM12 18a.75.75 0 0 1 .75.75V21a.75.75 0 0 1-1.5 0v-2.25A.75.75 0 0 1 12 18ZM7.758 17.303a.75.75 0 0 0-1.061-1.06l-1.591 1.59a.75.75 0 0 0 1.06 1.061l1.591-1.59ZM6 12a.75.75 0 0 1-.75.75H3a.75.75 0 0 1 0-1.5h2.25A.75.75 0 0 1 6 12ZM6.697 7.757a.75.75 0 0 0 1.06-1.06l-1.59-1.591a.75.75 0 0 0-1.061 1.06l1.59 1.591Z"/></svg></span></span><code class="icon-card__name">heroicon-s-sun</code><span class="icon-card__meta">Solid · 24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true" data-slot="icon"><path fill-rule="evenodd" d="M9.528 1.718a.75.75 0 0 1 .162.819A8.97 8.97 0 0 0 9 6a9 9 0 0 0 9 9 8.97 8.97 0 0 0 3.463-.69.75.75 0 0 1 .981.98 10.503 10.503 0 0 1-9.694 6.46c-5.799 0-10.5-4.7-10.5-10.5 0-4.368 2.667-8.112 6.46-9.694a.75.75 0 0 1 .818.162Z" clip-rule="evenodd"/></svg></span></span><code class="icon-card__name">heroicon-s-moon</code><span class="icon-card__meta">Solid · 24 px</span></li>
</ul>



## Lucide


### Navigation, layout and actions

<ul class="icon-grid" data-pagefind-ignore>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 21v-8a1 1 0 0 0-1-1h-4a1 1 0 0 0-1 1v8"/><path d="M3 10a2 2 0 0 1 .709-1.528l7-6a2 2 0 0 1 2.582 0l7 6A2 2 0 0 1 21 10v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/></svg></span></span><code class="icon-card__name">lucide-house</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21 21-4.34-4.34"/><circle cx="11" cy="11" r="8"/></svg></span></span><code class="icon-card__name">lucide-search</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M4 5h16"/><path d="M4 12h16"/><path d="M4 19h16"/></svg></span></span><code class="icon-card__name">lucide-menu</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M18 6 6 18"/><path d="m6 6 12 12"/></svg></span></span><code class="icon-card__name">lucide-x</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg></span></span><code class="icon-card__name">lucide-chevron-right</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="m12 5 7 7-7 7"/></svg></span></span><code class="icon-card__name">lucide-arrow-right</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M15 3h6v6"/><path d="M10 14 21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/></svg></span></span><code class="icon-card__name">lucide-external-link</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="18" x="3" y="3" rx="2"/><path d="M9 3v18"/></svg></span></span><code class="icon-card__name">lucide-panel-left</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 5H3"/><path d="M12 19H3"/><path d="M14 3v4"/><path d="M16 17v4"/><path d="M21 12h-9"/><path d="M21 19h-5"/><path d="M21 5h-7"/><path d="M8 10v4"/><path d="M8 12H3"/></svg></span></span><code class="icon-card__name">lucide-sliders-horizontal</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 20a1 1 0 0 0 .553.895l2 1A1 1 0 0 0 14 21v-7a2 2 0 0 1 .517-1.341L21.74 4.67A1 1 0 0 0 21 3H3a1 1 0 0 0-.742 1.67l7.225 7.989A2 2 0 0 1 10 14z"/></svg></span></span><code class="icon-card__name">lucide-funnel</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M5 12h14"/><path d="M12 5v14"/></svg></span></span><code class="icon-card__name">lucide-plus</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21.174 6.812a1 1 0 0 0-3.986-3.987L3.842 16.174a2 2 0 0 0-.5.83l-1.321 4.352a.5.5 0 0 0 .623.622l4.353-1.32a2 2 0 0 0 .83-.497z"/><path d="m15 5 4 4"/></svg></span></span><code class="icon-card__name">lucide-pencil</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="14" height="14" x="8" y="8" rx="2" ry="2"/><path d="M4 16c-1.1 0-2-.9-2-2V4c0-1.1.9-2 2-2h10c1.1 0 2 .9 2 2"/></svg></span></span><code class="icon-card__name">lucide-copy</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 15V3"/><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/><path d="m7 10 5 5 5-5"/></svg></span></span><code class="icon-card__name">lucide-download</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v12"/><path d="m17 8-5-5-5 5"/><path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/></svg></span></span><code class="icon-card__name">lucide-upload</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10 11v6"/><path d="M14 11v6"/><path d="M19 6v14a2 2 0 0 1-2 2H7a2 2 0 0 1-2-2V6"/><path d="M3 6h18"/><path d="M8 6V4a2 2 0 0 1 2-2h4a2 2 0 0 1 2 2v2"/></svg></span></span><code class="icon-card__name">lucide-trash-2</code><span class="icon-card__meta">24 px</span></li>
</ul>

### Status, communication and developer

<ul class="icon-grid" data-pagefind-ignore>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6 9 17l-5-5"/></svg></span></span><code class="icon-card__name">lucide-check</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="m16 9-5.5 5.5L8 12"/></svg></span></span><code class="icon-card__name">lucide-circle-check</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3"/><path d="M12 17h.01"/></svg></span></span><code class="icon-card__name">lucide-circle-help</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/></svg></span></span><code class="icon-card__name">lucide-info</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m21.73 18-8-14a2 2 0 0 0-3.48 0l-8 14A2 2 0 0 0 4 21h16a2 2 0 0 0 1.73-3"/><path d="M12 9v4"/><path d="M12 17h.01"/></svg></span></span><code class="icon-card__name">lucide-triangle-alert</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 13c0 5-3.5 7.5-7.66 8.95a1 1 0 0 1-.67-.01C7.5 20.5 4 18 4 13V6a1 1 0 0 1 1-1c2 0 4.5-1.2 6.24-2.72a1.17 1.17 0 0 1 1.52 0C14.51 3.81 17 5 19 5a1 1 0 0 1 1 1z"/><path d="m9 12 2 2 4-4"/></svg></span></span><code class="icon-card__name">lucide-shield-check</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect width="18" height="11" x="3" y="11" rx="2" ry="2"/><path d="M7 11V7a5 5 0 0 1 10 0v4"/></svg></span></span><code class="icon-card__name">lucide-lock</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m2 21 9.6-9.6"/><path d="m7.5 15.5 2.3 2.3a1 1 0 0 1 0 1.4l-2.1 2.1a1 1 0 0 1-1.4 0L4 19"/><circle cx="15.5" cy="7.5" r="5.5"/></svg></span></span><code class="icon-card__name">lucide-key</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 10c0 4.993-5.539 10.193-7.399 11.799a1 1 0 0 1-1.202 0C9.539 20.193 4 14.993 4 10a8 8 0 0 1 16 0"/><circle cx="12" cy="10" r="3"/></svg></span></span><code class="icon-card__name">lucide-map-pin</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m22 7-8.991 5.727a2 2 0 0 1-2.009 0L2 7"/><rect x="2" y="4" width="20" height="16" rx="2"/></svg></span></span><code class="icon-card__name">lucide-mail</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M10.268 21a2 2 0 0 0 3.464 0"/><path d="M3.262 15.326A1 1 0 0 0 4 17h16a1 1 0 0 0 .74-1.673C19.41 13.956 18 12.499 18 8A6 6 0 0 0 6 8c0 4.499-1.411 5.956-2.738 7.326"/></svg></span></span><code class="icon-card__name">lucide-bell</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2v3"/><path d="M16 2v3"/><rect x="3" y="3" width="18" height="18" rx="2"/><path d="M3 9h18"/></svg></span></span><code class="icon-card__name">lucide-calendar</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="10"/><path d="M12 6v6l4 2"/></svg></span></span><code class="icon-card__name">lucide-clock</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19h8"/><path d="m4 17 6-6-6-6"/></svg></span></span><code class="icon-card__name">lucide-terminal</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m16 18 6-6-6-6"/><path d="m8 6-6 6 6 6"/></svg></span></span><code class="icon-card__name">lucide-code</code><span class="icon-card__meta">24 px</span></li>
  <li class="icon-card"><span class="icon-card__well" aria-hidden="true"><span class="icon-glyph icon-glyph--24"><svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M11.017 2.814a1 1 0 0 1 1.966 0l1.051 5.558a2 2 0 0 0 1.594 1.594l5.558 1.051a1 1 0 0 1 0 1.966l-5.558 1.051a2 2 0 0 0-1.594 1.594l-1.051 5.558a1 1 0 0 1-1.966 0l-1.051-5.558a2 2 0 0 0-1.594-1.594l-5.558-1.051a1 1 0 0 1 0-1.966l5.558-1.051a2 2 0 0 0 1.594-1.594z"/><path d="M20 2v4"/><path d="M22 4h-4"/><circle cx="4" cy="20" r="2"/></svg></span></span><code class="icon-card__name">lucide-sparkles</code><span class="icon-card__meta">24 px</span></li>
</ul>

## Browse all names and credits

| Set | SVG files | Render name | Attribution |
| --- | --- | --- | --- |
| Heroicons | [1,288 files](../heroicons/svg) | `heroicon-<key>` | [Notice](../heroicons/NOTICE) · [Licence texts](../heroicons/LICENSES) |
| Lucide | [2,283 files](../lucide/svg) | `lucide-<key>` | [Notice](../lucide/NOTICE) · [Licence texts](../lucide/LICENSES) |

Use `reg.Names("heroicon")` or `reg.Names("lucide")` with a goblade-icons registry to list the keys. Use the prefixes shown above when rendering.
