# Troubleshooting

Start with `gitnest doctor`: it checks git, the configuration, the scanned
folders, themes, icons, colour support and the shell setup, and says what to
do.

- **"No directories to scan"** — `gitnest roots add ~/your/projects`.
- **Boxes or question marks instead of icons** — with `icons: nerd` the
  terminal font is not a Nerd Font: install one (see [Icons](THEMES.md#icons)) or press `T` then `i`
  to go back to `symbols`, which any font shows.
- **Colours look off** — your terminal may not report its background: set
  `theme.mode: dark` or `light`. `gitnest doctor` shows the colours gitnest
  draws with: odd colours or stray characters mean the terminal has no true
  colour (macOS Terminal.app before macOS 26, old `screen`) — set
  `GITNEST_COLOR=256` or use the `terminal` theme. Colours approximated where
  the terminal has true colour: `GITNEST_COLOR=truecolor`.
- **`gitnest: command not found` after the install script** — add
  `~/.local/bin` to your `PATH`.
- **Pull, push or fetch fails with "could not read Username", "Host key
  verification failed" or "Permission denied (publickey)"** — gitnest runs
  git without a terminal to ask in, so it offers to run `git fetch` in the
  terminal once: git or ssh asks there, and the credential helper keeps the
  password (fetch changes no local branch). Without a helper git asks every
  time: set one up (macOS: `git config --global credential.helper osxkeychain`,
  Linux: `store` or `libsecret`), or use an SSH agent (`ssh-add`). `!` shows
  git's full error.
- **Long lines in the shell are cut off instead of wrapping** — gitnest
  turns line wrapping off while it runs, so a frame drawn as the window
  shrinks can't scroll the screen, and turns it back on when it quits. If it
  was killed (`kill -9`, a closed SSH connection), run `reset` or
  `printf '\e[?7h'`.
- **macOS says the binary "is damaged"** (only when you downloaded the archive
  in a browser): `xattr -d com.apple.quarantine /path/to/gitnest`.

---

[← README](../README.md)
