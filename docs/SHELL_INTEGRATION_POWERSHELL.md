# PowerShell

For Windows PowerShell 5.1 and PowerShell 7. Connect it from **Terminals** in the app. ProdTag adds one marked block to your profile and saves a backup before the first change.

If Windows blocks the profile because scripts are disabled, the Terminals page tells you.

## How it works

`prodtag.ps1` wraps your `prompt` function. When a command finishes it reads the text and timing from `Get-History`, checks `shell-filter.txt`, and starts the helper without a window if a rule might match. Your own prompt still runs, with `$?` and `$LASTEXITCODE` as they were.

Every push tests this in real PowerShell 5.1 and 7 sessions on Windows. Paths are written as plain ASCII, because PowerShell 5.1 would misread a user folder such as `José`. A profile keeps its own encoding and line endings.

## Switches

```powershell
$env:PRODTAG_ENABLED = '0'
```

```powershell
$env:PRODTAG_DEBUG = '1'
```

The debug log is `prodtag-debug.log` in your temp folder.
