# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [0.2.0] - 2026-12-17

### Changed

- Aligned the release line and documentation install snippets with `goblade v0.9.0` and `goblade-icons v0.2.0`.
- Updated the package kit pin to `kit-v0.3.29`.

### Migration

- **Upgrading from `v0.1.x`:** Public Go APIs and embedded SVG icon sets are unchanged. Applications staying on `goblade-icons v0.1.x` can continue on `v0.1.x`, which receives security fixes until 17 Mar 2027.

## [0.1.0] - 2026-12-14

### Added

- Embedded 25,947 SVGs across ten registerable Go packages, with separate packages for Font Awesome Solid, Regular, and Brands.
- Standard-library filesystem access and format 1 integration with goblade-icons.
- Pinned source provenance, upstream licence notices, and guides for rendering and redistributing the SVGs.
