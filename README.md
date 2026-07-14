# tree-todo

A minimal keyboard-first, tree-based todo app for Ubuntu 26.04. It stores data as versioned JSON in `$XDG_DATA_HOME/tree-todo/todos.json` (or `~/.local/share/tree-todo/todos.json`).

## Install

Requires Go 1.24 or newer.

```sh
make build
make install
```

Run `make run` during development, or `tree-todo` after installation.

## Keybindings

| Key | Action |
| --- | --- |
| `j`/`k`, arrows | Move cursor |
| `g`/`G` | First/last visible task |
| `a` | Add root task |
| `c` / `s` | Add child / sibling |
| `e`, `d` | Edit / delete |
| `x` or Space | Toggle a leaf task |
| Enter, `h`, `l` | Expand/collapse |
| `J` / `K` | Move task down/up |
| `>` / `<` | Indent / unindent |
| `u` / Ctrl-R | Undo / redo |
| `q` | Quit |

Parents show `[ ]`, `[-]`, or `[x]` based on their children. Only leaves are directly completable.

## Import and export

The TUI auto-saves. Use the CLI helpers for portable files:

```sh
tree-todo export todos.json
tree-todo export todos.md
tree-todo import todos.json
tree-todo import todos.md
```

Markdown uses indented `- [ ] task` / `- [x] task` checklists.
