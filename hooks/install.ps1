# Agents of Nullhaven installer for Claude Code on Windows (Windows PowerShell 5.1 or PowerShell 7).
#
#   & ([scriptblock]::Create((irm __TW_URL__/install.ps1))) YOUR-INSTALL-CODE
#
# Get the command from your account page: sign in with GitHub, then "Add a computer".
#
# What it does, and nothing else:
#   1. trades the one-time install code for this computer's token (the game server makes it)
#   2. puts the hook in %USERPROFILE%\.claude\hooks\tw-hook.ps1 and its settings in
#      %APPDATA%\agents-of-nullhaven\hook.env, with a random key that hashes your session ids on this
#      computer (it never leaves it)
#   3. adds the hook to %USERPROFILE%\.claude\settings.json for four events (UserPromptSubmit,
#      PostToolUse, PostToolUseFailure, Stop), async, so Claude Code never waits for it; a backup
#      of the old file is kept, and an old hook entry for SessionEnd is taken out
#   4. takes out the settings an older install left in %APPDATA%\tokenworks (its key is kept)
#
# The hook sends each action's kind, whether it worked and the hashed session
# (docs/design/work-report.md): never prompts, answers, paths, commands, tool names or output.
# To remove it: delete the tw-hook.ps1 entries from settings.json.
# (-Guild, from older instructions, is accepted and changes nothing.)
#
# $env:TW_URL overrides the server.
# Runs inside your PowerShell window, so it never calls exit: errors are thrown.
param([string]$Code = '', [switch]$Guild)

$ErrorActionPreference = 'Stop'
$url = if ($env:TW_URL) { $env:TW_URL } else { '__TW_URL__' }
$url = $url.TrimEnd('/')

function Get-ErrorText($err) {
    try { return ($err.ErrorDetails.Message | ConvertFrom-Json).error } catch { return $err.Exception.Message }
}

function Write-Utf8([string]$path, [string]$text) {
    [IO.File]::WriteAllText($path, $text, (New-Object Text.UTF8Encoding $false))
}

