# Agents of Nullhaven hook for Claude Code on Windows (Windows PowerShell 5.1 or PowerShell 7).
#
# Sends one work report per finished agent turn: counts and kinds only (schema:
# docs/design/work-report.md). Never prompts, answers, paths, commands, tool names or output.
# The report is built from the session's transcript, the file Claude Code keeps on this disk.
# Same rules as tw-hook.sh; both pass the same golden file (hooks/hooks_test.go).
# Guild mode (TW_GUILD=1, set by the installer's -Guild): each action's kind, whether it worked
# and the session hashed with TW_SALT also go out, as they happen (work-report.md, "Guild mode").
#
# Config: %APPDATA%\tokenworks\hook.env (or $env:TW_CONFIG), lines of KEY=VALUE:
#   TW_URL=http://192.168.0.20:8088
#   TW_TOKEN=tw_...
#   TW_MACHINE=pc
#   TW_GUILD=1                    guild mode (only with -Guild)
#   TW_SALT=<32+ hex>             the key the session is hashed with; never sent
#
# Usage:
#   tw-hook.ps1                   hook mode: Claude Code's hook JSON on stdin; silent. Register it
#                                 with "async": true so Claude Code never waits for it.
#   tw-hook.ps1 -DryRun           same input, prints what it would send instead
#   tw-hook.ps1 -Report FILE [-Turns N]  prints the reports of a transcript's last N turns (1)
#   tw-hook.ps1 -Dump [-Days N]   prints a report for every turn of the last N days (7) of every
#                                 local transcript; sends nothing
param([switch]$DryRun, [string]$Report = '', [int]$Turns = 1, [switch]$Dump, [int]$Days = 7)

$ErrorActionPreference = 'Stop'
$reTime = '^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?Z$'
$reId = '^[A-Za-z0-9-]{1,64}$'

