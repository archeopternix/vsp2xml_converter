[CmdletBinding()]
param(
    [Parameter(Position = 0)]
    [ValidateNotNullOrEmpty()]
    [string]$Destination
)

$ErrorActionPreference = 'Stop'

if (-not $PSBoundParameters.ContainsKey('Destination')) {
    $Destination = Join-Path $PSScriptRoot 'bin'
}

Get-Command go -ErrorAction Stop | Out-Null
$destinationPath = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($Destination)
New-Item -ItemType Directory -Path $destinationPath -Force | Out-Null
$executable = Join-Path $destinationPath 'vsp2xml.exe'

Push-Location $PSScriptRoot
try {
    go build -trimpath -ldflags '-s -w' -o $executable ./cmd/vsp2xml
    if ($LASTEXITCODE -ne 0) {
        throw "Deployment failed: go build exited with code $LASTEXITCODE."
    }
} finally {
    Pop-Location
}

Write-Host "Deployed to $executable"
