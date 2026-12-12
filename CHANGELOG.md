# Changelog

## v0.1.0 — 2026-12-13

- Scan project manifests in npm, Python, Go, Rust, Ruby, PHP, and Maven projects.
- Find where a package is declared and compare version declarations across projects.
- Save workspace roots and scan them together with `--all`.
- Inspect packages installed globally by common developer tools and locally in Node and Python projects.
- Preview package removal, with an explicit `--yes` gate to run the native package manager.
- Create, import, clone, compare, export, and run commands with local environment profiles.
- Build macOS and Linux release archives with checksums from version tags.

Environment profile values are stored locally as plaintext with owner-only file permissions. Windows support and local installation probes for other ecosystems are future work.