# Windows PowerShell 5.1 can't open paths over 260 characters, and Claude Code's folder names
# for scratch workspaces get that long (with \subagents\... added). The \\?\ prefix lifts the
# limit; .NET's own file calls accept it.
function Get-LongPath([string]$p) {
    if ($env:OS -ceq 'Windows_NT' -and $p -cmatch '^[A-Za-z]:\\' ) { return '\\?\' + $p }
    return $p
}

function Read-Lines($path, [int]$from = 0) {
    # Claude Code may be writing the file: open it shared.
    $fs = New-Object IO.FileStream $path, 'Open', 'Read', 'ReadWrite'
    $sr = New-Object IO.StreamReader $fs, (New-Object Text.UTF8Encoding $false)
    try {
        $lines = New-Object Collections.Generic.List[string]
        while ($null -ne ($l = $sr.ReadLine())) { $lines.Add($l) }
        return , $lines
    } finally { $sr.Dispose() }
}

# Known gap: ConvertFrom-Json rejects a record whose keys differ only by case (jq takes it), so
# such a record (rare: tool input with both "id" and "ID") is skipped here.
# Only user and assistant records matter, and parsing JSON is slow in Windows PowerShell 5.1:
# other lines are skipped unread, and in a very long line (a big tool output) long strings
# are blanked before parsing. Only the start of short texts is ever read (the interrupt
# marker), and an assistant record (its shell commands count) is always parsed whole.
$reLong = New-Object Text.RegularExpressions.Regex '"(?:[^"\\]|\\.){1000,}"'
function ConvertFrom-Lines($lines, [int]$from = 0) {
    $out = New-Object Collections.Generic.List[object]
    for ($i = $from; $i -lt $lines.Count; $i++) {
        $l = $lines[$i]
        if (-not ($l.Contains('"type":"user"') -or $l.Contains('"type":"assistant"') -or
                $l.Contains('"type": "user"') -or $l.Contains('"type": "assistant"'))) { continue }
        $o = $null
        if ($l.Length -gt 20000) {
            try { $o = $reLong.Replace($l, '""') | ConvertFrom-Json } catch { $o = $null }
            if ($null -ne $o -and $o.type -ceq 'assistant') { $o = $null }
        }
        if ($null -eq $o) { try { $o = $l | ConvertFrom-Json } catch { continue } }
        if ($o -is [Management.Automation.PSCustomObject]) { $out.Add($o) }
    }
    return , $out
}

function Get-Str($v) {
    # PowerShell 7 turns ISO time strings into dates; turn them back.
    if ($v -is [DateTime]) { return $v.ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ss.fffZ', [Globalization.CultureInfo]::InvariantCulture) }
    if ($v -is [string]) { return $v }
    return $null
}

function Get-Group([string]$name) {
    if (@('Read', 'NotebookRead') -ccontains $name) { return 'read' }
    if (@('Grep', 'Glob', 'LS') -ccontains $name) { return 'search' }
    if (@('WebFetch', 'WebSearch') -ccontains $name) { return 'web' }
    if (@('Edit', 'Write', 'MultiEdit', 'NotebookEdit') -ccontains $name) { return 'edit' }
    if (@('Bash', 'PowerShell') -ccontains $name) { return 'shell' }
    if (@('Agent', 'Task') -ccontains $name) { return 'agent' }
    return 'other'
}

# jq's idea of true: the JSON value true, not "true" or 1.
function Test-True($v) { return ($v -is [bool]) -and $v }

# A token count: missing, or a whole number of at least 0 (a float or a string is not).
function Test-Count($v) {
    return ($null -eq $v) -or ((($v -is [int]) -or ($v -is [long])) -and $v -ge 0)
}

# A shell command only looks if every part of it starts with a reading command and none writes
# to a file. Runs here; the command is never sent.
function Test-Looks([string]$cmd) {
    $cmd = $cmd -creplace "'[^']*'", "''" -creplace '"([^"\\]|\\.)*"', '""'
    foreach ($seg in ($cmd -csplit '&&|\|\||;|\||\n')) {
        $seg = $seg.Trim() -creplace '^((do|then|else|time|sudo|nice|env|timeout\s+\S+|[A-Za-z_][A-Za-z0-9_]*=\S*)\s+)+', ''
        if ($seg -eq '' -or $seg -cmatch '^([A-Za-z_][A-Za-z0-9_]*=\S*|(cd|for|while|if|done|fi|esac|set|export|true|[{}])(\s.*)?)$') { continue }
        if ($seg -cmatch '>>?\s*[^&\s]' -and $seg -cnotmatch '>>?\s*/dev/null') { return $false }
        $w = @($seg -csplit '\s+' | Where-Object { $_ -ne '' })
        $c = $w[0]
        $look = ($c -cmatch '^(cat|head|tail|less|more|grep|egrep|rg|find|fd|ls|tree|wc|jq|yq|awk|diff|file|stat|du|df|ps|pwd|which|type|echo|printf|sort|uniq|cut|tr|column|nl|date|sleep|basename|dirname|realpath|test|md5sum|sha256sum|xxd|od|Get-Content|Get-ChildItem|Select-String|Test-Path|gc|gci|dir|type)$') -or
            ($c -ceq 'sed' -and -not ($w | Where-Object { $_.StartsWith('-i') })) -or
            ($c -ceq 'git' -and $w.Count -gt 1 -and $w[1] -cmatch '^(log|status|diff|show|blame|branch|remote|rev-parse|ls-files|grep)$')
        if (-not $look) { return $false }
    }
    return $true
}

function Get-Content-Blocks($rec) {
    $c = $rec.message.content
    if ($c -is [array]) { return $c }
    return @()
}

function Get-Uses($recs) {
    foreach ($r in $recs) {
        if ($r.type -ceq 'assistant') {
            foreach ($b in (Get-Content-Blocks $r)) {
                if ($b -is [Management.Automation.PSCustomObject] -and $b.type -ceq 'tool_use') { $b }
            }
        }
    }
}

function Get-Tokens($recs) {
    $seen = New-Object 'Collections.Generic.HashSet[string]' ([StringComparer]::Ordinal)
    $sum = [ordered]@{ in = [long]0; out = [long]0; thinking = [long]0 }; $any = $false
    foreach ($r in $recs) {
        if ($r.type -cne 'assistant' -or $r.message.usage -isnot [Management.Automation.PSCustomObject]) { continue }
        $id = $r.message.id; if ($id -isnot [string]) { $id = $r.uuid }; if ($id -isnot [string]) { $id = '' }
        if (-not $seen.Add($id)) { continue }
        $u = $r.message.usage; $any = $true
        $vals = @($u.input_tokens, $u.cache_creation_input_tokens, $u.cache_read_input_tokens, $u.output_tokens)
        $th = $null
        if ($null -ne $u.output_tokens_details) {
            if ($u.output_tokens_details -isnot [Management.Automation.PSCustomObject]) { return $null }
            $th = $u.output_tokens_details.thinking_tokens
        }
        foreach ($v in ($vals + , $th)) {
            if (-not (Test-Count $v)) { return $null }
        }
        $sum.in += [long]$u.input_tokens + [long]$u.cache_creation_input_tokens + [long]$u.cache_read_input_tokens
        $sum.out += [long]$u.output_tokens
        $sum.thinking += [long]$th
    }
    if (-not $any) { return $null }
    return $sum
}

function Get-Text($rec) {
    $c = $rec.message.content
    if ($c -is [string]) { return $c }
    return (@(Get-Content-Blocks $rec | Where-Object { $_ -is [Management.Automation.PSCustomObject] -and $_.type -ceq 'text' -and $_.text -is [string] } | ForEach-Object { $_.text }) -join '')
}

# Reports for the turns in $recs (all records of a transcript, or its tail), in order.
function Build-Reports($recs, $subs, [string]$machine, [string]$session, [string]$since) {
    if ($session -cnotmatch $reId) { return }
    $byTurn = New-Object Collections.Specialized.OrderedDictionary ([StringComparer]::Ordinal); $cur = $null
    foreach ($r in $recs) {
        if (Test-True $r.isSidechain) { continue }
        if ($r.promptId -is [string]) { $cur = $r.promptId }
        if ($null -eq $cur) { continue }
        if (-not $byTurn.Contains($cur)) { $byTurn[$cur] = New-Object Collections.Generic.List[object] }
        $byTurn[$cur].Add($r)
    }
    foreach ($turn in $byTurn.Keys) {
      # A record of an unexpected shape never stops the other turns.
      try {
        $t = $byTurn[$turn]
        if (-not ($t | Where-Object { $_.type -ceq 'assistant' })) { continue }
        if ($turn -cnotmatch $reId) { continue }
        $runs = @(Get-Uses $t | Where-Object { $_.name -ceq 'Agent' -or $_.name -ceq 'Task' } |
            ForEach-Object { Get-Str $_.id } | Where-Object { $_ -and $subs.ContainsKey($_) } | ForEach-Object { , $subs[$_] })
        $rs = New-Object Collections.Generic.List[object]
        $rs.AddRange($t); foreach ($run in $runs) { $rs.AddRange($run) }

        # Start from the turn's own records; the end also covers its subagents, which may still
        # be working after Stop (a later copy then replaces this one on the server).
        $stamps = { param($rs)
            [string[]]$a = @($rs | Where-Object { $_.type -ceq 'user' -or $_.type -ceq 'assistant' } |
                ForEach-Object { Get-Str $_.timestamp } | Where-Object { $_ })
            [Array]::Sort($a, [StringComparer]::Ordinal)
            , $a }
        $times = & $stamps $t; $all = & $stamps $rs
        if ($times.Count -eq 0) { continue }
        $start = [string]$times[0]; $end = [string]$all[-1]
        if ($start -cnotmatch $reTime -or $end -cnotmatch $reTime) { continue }
        if ($since -and [string]::CompareOrdinal($start, $since) -lt 0) { continue }

        $calls = [ordered]@{ read = 0; search = 0; web = 0; edit = 0; shell_look = 0; shell_do = 0; agent = 0; other = 0 }
        foreach ($u in (Get-Uses $rs)) {
            if ($u.name -isnot [string]) { continue }
            $g = Get-Group $u.name
            if ($g -eq 'shell') {
                $cmd = ''; if ($u.input -and $u.input.command -is [string]) { $cmd = $u.input.command }
                if (Test-Looks $cmd) { $g = 'shell_look' } else { $g = 'shell_do' }
            }
            $calls[$g]++
        }
        $failed = 0
        foreach ($r in $rs) {
            if ($r.type -ceq 'user') {
                foreach ($b in (Get-Content-Blocks $r)) {
                    if ($b -is [Management.Automation.PSCustomObject] -and $b.type -ceq 'tool_result' -and (Test-True $b.is_error)) { $failed++ }
                }
            }
        }
        $interrupted = $false
        foreach ($r in $t) {
            if ($r.type -ceq 'user' -and (Get-Text $r).StartsWith('[Request interrupted', [StringComparison]::Ordinal)) { $interrupted = $true }
        }
        $out = [ordered]@{ v = 1; agent = 'claude-code'; machine = $machine; session = $session; turn = $turn
            start = $start; end = $end; calls = $calls; failed = $failed; subagents = $runs.Count }
        $tok = Get-Tokens $rs
        if ($tok) { $out.tokens = $tok }
        $out.interrupted = $interrupted
        $out | ConvertTo-Json -Compress -Depth 5
      } catch { continue }
    }
}

# Reports for a transcript. $all = every turn, else the last two (the hook's case: the one
# that just ended, and the one before it in case it was interrupted).
function Get-Reports([string]$file, [string]$session, [string]$since, [bool]$all, [string]$machine) {
    $file = Get-LongPath $file
    if (-not [IO.File]::Exists($file)) { return }
    $lines = Read-Lines $file
    $from = 0
    if (-not $all) {
        $first = [ordered]@{}
        for ($i = 0; $i -lt $lines.Count; $i++) {
            $m = [regex]::Match($lines[$i], '"promptId": *"([A-Za-z0-9-]*)"')
            if ($m.Success -and -not $first.Contains($m.Groups[1].Value)) { $first[$m.Groups[1].Value] = $i }
        }
        if ($first.Count -eq 0) { return }
        $starts = @($first.Values)
        $from = $starts[[Math]::Max(0, $starts.Count - 2)]
    }
    $recs = ConvertFrom-Lines $lines $from

    $subs = New-Object Collections.Hashtable ([StringComparer]::Ordinal)
    $dir = [IO.Path]::Combine(($file -replace '\.jsonl$', ''), 'subagents')
    if ([IO.Directory]::Exists($dir)) {
        $metas = [IO.Directory]::GetFiles($dir, '*.meta.json'); [Array]::Sort($metas, [StringComparer]::Ordinal)
        foreach ($meta in $metas) {
            try { $tu = Get-Str (([IO.File]::ReadAllText($meta)) | ConvertFrom-Json).toolUseId } catch { continue }
            if (-not $tu -or $tu -cnotmatch '^[A-Za-z0-9_-]{1,64}$') { continue }
            $sub = $meta -replace '\.meta\.json$', '.jsonl'
            if (-not [IO.File]::Exists($sub)) { continue }
            if (-not $subs.ContainsKey($tu)) { $subs[$tu] = New-Object Collections.Generic.List[object] }
            $subs[$tu].AddRange((ConvertFrom-Lines (Read-Lines $sub)))
        }
    }
    Build-Reports $recs $subs $machine $session $since
}

# The guild action for a hook input as JSON, or $null (guild mode off, no key, or an event that
# isn't an action). Only the tool's group and whether it failed are read (and a shell command,
# here, to tell a look from a strike). The session id is hashed here and never sent.
function Get-Action($in, [string]$session, $cfg) {
    if ($cfg.TW_GUILD -cne '1' -or $cfg.TW_SALT -cnotmatch '^[0-9a-f]{32,64}$') { return $null }
    $name = Get-Str $in.tool_name
    $g = if ($name) { Get-Group $name } else { 'other' }
    $k = switch ($g) {
        { $_ -in 'read', 'search', 'web' } { 'look'; break }
        'edit' { 'strike'; break }
        'shell' {
            $cmd = ''; if ($in.tool_input -and $in.tool_input.command -is [string]) { $cmd = $in.tool_input.command }
            if (Test-Looks $cmd) { 'look' } else { 'strike' }; break
        }
        'agent' { 'ally'; break }
        default { 'other' }
    }
    $ok = 'true'
    switch -CaseSensitive ([string]$in.hook_event_name) {
        'UserPromptSubmit' { $k = 'prompt' }
        'Stop' { $k = 'end' }
        'PostToolUse' { }
        'PostToolUseFailure' { if (Test-True $in.is_interrupt) { return $null }; $ok = 'false' }
        default { return $null }
    }
    $sha = [Security.Cryptography.SHA256]::Create()
    try { $h = $sha.ComputeHash([Text.Encoding]::UTF8.GetBytes($cfg.TW_SALT + ':' + $session)) } finally { $sha.Dispose() }
    $s = (-join ($h | ForEach-Object { $_.ToString('x2') })).Substring(0, 32)
    return '{"k":"' + $k + '","ok":' + $ok + ',"s":"' + $s + '"}'
}

function Get-SessionId([string]$file) { return [IO.Path]::GetFileNameWithoutExtension($file) }

try {
    $cfg = @{ TW_URL = ''; TW_TOKEN = ''; TW_MACHINE = ''; TW_GUILD = ''; TW_SALT = '' }
    $conf = $env:TW_CONFIG
    if (-not $conf -and $env:APPDATA) { $conf = Join-Path $env:APPDATA 'tokenworks\hook.env' }
    if ($conf -and (Test-Path -LiteralPath $conf -PathType Leaf)) {
        foreach ($line in [IO.File]::ReadAllLines($conf)) {
            $k, $v = $line -split '=', 2
            if ($null -ne $v -and $cfg.ContainsKey($k.Trim())) { $cfg[$k.Trim()] = $v.Trim() }
        }
    }
    $machine = $cfg.TW_MACHINE; if (-not $machine) { $machine = 'local' }

    if ($Report) {
        @(Get-Reports $Report (Get-SessionId $Report) '' $true $machine) | Select-Object -Last $Turns |
            ForEach-Object { [Console]::Out.WriteLine($_) }
        exit 0
    }
    if ($Dump) {
        $home_ = $env:USERPROFILE; if (-not $home_) { $home_ = $env:HOME }
        $root = Join-Path (Join-Path $home_ '.claude') 'projects'
        $since = [DateTime]::UtcNow.AddDays(-$Days).ToString('yyyy-MM-ddTHH:mm:ssZ', [Globalization.CultureInfo]::InvariantCulture)
        $cut = [DateTime]::Now.AddDays( - ($Days + 1))
        if (Test-Path -LiteralPath $root) {
            # Only this machine's own sessions: a project folder is named after its absolute path,
            # "C--Users-..." on Windows, "-home-..." on Linux or macOS. The Claude desktop app keeps
            # copies of sessions it follows on other machines under their machine's names: skipped.
            $own = if ($env:OS -ceq 'Windows_NT') { '^[A-Za-z]--' } else { '^-' }
            foreach ($d in (Get-ChildItem -LiteralPath $root -Directory | Where-Object { $_.Name -cmatch $own })) {
                foreach ($f in (Get-ChildItem -LiteralPath $d.FullName -Filter '*.jsonl' -File | Where-Object { $_.LastWriteTime -gt $cut })) {
                    # Progress on stderr, so the dump itself stays clean.
                    [Console]::Error.WriteLine(('{0:HH:mm:ss}  {1,6:N1} MB  {2}' -f (Get-Date), ($f.Length / 1MB), $f.Name))
                    Get-Reports $f.FullName (Get-SessionId $f.FullName) $since $true $machine | ForEach-Object { [Console]::Out.WriteLine($_) }
                }
            }
        }
        exit 0
    }

    # Hook mode: a report for the last turns at Stop, UserPromptSubmit and SessionEnd; in guild
    # mode also the action, at UserPromptSubmit, PostToolUse, PostToolUseFailure and Stop.
    # Read stdin as UTF-8 without touching the console's code page (works with no console too).
    $reader = New-Object IO.StreamReader ([Console]::OpenStandardInput()), (New-Object Text.UTF8Encoding $false)
    $in = $reader.ReadToEnd() | ConvertFrom-Json
    $hookEvent = [string]$in.hook_event_name
    if ($hookEvent -cnotin 'Stop', 'UserPromptSubmit', 'SessionEnd', 'PostToolUse', 'PostToolUseFailure') { exit 0 }
    $session = Get-Str $in.session_id; $file = Get-Str $in.transcript_path
    if (-not $session -or $session -cnotmatch $reId -or -not $file -or -not $file.EndsWith('.jsonl')) { exit 0 }
    $act = Get-Action $in $session $cfg
    $withReport = $hookEvent -cnotin 'PostToolUse', 'PostToolUseFailure'

    if ($DryRun) {
        if ($act) { [Console]::Out.WriteLine($act) }
        if ($withReport) { Get-Reports $file $session '' $false $machine | ForEach-Object { [Console]::Out.WriteLine($_) } }
        exit 0
    }
    if (-not ($cfg.TW_URL -and $cfg.TW_TOKEN -and $cfg.TW_MACHINE)) { exit 0 }

    Add-Type -AssemblyName System.Net.Http
    $client = New-Object System.Net.Http.HttpClient
    $client.Timeout = [TimeSpan]::FromSeconds(2)
    $post = { param([string]$path, [string]$body)
        $req = New-Object System.Net.Http.HttpRequestMessage 'Post', ($cfg.TW_URL.TrimEnd('/') + $path)
        $req.Headers.Authorization = New-Object System.Net.Http.Headers.AuthenticationHeaderValue 'Bearer', $cfg.TW_TOKEN
        $req.Content = New-Object System.Net.Http.StringContent $body, ([Text.Encoding]::UTF8), 'application/json'
        $client.SendAsync($req) }
    $tasks = New-Object Collections.Generic.List[object]
    # The action goes at once (the guild plays it live).
    if ($act) { $tasks.Add((& $post '/api/guild/event' $act)) }
    if ($withReport) {
        # Claude Code writes the transcript a little after the hook fires: give it a moment.
        Start-Sleep -Milliseconds 1500
        foreach ($r in @(Get-Reports $file $session '' $false $machine)) { $tasks.Add((& $post '/api/reports' $r)) }
    }
    if ($tasks.Count -eq 0) { exit 0 }
    try { [void][Threading.Tasks.Task]::WaitAll([Threading.Tasks.Task[]]$tasks.ToArray(), 2000) } catch {}
} catch {}
exit 0
