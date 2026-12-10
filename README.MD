# PathTick

PathTick turns a directory tree into a Markdown or HTML checklist.

## Installation

Check [GitHub Releases](https://github.com/ivankrstev/pathtick/releases) for
prebuilt binaries for 64-bit x86 Linux and Windows. Rename the download to
`pathtick` (`pathtick.exe` on Windows) and put it on your `PATH`. On Linux,
make it executable with `chmod +x pathtick`.

The examples below use the current source checkout. Version `v0.1.0` supports
Markdown export only.

To install from a checkout, use the Go version specified in [go.mod](go.mod)
and run this command from the repository root.

```sh
go install ./cmd/pathtick
```

Make sure your Go binary directory is on your `PATH` (`$GOPATH/bin` by default).

## Quick start

Replace `./project` with the directory you want to scan.

```sh
pathtick ./project
```

This writes `./project/pathtick.md`. For a `project`
directory containing `docs/guide.md`, the checklist looks like this.

- [ ] `project`
  - [ ] `docs`
    - [ ] `guide.md`

To export both formats under a custom name, run the following command.

```sh
pathtick ./project --format both --output-name project-checklist
```

Open `./project/project-checklist.html` in a browser to tick items and save progress
locally when browser storage is available. You can export that progress as JSON
and import it into another browser.

Importing JSON replaces the current checklist’s progress. Items missing from the
JSON become unchecked, and paths outside the current checklist are ignored.

## Flat checklists

Print a flat Markdown checklist to your terminal with `--flat --stdout`.

```sh
pathtick ./project --flat --sort asc --stdout
```

For a project with a `docs` directory and one file inside, the list looks like this.

- [ ] `docs`
- [ ] `docs/guide.md`

With `--flat`, the checklist follows depth-first tree order by default.
`--sort=asc` and `--sort=desc` order siblings by name. A directory appears
before its contents, and all its descendants appear before the next sibling.

With `--sort=size-asc` or `--sort=size-desc`, regular files are sorted by
byte count within each directory in nested output and across the entire list
in flat output. Equal-sized files use case-insensitive name order, with
relative paths breaking remaining ties in flat output. Directories,
symlinks, and other entries follow the regular files in case-insensitive
name order. Add `--show-size` to display the sizes in decimal units
(`1 KB = 1,000 B`) with up to one decimal place.

The target directory itself is omitted from the list. With `--flat --depth=0`,
the export contains the title and no checklist entries.

## Configuration

PathTick applies settings in this order, with later sources taking precedence
for each setting.

1. Built-in defaults
2. User-wide defaults in `pathtick/config.toml` under the OS user configuration directory
3. `pathtick.toml` directly inside the directory being scanned
4. `PATHTICK_*` environment variables
5. Explicit CLI flags

The global file is at `$XDG_CONFIG_HOME/pathtick/config.toml` on Linux
(`~/.config/pathtick/config.toml` by default), `%AppData%\pathtick\config.toml`
on Windows, and `~/Library/Application Support/pathtick/config.toml` on macOS.
Both files are optional and use the same schema.

For example, set your usual format and filtering in the global file.

```toml
[scan]
skip-hidden = true

[filter]
respect-gitignore = true
ignore = ["*.log", "./build"]

[output]
format = "html"
```

In `./project/pathtick.toml`, set only the values that project needs.

```toml
[scan]
depth = 2
skip-hidden = false

[display]
title = "Project checklist"

[output]
name = "project-checklist"
```

The TOML tables correspond to the flag groups below. Keys match the flag names
without the leading dashes, with `[output] dir` and `[output] name` corresponding
to `--output-dir` and `--output-name`. The positional argument selects the scan
directory. Relative output directories are resolved from the working directory.
An output directory beginning with `~/`, such as `~/Desktop/checklists`, is
relative to your home directory. On Windows, `dir = '~\Desktop\checklists'`
works too. Use single quotes in TOML to preserve the backslashes.
Use `./~/` to address a literal `~` folder in the working directory.

Arrays replace earlier arrays. Use `ignore = []` or `include = []` in TOML to
clear inherited patterns, or set `PATHTICK_IGNORE='[]'` or `PATHTICK_INCLUDE='[]'`.
Other environment variable names follow the flag names in uppercase with
underscores. For example, `PATHTICK_SKIP_HIDDEN=false` sets `--skip-hidden`
and `PATHTICK_FORMAT=md` sets `--format`.

```sh
PATHTICK_DEPTH=4 PATHTICK_IGNORE='["*.log", "{build,dist}"]' pathtick ./project --depth 1
```

That command scans to depth 1 and replaces the configured ignore list.
File destinations and overwrite settings from configuration are only used
when writing to files.

## CLI reference

```text
pathtick [target-directory] [flags]
```

### Arguments

`[target-directory]` is the directory to scan. It defaults to `.` (the current directory).

### Scan

| Flag | Accepted values | Default | Description |
|---|---|---|---|
| `--depth`, `-d` | Nonnegative integer or `-1` (unlimited) | `-1` | Maximum scan depth |
| `--skip-symlinks` | Boolean | `false` | Exclude symbolic links |
| `--skip-hidden` | Boolean | `false` | Exclude entries whose names start with a dot |

At `--depth=0`, PathTick scans no children. The target directory is the only
checklist item in nested output.

### Filter

| Flag | Accepted values | Default | Description |
|---|---|---|---|
| `--ignore`, `-i` | Repeatable glob | None | Exclude matching entries and skip their subtrees |
| `--include` | Repeatable glob | All scanned entries | Keep matching entries and their ancestors |
| `--respect-gitignore` | Boolean | `false` | Apply `.gitignore` files and skip `.git` directories |

#### Filter patterns

`--ignore` and `--include` each accept one case-sensitive pattern per flag. A pattern without
`/`, such as `*.log`, matches entry names at any depth. A pattern with
`/` matches a path relative to the target directory. Use `./cache`
to match only the top-level `cache` entry.

`--ignore` skips matching entries and their subtrees during scanning.
`--include` then keeps entries that match any include pattern, along with
their ancestors. A matching directory keeps only children that match or
lead to a match.

`*` matches zero or more characters within a path component, `?` matches
one, and `**` can span multiple components. A whole `**/` component matches
zero or more directories. Character classes such as `[a-z]`, alternatives
such as `{build,dist}`, and backslash escapes are also supported. Use forward
slashes in path patterns on all platforms and quote patterns in your shell.

```sh
pathtick ./project --stdout --ignore '*.log' -i './build' -i 'docs/**/draft?.md'
pathtick ./project --stdout --include '*.md' --include './LICENSE' --ignore './vendor'
```

#### Git ignore rules

Use `--respect-gitignore` to apply `.gitignore` files in the target directory
and its descendants and skip `.git` directories at any depth. The rules
also work outside Git repositories. The
last matching rule wins, with rules in deeper directories taking precedence
within their own subtree. A `!` rule can re-include an entry when its parent
directories are still being scanned.

When used with `--respect-gitignore`, `--skip-hidden` hides `.gitignore` files
from the checklist while their rules still apply.

PathTick applies both `.gitignore` and `--ignore` during traversal.
`--include` filters the entries that survive both. The flag uses only
`.gitignore` files within the scan target.

```sh
pathtick ./project --stdout --respect-gitignore --include '*.md'
```

### Display

| Flag | Accepted values | Default | Description |
|---|---|---|---|
| `--title`, `-t` | String | Target directory name | Document title |
| `--sort`, `-s` | `none`, `asc`, `desc`, `size-asc`, `size-desc` | `none` | Sort siblings by name or file size. With `--flat`, size sorting applies to the whole list |
| `--show-size` | Boolean | `false` | Show regular file sizes in human-readable units such as B, KB, MB, and GB |
| `--flat` | Boolean | `false` | List entries at one level using paths relative to the target directory |

### Output

| Flag | Accepted values | Default | Description |
|---|---|---|---|
| `--format`, `-f` | `md`, `html`, `both` | `md` | Export format |
| `--output-dir`, `-o` | Directory path | Target directory | Directory where files are written. Relative paths are resolved from the current working directory. |
| `--output-name`, `-n` | String | `pathtick` | Output filename without its extension |
| `--stdout` | Boolean | `false` | Write one Markdown or HTML export to standard output |
| `--overwrite` | Boolean | `false` | Allow replacing existing export files |

When using the default output directory, PathTick excludes the files it is about
to write from the checklist, including when you rerun an export with `--overwrite`.

With `--stdout`, choose `md` (the default) or `html`. Combining `--stdout`
with `--format both`, `--output-dir`, `--output-name`, or `--overwrite`
returns a usage error.

### Help

Use `--help` (`-h`) to show CLI help and `--version` (`-v`) to print the version.
