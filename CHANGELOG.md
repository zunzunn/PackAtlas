# Changelog

## v0.5.0 — 2026-12-14

- Scan Julia `Project.toml`, R `DESCRIPTION`, and literal remote Swift `Package.swift` dependencies.
- Discover globally installed Bun packages and filter `installed` by manager or package name.
- Add JSON output to exact package lookup with `find --json`.
- Show stale environment bindings and reject profile values containing NUL bytes.
- Harden removal planning and environment storage validation.

## v0.4.0 — 2026-12-13

- Scan Python `requirements.in` and `setup.cfg`, plus C++ vcpkg and Conan manifests.
- Add a small polyglot example and check it in CI.
- Bind environment profiles to project directories and run commands using those bindings.
- Search package names across scanned projects with text or JSON output.

## v0.3.0 — 2026-12-13

- Discover project-local Composer packages and preview their removal.
- Generate a searchable, self-contained HTML dependency report.
- Check whether required direct dependencies are installed locally, with JSON output and a failing exit code for missing packages.
- Measure local dependency directories and preview or delete one with an explicit `--yes`.
- Make tagged release builds run tests and `go vet` before publishing archives.

## v0.2.0 — 2026-12-13

- Add `info` to combine project declarations with local and global installations, including JSON output.
- Scan NuGet `.csproj`, Deno import maps, Dart `pubspec.yaml`, Gradle build files, and Python `Pipfile` declarations.
- Compare Maven and Gradle coordinates together in `drift`.
- Discover globally installed .NET and Dart tools.
- Read pnpm package links when they resolve inside the project's own `node_modules` tree.
- Rename environment profiles and inspect extra keys against an example file.
- Add a full command reference and tighten generated-directory scanning.

## v0.1.0 — 2026-12-13

- Scan project manifests in npm, Python, Go, Rust, Ruby, PHP, and Maven projects.
- Find where a package is declared and compare version declarations across projects.
- Save workspace roots and scan them together with `--all`.
- Inspect packages installed globally by common developer tools and locally in Node and Python projects.
- Preview package removal, with an explicit `--yes` gate to run the native package manager.
- Create, import, clone, compare, export, and run commands with local environment profiles.
- Build macOS and Linux release archives with checksums from version tags.

Environment profile values are stored locally as plaintext with owner-only file permissions. Windows support and local installation probes for other ecosystems are future work.
