# Contributing

Thanks for helping make PackAtlas useful across ecosystems.

## Get started

1. Install Go 1.22 or newer.
2. Run `go test ./...` and `go vet ./...`.
3. Make one focused change and add a test for parser or storage behavior when appropriate.
4. Open a pull request explaining the user-visible change and any limitations.

Manifest parsers belong in `internal/scan`. Installed package probes and removal plans belong in `internal/inventory`. Local installs and disk usage belong in `internal/local` and `internal/space`. Environment profiles and project associations belong in `internal/envs` and `internal/bindings`. CLI commands belong in `cmd/packatlas`.

Keep scanning read-only. Do not execute project code or install packages while discovering dependencies. When handling environment profiles, never include secret values in normal listings, logs, test fixtures, or issue reports.

If you report a bug involving a manifest or `.env` file, replace credentials and personal paths before sharing it.
