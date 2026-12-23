# Example Script Commands

These are termcast Script Commands with `# @termcast.*` metadata headers. They
are plain executable scripts, separate from any plugin SDK examples.

- `git-branch.sh` prints the current Git branch (or short commit when detached)
  in `inline` mode so Enter copies it. It runs in termcast's effective cwd.
- `timestamp.sh` prompts for an optional `strftime` format and prints the
  current local time in `inline` mode.

Copy them into the default scripts directory:

```sh
mkdir -p ~/.config/termcast/scripts
cp examples/scripts/*.sh ~/.config/termcast/scripts/
chmod +x ~/.config/termcast/scripts/*.sh
```

Or point `[scripts] dirs` in `~/.config/termcast/config.toml` at this directory:

```toml
[scripts]
dirs = ["~/.config/termcast/scripts", "/path/to/termcast/examples/scripts"]
```

Restart termcast (or reopen the launcher) and use the `script ` prefix to list
them. Keep scripts executable or termcast will skip them.
