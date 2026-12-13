# Polyglot example

These are tiny manifest fixtures for trying PackAtlas without installing dependencies. They are not runnable applications.

From the repository root:

```sh
go run ./cmd/packatlas scan examples/polyglot
go run ./cmd/packatlas deps examples/polyglot
go run ./cmd/packatlas find serde examples/polyglot
go run ./cmd/packatlas report examples/polyglot --out /tmp/packatlas-example.html
```

The API `.env.example` contains names only. Create a profile with `packatlas env create example-api`, set values through standard input, and use `packatlas env check example-api examples/polyglot/api/.env.example` to see missing keys.
