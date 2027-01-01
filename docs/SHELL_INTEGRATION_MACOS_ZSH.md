# zsh

Connect it from **Terminals** in the app. ProdTag adds one marked block to your `.zshrc`:

```sh
# >>> ProdTag >>>
...
# <<< ProdTag <<<
```

It saves a copy as `.zshrc.prodtag-backup` before the first change. Disconnecting removes the block and nothing else. If the markers are damaged, ProdTag reports it and leaves the file alone. `ZDOTDIR` is respected.

New terminals pick it up by themselves. The Terminals page has a line to copy for one that is already open.

## How it works

`prodtag.zsh` uses zsh's `preexec` and `precmd` hooks to note the command, its exit code and its duration, then checks `shell-filter.txt`. Only a possible match starts the helper, in the background. Your exit code and prompt are left as they were. Cost: about 0.07 ms per command.

## Switches

For this terminal only:

```bash
export PRODTAG_ENABLED=0
```

Log every decision to `${TMPDIR:-/tmp}/prodtag-debug.log`. The log includes the commands you type, so turn it off afterwards:

```bash
export PRODTAG_DEBUG=1
```

## No sound?

Run the doctor from the Terminals page, or:

```bash
"$HOME/Library/Application Support/ProdTag/bin/prodtag-helper" doctor
```
