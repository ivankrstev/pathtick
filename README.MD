# PathTick

PathTick turns a directory tree into a Markdown or HTML checklist.

## Installation

Check [GitHub Releases](https://github.com/ivankrstev/pathtick/releases) for
prebuilt binaries for 64-bit x86 Linux and Windows. Rename the download to
`pathtick` (`pathtick.exe` on Windows) and put it on your `PATH`. On Linux,
make it executable with `chmod +x pathtick`.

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

This writes `pathtick.md` to your current working directory. To export both
formats under a custom name, run the following command.

```sh
pathtick ./project --format both --output-name project-checklist
```

Open `project-checklist.html` in a browser to tick items and save progress
locally when browser storage is available. You can export that progress as JSON
and import it into another browser.

## Flat checklists

Print a flat Markdown checklist to your terminal with `--flat --stdout`.

```sh
pathtick ./project --flat --sort asc --stdout
```

For a project with a `docs` directory and one file inside, the list looks like this.

- [ ] `docs`
- [ ] `docs/guide.md`

With `--flat`, the checklist follows depth-first tree order. `--sort` orders
siblings within each directory. Even with `--sort=desc`, a directory appears
before its contents, and all its descendants appear before the next sibling.

The target directory itself is omitted from the list. With `--flat --depth=0`,
the export contains the title and no checklist entries.

## CLI reference

```text
pathtick [target-directory] [flags]
```

| Argument or flag | Accepted values | Default | Description |
|---|---|---|---|
| `[target-directory]` | Directory path | `.` | Directory to scan |
| `--depth`, `-d` | Integer, with `-1` for unlimited | `-1` | Maximum scan depth |
| `--skip-symlinks` | Boolean | `false` | Exclude symbolic links |
| `--skip-hidden` | Boolean | `false` | Exclude entries whose names start with a dot |
| `--title`, `-t` | String | Target directory name | Document title |
| `--sort`, `-s` | `none`, `asc`, `desc` | `none` | Sort sibling entries by name, case-insensitively |
| `--flat` | Boolean | `false` | List entries at one level using paths relative to the target directory |
| `--format`, `-f` | `md`, `html`, `both` | `md` | Export format |
| `--output-dir`, `-o` | Directory path | `.` | Directory where files are written |
| `--output-name`, `-n` | String | `pathtick` | Output filename without its extension |
| `--stdout` | Boolean | `false` | Write one Markdown or HTML export to standard output |
| `--overwrite` | Boolean | `false` | Allow replacing existing export files |
| `--help`, `-h` | Boolean | `false` | Show CLI help |
