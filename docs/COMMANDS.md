# Command reference

PackAtlas runs locally. `directory` defaults to the current directory. Commands that accept `--all` use directories saved by `roots add`.

Run `packatlas help <command>` or `packatlas <command> --help` for a short command synopsis.

## Projects and dependencies

| Command | Result |
| --- | --- |
| `packatlas scan [directory\|--all] [--json]` | Project manifests and dependency counts; JSON includes declarations. |
| `packatlas deps [directory\|--all] [--json]` | Every declared dependency, grouped by manifest. |
| `packatlas find <package> [directory\|--all] [--json]` | Manifests declaring a package, with optional JSON output. |
| `packatlas info <package> [directory\|--all] [--json]` | Declarations plus local and global installations. |
| `packatlas search <text> [directory\|--all] [--json]` | Case-insensitive package name search with project counts. |
| `packatlas report [directory\|--all] --out <file.html>` | A searchable local HTML dependency report. |
| `packatlas check [directory\|--all] [--json]` | Direct package installation status; exits 1 when required packages are missing. |
| `packatlas space [directory\|--all] [--json]` | Size of local dependency directories, largest first. |
| `packatlas clean <project-dir> <kind> [--yes]` | Preview or delete one local dependency directory. |
| `packatlas drift [directory\|--all]` | Packages with different declared version strings. |
| `packatlas roots add <directory>` | Save a directory for `--all` scans. |
| `packatlas roots list` | Show saved directories. |
| `packatlas roots remove <directory>` | Forget a saved directory. |

`scan` reads manifests without executing their code. `drift` compares declaration text; it does not solve version ranges.

## Installed packages

| Command | Result |
| --- | --- |
| `packatlas installed [--json] [--manager NAME] [--search TEXT]` | Packages reported by global package manager CLIs, optionally filtered. |
| `packatlas local [directory\|--all] [--json]` | Installed top-level Node and Python packages found in projects. |
| `packatlas remove <manager> <package> [directory]` | Preview a global uninstall command and known project references. |
| `packatlas remove <manager> <package> <directory> --yes` | Run the command if the scanned directory has no matching declaration. |
| `packatlas local remove <npm\|python\|php> <package> <project-dir>` | Preview removal of a directly declared local package. |
| `packatlas local remove <npm\|python\|php> <package> <project-dir> --yes` | Run the native package manager command. |

The global removal check only sees declarations under the directory you pass. Review the proposed command and scope before using `--yes`. Local Python removal does not edit the project's requirements file.

## Environment profiles

| Command | Result |
| --- | --- |
| `packatlas env path` | Show the profile storage directory. |
| `packatlas env list` | List profile names. |
| `packatlas env create <profile>` | Create an empty profile. |
| `packatlas env clone <source> <new-profile>` | Copy a profile without overwriting another. |
| `packatlas env rename <old> <new>` | Rename a profile without overwriting another. |
| `packatlas env bind <profile> <project-dir>` | Associate a profile with a project directory. |
| `packatlas env binding <project-dir>` | Show the profile bound to one project. |
| `packatlas env bindings [--stale]` | List project associations, or only those whose directories are gone. |
| `packatlas env unbind <project-dir>` | Remove a project association. |
| `packatlas env keys <profile>` | List variable names without values. |
| `packatlas env set <profile> <KEY> --stdin` | Read a value from standard input. |
| `packatlas env get <profile> <KEY>` | Print one value. |
| `packatlas env unset <profile> <KEY>` | Remove a key. |
| `packatlas env diff <left> <right>` | Compare key presence and equality without showing values. |
| `packatlas env check <profile> <.env.example> [--extra]` | Show missing keys and optionally extra keys. |
| `packatlas env import <profile> <.env file>` | Import keys without replacing existing values. |
| `packatlas env export <profile> --to <file>` | Write a private dotenv file, refusing overwrite. |
| `packatlas env export <profile>` | Print dotenv content to standard output. |
| `packatlas env run <profile> -- <command> [args...]` | Run a child process with profile values. |
| `packatlas env run --project <dir> -- <command> [args...]` | Run from a project directory with its bound profile. |
| `packatlas env delete <profile> --yes` | Delete a profile. |

Profile values are plaintext at rest in owner-only files. `env get` and `env export` print values by design.

## Exit status

Most commands return `0` on success, `1` on a runtime error, and `2` for invalid syntax. `env check` returns `1` when required keys are missing. `env run` returns the child process's exit code when the child starts successfully.
