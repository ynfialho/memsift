<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo-dark.svg">
    <img src="assets/logo-light.svg" alt="memsift" width="400">
  </picture>
</p>

# memsift

A Claude Code plugin that curates the native auto memory.
It reads each repository's new memories, decides the scope of each learning, and moves the file to the right native location (project memory, rule, skill).
No database, server, or model of its own: the reasoning comes from the Claude in your session, and the writes come from the `curador` executable.

## Installation

macOS and Linux:

```bash
curl -fsSL https://raw.githubusercontent.com/ynfialho/memsift/main/install.sh | bash
```

Windows (PowerShell):

```powershell
& ([scriptblock]::Create((irm https://raw.githubusercontent.com/ynfialho/memsift/main/install.ps1)))
```

The scripts download `curador` from the latest release and check its SHA-256 against `checksums.txt`, aborting on a mismatch. They then install the binary and, if `claude` is on your `PATH`, add the marketplace and install the plugin.

| Variable | Purpose | Default |
|---|---|---|
| `MEMSIFT_VERSION` | version to install (`v1.0.0` or `1.0.0`) | latest release |
| `MEMSIFT_BIN_DIR` | binary folder | `~/.local/bin` (Windows: `%LOCALAPPDATA%\memsift\bin`) |
| `MEMSIFT_BASE_URL` | where to download the release files from | GitHub Releases |

Manual install (requires Go):

```bash
go install github.com/ynfialho/memsift/cmd/curador@latest
claude plugin marketplace add ynfialho/memsift
claude plugin install memsift@memsift --scope user
```

In your next Claude Code session, run `/memsift:curar-memoria`.

## The six levels

| Level | When | Where it goes |
|---|---|---|
| Discard | no longer useful (ephemeral, wrong, duplicated) | removed from auto memory; kept only in the backup |
| Repository | applies to the whole repository (default) | stays in the project's auto memory |
| Part of the repository | applies to some files or folders | `<repo>/.claude/rules/pessoal/<slug>.md` with `paths`, kept out of git via `.git/info/exclude` |
| Similar situation | applies to any project with similar files (seen in 2+ repositories) | `~/.claude/rules/memsift-<slug>.md` with `paths` |
| Skill | a recurring procedure (seen in 2+ repositories) | `~/.claude/skills/<slug>/SKILL.md` |
| Global | always applies, in every project | `~/.claude/rules/memsift-global-<slug>.md` |

Similar situation, skill, and global move a learning from the repository to your user scope, so memsift applies them only with your confirmation.

## Commands

| Command | What it does |
|---|---|
| `/memsift:curar-memoria` | curates the new memories of the current repository |
| `/memsift:memoria-escopos` | lists what was curated and where it lives, and undoes decisions |
| `/memsift:memoria-promover` | promotes ideas that showed up in several repositories |

The skills run only when you ask. When a session starts, the plugin tells you if memories are waiting to be curated.

## What lives where

- Curated memories and rules: in the native Claude Code locations from the table above.
- Plugin state (queue, decision log, backups for undo): `~/.claude/plugins/data/<id>/`.
- Executable: `~/.local/bin/curador` (Windows: `%LOCALAPPDATA%\memsift\bin\curador.exe`).

## Uninstall

```bash
claude plugin uninstall memsift
rm ~/.local/bin/curador
```

Curated memories, rules, and skills stay where they are. The plugin state (log and backups) is deleted unless you use `claude plugin uninstall memsift --keep-data`.

## Privacy

Everything runs locally. memsift sends nothing over the network: `curador` only reads and writes files on your machine, and curation happens in your own Claude Code session. Before writing outside the auto memory, `curador` scans the text for secrets and refuses the write if it finds any.

## License

MIT
