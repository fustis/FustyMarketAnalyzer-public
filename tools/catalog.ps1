# Rebuild the item directory and the small set of icons for offline examples.
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$base = 'https://raw.githubusercontent.com/EXBO-Studio/stalzone-database/main'
$examples = @('y3nmw','4q7pl','l0og1','7l127','9dk7y','9mmq','j0w96','qjqw9','knp93','prl2','964ow','5n51','g4lk0','jkq7','401j','z7pn','9d3gy','96mj0','gyq5','y5w3','9nd0','9dknl','vr1n','jl26','1rl71','wjlrd')
if (!(Test-Path -LiteralPath 'web/icons')) { New-Item -ItemType Directory -Path 'web/icons' | Out-Null }
foreach ($realm in @('ru','global')) {
    $file = "checks/$realm-listing.json"
    if (!(Test-Path -LiteralPath 'checks')) {New-Item -ItemType Directory -Path 'checks' | Out-Null}
    if (!($args -contains '-cached') -or !(Test-Path -LiteralPath $file)) {
        curl.exe --max-time 40 -fsSL "$base/$realm/listing.json" -o $file
        if ($LASTEXITCODE) {throw "Catalog download failed $realm"}
    }
    $rows = Get-Content -LiteralPath $file -Encoding UTF8 -Raw | ConvertFrom-Json
    $items = foreach ($row in $rows) {
        $id = [IO.Path]::GetFileNameWithoutExtension($row.data)
        $name = $row.name.lines.ru
        if (!$name) { $name = $row.name.lines.en }
        if (!$name) { $name = $id }
        if ($id -notmatch '^[a-zA-Z0-9_-]+$') {throw "Unexpected id $id"}
        [ordered]@{id=$id;name=$name;cat=$row.data.Split('/')[2];icon=$row.icon;state=$row.status.state}
    }
    if ($items.Count -lt 1000) {throw 'Incomplete catalog'}
    $items | ConvertTo-Json -Compress -Depth 4 | Set-Content -LiteralPath "assets/$realm.json" -Encoding utf8NoBOM
    Write-Output "$realm $($items.Count)"
    if ($realm -eq 'ru') {
        $items | Where-Object { $_.id -in $examples } | ForEach-Object -Parallel {
            $u = $using:base + '/ru' + $_.icon
            $dest = "web/icons/$($_.id).png"
            if (!(Test-Path -LiteralPath $dest)) { curl.exe -fsSL --max-time 20 --retry 1 $u -o $dest }
        } -ThrottleLimit 4
    }
}