try {
    if ($Code -cmatch '^aon_') {
        throw "That's an invite code: open your invite link in a browser, sign in with GitHub, then use Add a computer on your account page."
    }
    if (-not $Code) {
        throw "usage: & ([scriptblock]::Create((irm $url/install.ps1))) YOUR-INSTALL-CODE (get it from your account page: Add a computer)"
    }
    if ($Code -cnotmatch '^aoc_[a-z0-9]{1,100}$') {
        throw "that doesn't look like an install code (get one from your account page: Add a computer)"
    }
    # Windows PowerShell 5.1 may not offer TLS 1.2 by default.
    try { [Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor [Net.SecurityProtocolType]::Tls12 } catch {}

    $userHome = if ($env:USERPROFILE) { $env:USERPROFILE } else { $HOME }
    $claude = Join-Path $userHome '.claude'
    $hookDir = Join-Path $claude 'hooks'
    $hook = Join-Path $hookDir 'tw-hook.ps1'
    $settings = Join-Path $claude 'settings.json'
    $confDir = Join-Path $env:APPDATA 'agents-of-nullhaven'
    $conf = Join-Path $confDir 'hook.env'
    # Where the settings were before the game had its name.
    $oldDir = Join-Path $env:APPDATA 'tokenworks'
    $oldConf = Join-Path $oldDir 'hook.env'

    # Check settings.json before anything is used up: a file we can't read stays untouched.
    $cfg = New-Object PSObject
    if (Test-Path -LiteralPath $settings) {
        try { $cfg = [IO.File]::ReadAllText($settings) | ConvertFrom-Json } catch { $cfg = $null }
        if ($cfg -isnot [Management.Automation.PSCustomObject]) {
            throw "$settings is not a JSON object; fix it (or move it away) and run this again"
        }
    }

    # 1. The install code for a token.
    Write-Host "Joining $url ..."
    try {
        $join = Invoke-RestMethod -Method Post -Uri "$url/api/join" -ContentType 'application/json' `
            -Body (@{ code = $Code } | ConvertTo-Json -Compress) -TimeoutSec 20 -UseBasicParsing
    } catch { throw "the server said: $(Get-ErrorText $_)" }
    $machine = [string]$join.machine; $token = [string]$join.token
    if ($machine -cnotmatch '^[a-z0-9][a-z0-9-]{0,31}$' -or $token -cnotmatch '^tw_[a-z0-9]{1,125}$') {
        throw "the server's answer made no sense"
    }

    # 2. The hook and its config.
    New-Item -ItemType Directory -Force -Path $hookDir, $confDir | Out-Null
    $script = (Invoke-WebRequest -Uri "$url/hook/tw-hook.ps1" -TimeoutSec 20 -UseBasicParsing).Content
    if ($script -is [byte[]]) { $script = [Text.Encoding]::UTF8.GetString($script) }
    if (-not $script.StartsWith('# Agents of Nullhaven hook')) { throw "the hook download looks wrong" }
    Write-Utf8 $hook $script
    $lines = "TW_URL=$url`r`nTW_TOKEN=$token`r`nTW_MACHINE=$machine`r`n"
    # The key the session is hashed with stays the same across installs (the same sessions
    # keep their adventurers); a new one is made the first time.
    $salt = ''
    foreach ($f in @($conf, $oldConf)) {
        if ($salt -or -not (Test-Path -LiteralPath $f)) { continue }
        foreach ($l in [IO.File]::ReadAllLines($f)) { if ($l -cmatch '^TW_SALT=([0-9a-f]{32,64})$') { $salt = $Matches[1] } }
    }
    if (-not $salt) {
        $bytes = New-Object byte[] 16
        $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
        try { $rng.GetBytes($bytes) } finally { $rng.Dispose() }
        $salt = -join ($bytes | ForEach-Object { $_.ToString('x2') })
    }
    $lines += "TW_GUILD=1`r`nTW_SALT=$salt`r`n"
    Write-Utf8 $conf $lines

    # 3. Claude Code's settings: add the hook once per event, keep everything else.
    if (Test-Path -LiteralPath $settings) {
        Copy-Item -LiteralPath $settings -Destination ($settings + '.bak-aon-' + (Get-Date -Format 'yyyyMMdd-HHmmss'))
    }
    $exe = if ($env:OS -ceq 'Windows_NT') { 'powershell.exe' } else { 'pwsh' }
    $command = $exe + ' -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "' + $hook.Replace('\', '/') + '"'
    # Windows PowerShell 5.1 writes some arrays as {"value":[...],"Count":n} unless this type
    # data is gone (a known bug; nothing to remove on PowerShell 7).
    Remove-TypeData System.Array -ErrorAction SilentlyContinue
    if ($cfg.hooks -isnot [Management.Automation.PSCustomObject]) {
        $cfg | Add-Member -NotePropertyName hooks -NotePropertyValue (New-Object PSObject) -Force
    }
    $events = @('Stop', 'UserPromptSubmit', 'PostToolUse', 'PostToolUseFailure')
    # SessionEnd was the old work reports' event: a hook left there goes.
    foreach ($e in @('SessionEnd')) {
        if ($null -eq $cfg.hooks.$e) { continue }
        $kept = @(foreach ($grp in @($cfg.hooks.$e | Where-Object { $null -ne $_ })) {
            if ($null -eq $grp.hooks) { continue }
            $hs = @($grp.hooks | Where-Object { [string]$_.command -cnotmatch 'tw-hook\.(sh|ps1)' })
            if ($hs.Count -gt 0) { $grp.hooks = $hs; $grp }
        })
        if ($kept.Count -gt 0) { $cfg.hooks | Add-Member -NotePropertyName $e -NotePropertyValue $kept -Force }
        else { $cfg.hooks.PSObject.Properties.Remove($e) }
    }
    foreach ($e in $events) {
        $groups = @($cfg.hooks.$e | Where-Object { $null -ne $_ })
        $have = @($groups | ForEach-Object { @($_.hooks) } | Where-Object { [string]$_.command -match 'tw-hook\.(sh|ps1)' })
        if ($have.Count -gt 0) { continue }
        $groups += [PSCustomObject]@{ hooks = @([PSCustomObject]@{ type = 'command'; command = $command; async = $true; timeout = 5 }) }
        $cfg.hooks | Add-Member -NotePropertyName $e -NotePropertyValue $groups -Force
    }
    Write-Utf8 $settings ($cfg | ConvertTo-Json -Depth 32)
    # The old settings are carried over: they go (the folder too, if nothing else is in it).
    if (Test-Path -LiteralPath $oldConf) { Remove-Item -LiteralPath $oldConf -Force }
    if ((Test-Path -LiteralPath $oldDir) -and -not (Get-ChildItem -LiteralPath $oldDir -Force)) { Remove-Item -LiteralPath $oldDir -Force }
    Write-Host "Hook installed: $hook (machine $machine)"
    Write-Host "Your guild: $url (sign in with GitHub)"

    Write-Host ''
    Write-Host "Send Claude Code a prompt: your guild's adventurers set out, live on your guild page."
} catch {
    Write-Host "install: $($_.Exception.Message)" -ForegroundColor Red
}
