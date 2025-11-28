<#
run-env.ps1

Loads variables from a `.env` file in the project root and runs the server.

Usage (PowerShell):
  - Copy `.env.example` to `.env` and edit values as needed.
  - From the project directory run:
      .\run-env.ps1

Behavior:
  - Sets `$env:` variables for the current process based on `.env` (ignores blank lines and `#` comments)
  - If `server.exe` exists, runs it; otherwise runs `go run .` (requires Go installed)
#>

function Load-DotEnvFile {
    param(
        [string]$Path = '.env'
    )
    if (-not (Test-Path $Path)) {
        Write-Host "No $Path file found. Create one from .env.example and run again." -ForegroundColor Yellow
        return
    }

    Get-Content $Path | ForEach-Object {
        $line = $_.Trim()
        if ($line -eq '' -or $line.StartsWith('#')) { return }
        $parts = $line -split '=', 2
        if ($parts.Count -ne 2) { return }
        $name = $parts[0].Trim()
        $value = $parts[1].Trim()
        # Remove surrounding quotes if present
        if ($value.StartsWith('"') -and $value.EndsWith('"')) { $value = $value.Trim('"') }
        if ($value.StartsWith("'") -and $value.EndsWith("'")) { $value = $value.Trim("'") }
        Write-Host "Setting env $name=$value"
        ${env:$name} = $value
    }
}

Push-Location (Split-Path -Parent $MyInvocation.MyCommand.Path)
try {
    Load-DotEnvFile -Path '.env'

    if (Test-Path '.\server.exe') {
        Write-Host "Running server.exe"
        .\server.exe
    } else {
        Write-Host "Running via 'go run .' (requires Go installed)"
        go run .
    }
} finally {
    Pop-Location
}
