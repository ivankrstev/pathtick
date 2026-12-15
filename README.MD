# PathTick

PathTick turns a directory tree into a Markdown or HTML checklist.

## Contents

- [Installation](#installation)
- [Quick start](#quick-start)
- [Common tasks](#common-tasks)
- [CLI reference](#cli-reference)
- [Configuration](#configuration)

## Installation

### Download a binary

Download the 64-bit x86 Linux or Windows binary from
[GitHub Releases](https://github.com/ivankrstev/pathtick/releases).

Rename it to `pathtick` on Linux or `pathtick.exe` on Windows. On Linux, run
`chmod +x pathtick`. Move the binary to a directory on your `PATH`.

### Install from source

For unreleased features like TOML configuration and file-size sorting, use the
Go version in [go.mod](go.mod) and run this command from the repository root.

```sh
go install ./cmd/pathtick
```

Add Go's binary directory to your `PATH` (`$GOBIN` if set, otherwise `$GOPATH/bin`).

## Quick start

Replace `./project` with the directory you want to scan.

```sh
pathtick ./project
```

By default, this writes `./project/pathtick.md`. If `project` contains
`docs/guide.md`, the checklist looks like this.

- [ ] `project/`
  - [ ] `docs/`
    - [ ] `guide.md`

Directory labels end in `/` in both nested and flat checklists, including on Windows.

To create an interactive HTML checklist, run the following command.

```sh
pathtick ./project --format html
```

Open `./project/pathtick.html` in your browser and check off items. The checklist
saves your progress automatically when browser storage is available.

## Common tasks

### Print a flat checklist

Print a Markdown checklist with one relative path per item, such as
`docs/guide.md`.

```sh
pathtick ./project --flat --format md --stdout
```

### Filter a project

Print a Markdown checklist that follows the project's `.gitignore` rules and
skips entries matching `*.log`.

```sh
pathtick ./project --respect-gitignore --ignore '*.log' --format md --stdout
```

### Sort by file size

Print a flat Markdown checklist with the largest files first and a size next to
each file.

```sh
pathtick ./project --flat --sort size-desc --show-size --format md --stdout
```

- [ ] docs\/guide\.md (12.4 KB)
- [ ] src\/main\.go (2.5 KB)
- [ ] README\.md (720 B)
- [ ] src\/config\.go (240 B)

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

At `--depth=0`, the target directory is the only checklist item in nested
output. Flat output has an empty checklist.

### Filter

| Flag | Accepted values | Default | Description |
|---|---|---|---|
| `--ignore`, `-i` | Repeatable glob | None | Exclude matching entries and skip their subtrees |
| `--include` | Repeatable glob | All scanned entries | Keep matching entries and their ancestors |
| `--respect-gitignore` | Boolean | `false` | Apply `.gitignore` files and skip `.git` directories |
| `--only` | `dirs`, `files`, `all` | `all` | Filter entries by kind after the other filters |

#### Directories or files only

`--only=dirs` keeps directories, including empty ones. `--only=files` keeps
files and preserves their parent directories in nested output. Combine it
with `--flat` for a checklist of relative file paths. Both modes exclude
symbolic links. If there are no matching entries below the target, PathTick
warns on stderr and still exports an empty checklist.

```sh
pathtick ./project --stdout --only=dirs
pathtick ./project --stdout --only=files --flat
```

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

#### Flat layout

Flat checklists list entries below the target directory in depth-first order by
default. `--sort=asc` and `--sort=desc` order siblings by name. A directory
appears before its contents, and all its descendants appear before the next
sibling.

#### File size sorting

With `--sort=size-asc` or `--sort=size-desc`, regular files are sorted by
byte count within each directory in nested output and across the entire list
in flat output. Equal-sized files are ordered by name, ignoring case first
and using the original spelling to break ties. Flat output uses relative
paths when names are identical. Directories, symlinks, and other entries
follow the regular files in the same name order. Add `--show-size` to display
sizes in decimal units (`1 KB = 1,000 B`) with up to one decimal place.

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

With `--overwrite`, PathTick preserves existing exports if writing any new export fails.

#### Standard output

With `--stdout`, choose `md` (the default) or `html`. Combining `--stdout`
with `--format both`, `--output-dir`, `--output-name`, or `--overwrite`
returns a usage error.

#### HTML checklist progress

Use **Export JSON** and **Import JSON** in the HTML checklist to move your
progress between browsers. Importing replaces the current progress. Items missing
from the JSON become unchecked, and paths outside the checklist are ignored.

### Help

Use `--help` (`-h`) to show CLI help and `--version` (`-v`) to print the version.

## Configuration

The [full TOML template](examples/config.toml) lists every setting and its
default. Copy it to one of the [file locations](#file-locations) below and
uncomment the settings you want to customize.

Create `./project/pathtick.toml` to save settings for that project.

```toml
[scan]
skip-hidden = true

[filter]
respect-gitignore = true
ignore = ["*.log", "./build"]

[output]
format = "html"
name = "project-checklist"
```

With this file in place, `pathtick ./project` writes
`./project/project-checklist.html`. The scan respects `.gitignore` and skips
hidden entries, `*.log` matches, and the top-level `build` directory.

### Precedence

Later sources override earlier ones for each setting.

1. Built-in defaults
2. Global `config.toml`
3. Project `pathtick.toml`
4. `PATHTICK_*` environment variables
5. Explicit CLI flags

The `ignore` and `include` arrays replace earlier values. In TOML, set
`ignore = []` or `include = []` to clear inherited patterns.
Use `--only=all`, `PATHTICK_ONLY=all`, or `only = "all"` under `[filter]` to
clear an inherited kind filter.

### File locations

Put `pathtick.toml` directly in the directory you scan. For defaults across
projects, put the global file in your OS's configuration directory.

- **Linux** — `$XDG_CONFIG_HOME/pathtick/config.toml` (`~/.config/pathtick/config.toml` by default)
- **Windows** — `%AppData%\pathtick\config.toml`
- **macOS** — `~/Library/Application Support/pathtick/config.toml`

Both files are optional and use the same TOML keys.

### Environment variables

Drop the leading `--`, uppercase the flag name, replace hyphens with underscores,
and add `PATHTICK_`. For example, `PATHTICK_SKIP_HIDDEN=false` turns off `--skip-hidden`.
Use TOML arrays for `PATHTICK_IGNORE` and `PATHTICK_INCLUDE`. An empty array
(`'[]'` in the shell) clears inherited patterns.

```sh
PATHTICK_DEPTH=4 PATHTICK_IGNORE='["*.log"]' \
  pathtick ./project --depth 1 --format md --stdout
```

This prints a Markdown checklist to the terminal. The `--depth` flag takes
precedence over `PATHTICK_DEPTH`, and `PATHTICK_IGNORE` replaces the configured
ignore list with `*.log`.

### TOML keys and output paths

The TOML tables use the flag groups in the [CLI reference](#cli-reference).
Keys match the flag names without `--`. In `[output]`, `dir` maps to
`--output-dir` and `name` maps to `--output-name`. Destination and overwrite
settings apply when writing files.

Relative output directories start from the working directory. Paths beginning
with `~/` start from your home directory. On Windows, you can also use
`dir = '~\Desktop\checklists'`. The single quotes preserve the backslashes.
Use `./~/` for a literal `~` directory in the working directory.
