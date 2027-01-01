# bash

Works like [zsh](SHELL_INTEGRATION_MACOS_ZSH.md): one marked block, a backup before the first change, the same `PRODTAG_ENABLED` and `PRODTAG_DEBUG` switches.

## Which file

On Linux the block goes in `.bashrc`. macOS opens login shells, so there it goes in the first of `.bash_profile`, `.bash_login` or `.profile` that exists. ProdTag does not create a `.bash_profile` when a `.profile` exists, because that would hide it.

## How it works

- **bash 4.4 and later:** `PS0` marks the start of a command.
- **bash 3.2**, which macOS ships: a `DEBUG` trap does.

In both, a `DEBUG` trap also notes what ran, to tell a repeated command from one that was kept out of history. A trap you already have keeps working.

`PROMPT_COMMAND` notices the end, whether yours is a string or an array. The command text is read from history, so a command you keep out of history is never seen.

Cost on bash 3.2: about 0.4 ms per command, or 1.8 ms when the text is needed to decide.

Both ways are tested on every push: bash 3.2 on macOS and bash 5 on Ubuntu.
