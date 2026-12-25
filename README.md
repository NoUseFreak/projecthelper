# Project Helper

[![Releases](https://img.shields.io/github/v/release/nousefreak/projecthelper?style=for-the-badge)](https://github.com/NoUseFreak/projecthelper/releases)
[![Build status](https://img.shields.io/github/actions/workflow/status/nousefreak/projecthelper/ci.yml?style=for-the-badge)](ihttps://github.com/NoUseFreak/projecthelper/actions/workflows/ci.yml)
[![GitHub License](https://img.shields.io/github/license/nousefreak/projecthelper?style=for-the-badge)](https://github.com/NoUseFreak/projecthelper/blob/main/LICENSE)
[![Static Badge](https://img.shields.io/badge/powered--by-stenic.io-blue?style=for-the-badge&logoColor=blue)](https://stenic.io)

> Project Helper helps you structure your projects on your filesystem.

If you like your projects to be structured like this, that this CLI tool is for you!

```
❯ tree -L 3 ~/src
/home/dries/src
└── github.com
    ├── nousefreak
    │   ├── projecthelper
    │   └── warpdir
    └── stenic
        ├── k8status
        └── ledger
```

I use `~/src` as the `basedir` for all my projects.


## Install

```bash
# Download the binary
go install github.com/nousefreak/projecthelper@latest
# Install the ph alias
projecthelper install
```

After upgrading, regenerate any `ph` shell function installed by an older
version. If you manage the function yourself, update it to:

```bash
ph() {
    local script
    script=$(PROJECTHELPER_SHELL=1 projecthelper "$@") && eval "$script"
}
```

Call `projecthelper list_fzf` directly if you need to pipe its raw output.

## Commands

```bash
# Run setup (manages `.config/projecthelper/config.yaml`
ph setup

# Clone to `${basedir}/github.com/nousefreak/projecthelper`
ph clone https://github.com/nousefreak/projecthelper

# Clones all repos (set `GITHUB_TOKEN` to include private)
ph org github.com/nousefreak

# Open a fuzzyfinder that will `cd` to the repo
ph go [search]

# Shorthand for `ph go`
ph [search]

# Run a `git fetch` on all repos
ph update

# Show commits from the last 2 days, skipping repos under .worktrees directories
ph wdid 2 days
```

## Config

```yaml
# The root of all projects
basedir: $HOME/src

# Rename repository hosts to an alias for using different ssh keys
renameRepo:
  gh-personal: github.com/nousefreak
  gh-work: github.com/stenic

# Add extra static directories outside of the basedir
extraDirs:
  - $HOME/.config/nvim

# Exclude directories you don't want to include in the fuzzyfinder
# (dependency directories such as node_modules, vendor, .venv and .terraform are always skipped)
excludeDirs:
  - $HOME/src/gitlab.com/oldstuff

```

