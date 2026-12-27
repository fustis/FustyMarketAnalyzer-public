[CmdletBinding()]
param([switch]$Resources,[switch]$Install)
$ErrorActionPreference = 'Stop'
Push-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
try {
    if ($Resources -or !(Test-Path -LiteralPath 'resource_windows_amd64.syso')) {
        go run tools/icon.go
        if ($LASTEXITCODE) {throw 'App icon build failed'}
        windres --target=pe-x86-64 -i assets/windows.rc -O coff -o resource_windows_amd64.syso
        if ($LASTEXITCODE) {throw 'Resource compilation failed'}
    }
    go test -count=1 -timeout 90s ./...
    if ($LASTEXITCODE) {throw 'Tests failed'}
    go vet ./...
    if ($LASTEXITCODE) {throw 'go vet failed'}
    if (Get-Command node -ErrorAction SilentlyContinue) {
        foreach ($script in 'web/app.js','web/charts.js','web/daynight.js','web/resale.js','web/manual.js') {
            node --check $script
            if ($LASTEXITCODE) {throw 'Invalid JavaScript'}
        }
    }
    go build -trimpath -ldflags="-s -w -H windowsgui" -o FustyMarketAnalyzer.exe .
    if ($LASTEXITCODE) {throw 'Build failed'}
    if ($Install) { & (Join-Path $PSScriptRoot 'install.ps1') }
} finally {
    Pop-Location
}
