# termenu

Quick terminal command menu. Powered by fzf + bat.

## Install

**Dependencies:** `fzf` and `bat` must be installed separately.

```bash
# Homebrew
brew tap ehcaning/tap
brew install --HEAD ehcaning/tap/termenu

# Go
go install github.com/ehcaning/termenu@latest

# Build from source
git clone https://github.com/ehcaning/termenu
cd termenu && make build && sudo make install
```

## Setup

```bash
termenu init      # create ~/.config/termenu/config.yml
termenu install   # add shell hook + Option+Q keybinding
```

Edit `~/.config/termenu/config.yml` with your commands, then press `Alt+Q` (Option+Q on macOS) or type `termenu`.

The keybinding uses the same escape sequence (`\eq`) across all platforms. No platform-specific config needed.

## How it works

termenu reads `~/.config/termenu/config.yml`, pipes the command list to fzf with a bat preview pane showing the command. Selecting one prints the command to stdout; the shell hook evaluates it in your current shell context.

## Config

```yaml
commands:
  - name: Update system
    command: brew update && brew upgrade
    description: Update all Homebrew packages

  - name: Git status
    command: git status
    description: Show working tree status
```

## Shell support

| Shell   | Keybinding | Config file                        |
| ------- | ---------- | ---------------------------------- |
| fish    | Alt+Q      | ~/.config/fish/conf.d/termenu.fish |
| zsh     | Alt+Q      | ~/.zshrc                           |
| bash    | Alt+Q      | ~/.bashrc                          |
| nushell | Alt+Q      | ~/.config/nushell/env.nu           |

> On macOS the `Alt` key is labeled `Option`. Both work identically.
