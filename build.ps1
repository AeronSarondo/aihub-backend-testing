<#
Safe build helper: creates a controlled TEMP directory, clears Go cache,
builds the project into `server.exe`, and prints the file hash.

Usage (PowerShell):
    .\build.ps1

This script does NOT run the produced exe to avoid triggering AV automatically.
#>

$projectRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$altTemp = Join-Path $projectRoot 'go-temp'

Write-Host "Using TEMP/TMP: $altTemp"
New-Item -ItemType Directory -Path $altTemp -Force | Out-Null

$env:TEMP = $altTemp
$env:TMP = $altTemp

Write-Host "Cleaning go cache..."
go clean -cache

Write-Host "Building server.exe..."
if (Test-Path "$projectRoot\server.exe") { Remove-Item "$projectRoot\server.exe" -Force }
pushd $projectRoot
try {
    go build -o server.exe .
} catch {
    Write-Error "go build failed: $_"
    popd
    exit 1
}
popd

if (Test-Path "$projectRoot\server.exe") {
    Write-Host "Build produced server.exe"
    Get-Item "$projectRoot\server.exe" | Format-List Name,Length,LastWriteTime
    Get-FileHash "$projectRoot\server.exe" -Algorithm SHA256 | Format-List
    Write-Host "Do NOT run the exe if your AV continues to flag it. If it is blocked, use Defender GUI or add exclusion for the project folder."
} else {
    Write-Error "server.exe not found after build"
    exit 2
}
