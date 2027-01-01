# ProdTag for PowerShell 5.1 and later: tells ProdTag when a command finishes.
#
# A command that no rule cares about starts no process at all; a match starts
# one short-lived helper in the background.
#
#   $env:PRODTAG_ENABLED = '0'   pause ProdTag in this terminal
#   $env:PRODTAG_DEBUG = '1'     log decisions to prodtag-debug.log in the temp folder

$global:ProdTagHelper = @PRODTAG_HELPER@
$global:ProdTagFilter = @PRODTAG_FILTER@

function global:Send-ProdTagEvent([bool]$Succeeded, $NativeExitCode) {
    if ($env:PRODTAG_ENABLED -eq '0' -or -not [IO.File]::Exists($global:ProdTagFilter)) { return }
    $entry = Get-History -Count 1
    if (-not $entry -or $entry.Id -eq $global:ProdTagLastId) { return }
    $global:ProdTagLastId = $entry.Id

    $code = if ($Succeeded) { 0 } elseif ($NativeExitCode -is [int] -and $NativeExitCode -ne 0) { $NativeExitCode } else { 1 }
    $outcome = if ($code -eq 0) { 'ok' } elseif (130, 141, 146, 148, -1073741510 -contains $code) { 'stopped' } else { 'fail' }
    $ms = [long]($entry.EndExecutionTime - $entry.StartExecutionTime).TotalMilliseconds
    $command = $entry.CommandLine

    $lines = [IO.File]::ReadAllLines($global:ProdTagFilter)
    $hit = $lines.Count -eq 0 -or $lines[0] -ne 'prodtag-filter 1'
    for ($i = 1; $i -lt $lines.Count -and -not $hit; $i++) {
        $fields = $lines[$i].Split("`t")
        $hit = ($fields[0] -eq $outcome -or $fields[0] -eq "$code") -and $ms -ge [long]$fields[1] -and $command.Contains($fields[2])
    }
    if ($env:PRODTAG_DEBUG -eq '1') {
        Add-Content -LiteralPath (Join-Path ([IO.Path]::GetTempPath()) 'prodtag-debug.log') -Value "powershell exit=$code ms=$ms sent=$([int]$hit) command=$command"
    }
    if (-not $hit -or -not [IO.File]::Exists($global:ProdTagHelper)) { return }

    # Base64 avoids PowerShell's unreliable quoting of native arguments.
    $json = @{ command = $command; exitCode = $code; durationMs = $ms; cwd = (Get-Location).Path } | ConvertTo-Json -Compress
    $info = New-Object Diagnostics.ProcessStartInfo $global:ProdTagHelper
    $info.Arguments = 'emit --quiet --payload ' + [Convert]::ToBase64String([Text.Encoding]::UTF8.GetBytes($json))
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    [void][Diagnostics.Process]::Start($info)
}

if (-not $global:ProdTagPrompt) {
    $global:ProdTagPrompt = $function:prompt
    # Commands from before ProdTag was loaded do not count.
    $global:ProdTagLastId = (Get-History -Count 1).Id
    function global:prompt {
        $succeeded = $?
        $nativeExitCode = $global:LASTEXITCODE
        try { Send-ProdTagEvent $succeeded $nativeExitCode } catch { }
        $global:LASTEXITCODE = $nativeExitCode
        # Give the original prompt the same $? it would have seen on its own.
        if (-not $succeeded) { Write-Error 'failed' -ErrorAction Ignore }
        & $global:ProdTagPrompt
    }
}
