[CmdletBinding()]
param()
$ErrorActionPreference = 'Stop'
$project = Split-Path -Parent $PSScriptRoot
$source = Join-Path $project 'FustyMarketAnalyzer.exe'
$root = Join-Path ([Environment]::GetFolderPath('LocalApplicationData')) 'Programs\FustyMarketAnalyzer'
$title = "Fusty's Market Analyzer"
$info = (Get-Item -LiteralPath $source).VersionInfo
if ($info.ProductName -ne $title) { throw 'Check the app name and Windows resources before installing.' }
$version = $info.ProductVersion
if ($version -notmatch '^\d+\.\d+\.\d+$') { throw 'Unexpected version' }
$folder = Join-Path $root "v$version"
$exe = Join-Path $folder 'FustyMarketAnalyzer.exe'
if (Test-Path -LiteralPath $exe) {
    if ((Get-Item -LiteralPath $exe).VersionInfo.ProductName -ne $title) { throw "File already in use: $exe" }
}
$shell = New-Object -ComObject WScript.Shell
$links = foreach ($location in 'DesktopDirectory','Programs') {
    $filename = Join-Path ([Environment]::GetFolderPath($location)) "$title.lnk"
    $link = $shell.CreateShortcut($filename)
    if ((Test-Path -LiteralPath $filename) -and $link.TargetPath -ne $exe) {
        $previous = [IO.Path]::GetFullPath($link.TargetPath)
        if (!$previous.StartsWith("$root\", [StringComparison]::OrdinalIgnoreCase) -or
            [IO.Path]::GetFileName($previous) -ne 'FustyMarketAnalyzer.exe' -or
            !(Test-Path -LiteralPath $previous) -or
            (Get-Item -LiteralPath $previous).VersionInfo.ProductName -ne $title) {
            throw "Shortcut already in use: $filename"
        }
    }
    $link
}
[IO.Directory]::CreateDirectory($folder) | Out-Null
if (!(Test-Path -LiteralPath $exe) -or ((Get-FileHash -LiteralPath $exe).Hash -ne (Get-FileHash -LiteralPath $source).Hash)) {
    Copy-Item -LiteralPath $source -Destination $exe -Force
}
if ((Get-FileHash -LiteralPath $exe).Hash -ne (Get-FileHash -LiteralPath $source).Hash) { throw 'Copy verification failed.' }
foreach ($link in $links) {
    $link.TargetPath = $exe
    $link.Arguments = ""
    $link.WorkingDirectory = $folder
    $link.Description = "$title - STALZONE"
    $link.IconLocation = "$exe,0"
    $link.WindowStyle = 1
    $link.Save()
    $saved = $shell.CreateShortcut($link.FullName)
    if ($saved.TargetPath -ne $exe -or $saved.Arguments -ne '') { throw 'Shortcut verification failed.' }
    Write-Output $link.FullName
}
Write-Output $exe
