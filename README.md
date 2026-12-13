# PackAtlas

[![CI](https://github.com/zunzunn/PackAtlas/actions/workflows/ci.yml/badge.svg)](https://github.com/zunzunn/PackAtlas/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/zunzunn/PackAtlas)](https://github.com/zunzunn/PackAtlas/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**See which projects use a dependency. Keep local environment profiles in one place.**

PackAtlas is a local, open source CLI for developers working across languages and package managers. It reads project manifests without running installs, shows globally installed developer packages, and helps you inspect a removal before you run a package manager command yourself.

Try the [polyglot example](examples/polyglot/README.md) to explore the CLI without installing sample dependencies.

```text
$ packatlas find react ~/code
web/admin  [npm]  ^18.3.0
web/shop  [npm]  ^19.0.0

$ packatlas drift ~/code
npm/react
  web/admin/package.json                    ^18.3.0
  web/shop/package.json                     ^19.0.0
```

## Install from source

Requires Go 1.22 or newer.

PackAtlas currently targets macOS and Linux. Windows support needs testing and an appropriate replacement for Unix file-permission checks in environment profile storage.

Tagged builds are published on [GitHub Releases](https://github.com/zunzunn/PackAtlas/releases) for macOS and Linux on AMD64 and ARM64, with SHA-256 checksums. You can also install the latest tagged version with:

```sh
go install github.com/zunzunn/PackAtlas/cmd/packatlas@latest
```

```sh
git clone https://github.com/zunzunn/PackAtlas.git
cd PackAtlas
go install ./cmd/packatlas
```

Alternatively, run it from the checkout with `go run ./cmd/packatlas`.

## Map your projects

```sh
packatlas scan ~/code
packatlas scan ~/code --json
packatlas deps ~/code
packatlas deps ~/code --json
packatlas find react ~/code
packatlas find react ~/code --json
packatlas search auth ~/code
packatlas info react ~/code
packatlas info react ~/code --json
packatlas report ~/code --out dependency-report.html
packatlas check ~/code
packatlas space ~/code
packatlas clean ~/code/my-app node_modules
packatlas drift ~/code

# Save locations once, then search all of them:
packatlas roots add ~/code
packatlas roots add ~/work
packatlas find react --all
```

The scanner currently reads `package.json`, `pyproject.toml`, `requirements.txt`/`requirements.in`, `Pipfile`, `setup.cfg`, `go.mod`, `Cargo.toml`, `Gemfile`, `composer.json`, `pom.xml`, Gradle `build.gradle`/`build.gradle.kts`, `.csproj`, Deno `deno.json`/`deno.jsonc`, Dart `pubspec.yaml`, `vcpkg.json`, `conanfile.txt`, Julia `Project.toml`, R `DESCRIPTION`, and Swift `Package.swift`. It reports declarations, not the full resolved dependency tree. Gradle scanning recognizes literal Maven coordinates; computed expressions and version catalogs are not evaluated. It skips common generated directories and never follows symlinks.

Python `requirements.txt` scans follow nested `-r` includes inside the scanned root. Cycles, missing includes, symlinked includes, and paths outside the root produce an error.

`drift` reports packages with different declared version strings across projects in the same ecosystem; Maven and Gradle coordinates are compared together. It does not resolve version ranges or claim the installed versions differ.

`report` writes a searchable, self-contained HTML file with declarations and detected local versions. It refuses to overwrite an existing file and does not include environment profile values.

`check` compares directly declared Node, Python, and Composer packages with detected local installations. It exits with status 1 when required packages are missing. Development and optional packages are reported separately; Yarn Plug'n'Play projects are marked unverified because they have no ordinary `node_modules` tree.

`space` sums file sizes in `node_modules`, `.venv`/`venv`, Composer `vendor`, and Rust `target` directories without following symlinks or deleting files. Shared hardlinks and sparse files mean the displayed size is not necessarily the space you would recover by deleting a directory.

`clean` previews one project-local dependency directory and deletes it only with `--yes`. It accepts only the directory kinds measured by `space` and requires a matching project manifest in that directory. This removes the installation directory, not the project's dependency declarations.

`packatlas roots list` shows saved scan directories; `packatlas roots remove <directory>` removes one. `--all` scans the saved roots in order. Stale or unreadable roots produce an error so a partial result is never mistaken for a complete map.

## Inspect installed packages

```sh
packatlas installed
packatlas installed --json
packatlas installed --manager npm --search typescript
packatlas local ~/code
packatlas local --all --json
packatlas local remove npm react ~/code/my-app
packatlas remove npm typescript ~/code
# After reviewing the result:
packatlas remove npm typescript ~/code --yes
```

`installed` checks npm, pnpm, Yarn Classic, Bun, Python `pip`, `pipx`, and `uv` tools, Cargo, RubyGems, global Composer packages, Homebrew formulae and casks, global .NET tools, and Dart global packages when their CLIs are available. `local` reads actual top-level packages from Node `node_modules`, Python `.venv` or `venv`, and Composer `vendor/composer/installed.json`. It follows pnpm package links only when they resolve inside the project's own `node_modules` tree. Other ecosystems currently have manifest visibility through `scan` and `deps`, but no local installation probe.

`local remove` previews a package manager command for a directly declared, locally installed package. It detects pnpm and Yarn lockfiles for Node projects, uses the virtual environment's Python for Python projects, and uses Composer for PHP projects. Add `--yes` to run it. For Python, uninstalling the package does not edit `requirements.txt` or `pyproject.toml`.

The `remove` command previews a native uninstall command and displays references found in the directory you scanned. It runs the command only with `--yes`, and refuses removal when it finds a reference. An empty reference list does not prove a package is unused: projects outside the scanned directory and dynamic imports may still need it. For `pip`, PackAtlas inspects the `python3` interpreter on your path, which may be a virtual environment.

## Manage environment profiles

```sh
packatlas env create my-app
packatlas env clone my-app my-app-staging
packatlas env rename my-app-staging my-app-preview
packatlas env diff my-app my-app-preview
packatlas env path
printf '%s' 'postgres://localhost/app' | packatlas env set my-app DATABASE_URL --stdin
packatlas env keys my-app
packatlas env check my-app .env.example
packatlas env check my-app .env.example --extra
packatlas env run my-app -- go test ./...
packatlas env bind my-app ~/code/my-app
packatlas env run --project ~/code/my-app -- go test ./...
packatlas env export my-app --to .env
```

`env set` reads values from standard input so they do not appear as command arguments in shell history. `env keys` and `env diff` show names and statuses without values. `env check --extra` also shows profile keys absent from the example file. `env get` and `env export` deliberately print values, so use them with care. `env import my-app .env` adds keys from an existing dotenv file without replacing existing keys. `env delete my-app --yes` removes a profile.

`env bind` associates a profile with a project directory in your user configuration. `env run --project` runs from that directory using the bound profile. `env bindings` lists associations; `env bindings --stale` shows projects whose directories are gone; `env unbind <directory>` removes one. Renaming or deleting a profile updates its saved bindings.

Profiles live in your user configuration directory under `packatlas/envs`, with a private directory and owner-only files. **Values are stored as plaintext, not encrypted.** Use your operating system's disk encryption and avoid storing high-value production credentials here. Exports created with `--to` refuse to overwrite existing files.

## Development

```sh
go test ./...
go vet ./...
go build ./cmd/packatlas
```

PackAtlas uses the Go standard library. Contributions for additional manifest formats and package managers are welcome; see [CONTRIBUTING.md](CONTRIBUTING.md).

See the [command reference](docs/COMMANDS.md) for all options and exit codes.

## License

MIT. See [LICENSE](LICENSE).
