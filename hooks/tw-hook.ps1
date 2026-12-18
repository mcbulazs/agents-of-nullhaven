# tokenworks hook for Claude Code on Windows (Windows PowerShell 5.1 or PowerShell 7).
#
# Reads the hook's JSON from stdin and POSTs only metadata to tokenworks: hook name,
# tool name, success, session id, tool_use_id, the working folder's name and the time.
# Never prompts, paths, commands, file contents or tool output.
#
# Config: %APPDATA%\tokenworks\hook.env (or $env:TW_CONFIG), lines of KEY=VALUE:
#   TW_URL=http://192.168.0.20:8088
#   TW_TOKEN=tw_...
#   TW_MACHINE=pc
#   TW_SEND_PROJECT=1     # 0 = don't send the folder name
#
# Register it with "async": true in Claude Code's settings so it never blocks Claude.
# The request itself gives up after 1 s, and the script always exits 0 silently.

$ErrorActionPreference = 'Stop'
try {
    $conf = $env:TW_CONFIG
    if (-not $conf) { $conf = Join-Path $env:APPDATA 'tokenworks\hook.env' }
    if (-not (Test-Path -LiteralPath $conf)) { exit 0 }

    $cfg = @{ TW_URL = ''; TW_TOKEN = ''; TW_MACHINE = ''; TW_SEND_PROJECT = '1' }
    foreach ($line in [IO.File]::ReadAllLines($conf)) {
        $k, $v = $line -split '=', 2
        if ($null -ne $v -and $cfg.ContainsKey($k.Trim())) { $cfg[$k.Trim()] = $v.Trim() }
    }
    if (-not ($cfg.TW_URL -and $cfg.TW_TOKEN -and $cfg.TW_MACHINE)) { exit 0 }

    # Read stdin as UTF-8 without touching the console's code page (works with no console too).
    $reader = New-Object System.IO.StreamReader ([Console]::OpenStandardInput()), (New-Object System.Text.UTF8Encoding $false)
    $in = $reader.ReadToEnd() | ConvertFrom-Json

    function Test-Str($value, $pattern) {
        return ($value -is [string]) -and ($value -cmatch $pattern)
    }

    # Build a fresh object from an allow-list; nothing from the input passes through unchecked.
    $out = [ordered]@{}
    switch -CaseSensitive ([string]$in.hook_event_name) {
        'UserPromptSubmit'   { $out.hook = 'UserPromptSubmit' }
        'PostToolUse'        { $out.hook = 'PostToolUse'; $out.ok = $true }
        'PostToolUseFailure' { $out.hook = 'PostToolUse'; $out.ok = $false }
        'Stop'               { $out.hook = 'Stop' }
        'SessionEnd'         { $out.hook = 'SessionEnd' }
        default              { exit 0 }
    }
    $out.machine = $cfg.TW_MACHINE
    $out.at = [DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ss.fffZ', [Globalization.CultureInfo]::InvariantCulture)
    if (-not (Test-Str $in.session_id '^[A-Za-z0-9-]{1,64}$')) { exit 0 }
    $out.session = $in.session_id
    if ($out.hook -eq 'PostToolUse') {
        if (-not (Test-Str $in.tool_name '^[A-Za-z0-9_:.-]{1,64}$')) { exit 0 }
        $out.tool = $in.tool_name
        if (Test-Str $in.tool_use_id '^[A-Za-z0-9_-]{1,64}$') { $out.id = $in.tool_use_id }
    }
    if ($cfg.TW_SEND_PROJECT -ne '0' -and ($in.cwd -is [string])) {
        $name = ($in.cwd.TrimEnd('/', '\') -split '[/\\]')[-1]
        if (Test-Str $name '^[^/\\\x00-\x1f\x7f]{1,64}$') { $out.project = $name }
    }
    $json = $out | ConvertTo-Json -Compress

    Add-Type -AssemblyName System.Net.Http
    $client = New-Object System.Net.Http.HttpClient
    $client.Timeout = [TimeSpan]::FromSeconds(1)
    $req = New-Object System.Net.Http.HttpRequestMessage 'Post', ($cfg.TW_URL.TrimEnd('/') + '/api/events')
    $req.Headers.Authorization = New-Object System.Net.Http.Headers.AuthenticationHeaderValue 'Bearer', $cfg.TW_TOKEN
    $req.Content = New-Object System.Net.Http.StringContent $json, ([Text.Encoding]::UTF8), 'application/json'
    try { [void]$client.SendAsync($req).Wait(1000) } catch {}
} catch {}
exit 0
