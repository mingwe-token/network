# MINGWE Chain full verification runner
# Run from repository root. Does not reset or write the main node database.

$ErrorActionPreference = "Stop"
$ProgressPreference = "SilentlyContinue"

function Invoke-GoCheck {
    param(
        [Parameter(Mandatory=$true)][string]$Label,
        [Parameter(Mandatory=$true)][string[]]$GoArgs
    )
    Write-Host "`n===== $Label =====" -ForegroundColor Cyan
    & go @GoArgs
    $code = $LASTEXITCODE
    if ($code -ne 0) {
        throw "$Label FAILED (Go exit code $code)"
    }
    Write-Host "PASS: $Label" -ForegroundColor Green
}

if (!(Test-Path ".\go.mod") -or !(Test-Path ".\main.go")) {
    throw "Run this script from the MINGWE Chain repository root."
}

Invoke-GoCheck -Label "TEST ALL PACKAGES" -GoArgs @("test", "./...")
Invoke-GoCheck -Label "GO VET ALL PACKAGES" -GoArgs @("vet", "./...")

$tempDir = Join-Path $env:TEMP ("mingwe-check-" + [guid]::NewGuid().ToString("N"))
$nodeExe = Join-Path $tempDir "mingwe-node.exe"
$walletExe = Join-Path $tempDir "mingwe-wallet.exe"

try {
    New-Item -ItemType Directory -Path $tempDir -Force | Out-Null

    Write-Host "`n===== BUILD NODE =====" -ForegroundColor Cyan
    & go build -o $nodeExe .
    $code = $LASTEXITCODE
    if ($code -ne 0) { throw "Node build FAILED (exit code $code)" }
    Write-Host "PASS: NODE BUILD" -ForegroundColor Green

    Write-Host "`n===== BUILD WALLET =====" -ForegroundColor Cyan
    & go build -o $walletExe ./cmd/mingwe-wallet
    $code = $LASTEXITCODE
    if ($code -ne 0) { throw "Wallet build FAILED (exit code $code)" }
    Write-Host "PASS: WALLET BUILD" -ForegroundColor Green

    Write-Host "`n===== API SMOKE TEST =====" -ForegroundColor Cyan
    $listener = Get-NetTCPConnection -LocalPort 8081 -State Listen -ErrorAction SilentlyContinue
    if (-not $listener) {
        Write-Host "SKIP API: no node is listening on 127.0.0.1:8081." -ForegroundColor Yellow
        Write-Host "Start the node in its own terminal, then rerun this script for API checks."
    } else {
        foreach ($endpoint in @(
            "/status",
            "/mempool",
            "/account?address=mingwe1devwallet"
        )) {
            $response = Invoke-RestMethod -Uri ("http://127.0.0.1:8081" + $endpoint) -TimeoutSec 8
            Write-Host "PASS: GET $endpoint" -ForegroundColor Green
        }
    }

    Write-Host "`n===== ALL RUNNABLE CHECKS PASSED =====" -ForegroundColor Green
    Write-Host "Test, vet, node build, wallet build, and available API checks completed."
    Write-Host "No genesis reset and no changes to data/node.db."
}
finally {
    if (Test-Path $tempDir) {
        Remove-Item $tempDir -Recurse -Force -ErrorAction SilentlyContinue
    }
}
