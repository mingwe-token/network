$ErrorActionPreference = "Stop"
$path = ".\main.go"
if (!(Test-Path $path)) { throw "Run from MINGWE Chain repository root; main.go not found." }

$src = Get-Content $path -Raw
$backup = ".\main.go.pre-botkeep"
Copy-Item $path $backup -Force

if ($src -notmatch 'storage\.Open\("data/node\.db"\)') {
    throw 'Expected storage.Open("data/node.db") not found. Backup made; no patch applied.'
}
if ($src -notmatch 'Addr:\s*":8081"') {
    throw 'Expected API Addr ":8081" not found. Backup made; no patch applied.'
}
if ($src -notmatch 'httpServer\s*:=\s*&http\.Server\s*\{') {
    throw 'HTTP server declaration not found. Backup made; no patch applied.'
}

# Insert required standard-library imports if absent.
if ($src -notmatch '"path/filepath"') {
    if ($src -notmatch '(?m)^\s*"os"\s*$') { throw 'Could not locate os import.' }
    $src = [regex]::Replace($src, '(?m)^(\s*"os"\s*)$', '$1' + "`r`n`t`"path/filepath`"", 1)
}
if ($src -notmatch '"strings"') {
    if ($src -notmatch '(?m)^\s*"os"\s*$') { throw 'Could not locate os import for strings.' }
    $src = [regex]::Replace($src, '(?m)^(\s*"os"\s*)$', '$1' + "`r`n`t`"strings`"", 1)
}

$oldDB = 'db, err := storage.Open("data/node.db")'
$newDB = @'
dataDir := os.Getenv("MINGWE_DATA_DIR")
    if strings.TrimSpace(dataDir) == "" {
        dataDir = "data"
    }
    if err := os.MkdirAll(dataDir, 0755); err != nil {
        log.Fatalf("Create data directory: %v", err)
    }
    dbPath := filepath.Join(dataDir, "node.db")
    db, err := storage.Open(dbPath)
'@
if (-not $src.Contains($oldDB)) { throw 'Database open line changed unexpectedly; no patched file written.' }
$src = $src.Replace($oldDB, $newDB.TrimEnd())

$oldServer = 'httpServer := &http.Server{'
$newServer = @'
serverPort := strings.TrimSpace(os.Getenv("SERVER_PORT"))
    if serverPort == "" {
        serverPort = "8081"
    }

    httpServer := &http.Server{
'@
if (-not $src.Contains($oldServer)) { throw 'HTTP server declaration changed unexpectedly; no patched file written.' }
$src = $src.Replace($oldServer, $newServer.TrimEnd())

$src = $src.Replace('Addr:              ":8081",', 'Addr:              "0.0.0.0:" + serverPort,')
$src = $src.Replace('fmt.Println("HTTP API listening on :8081")', 'fmt.Printf("HTTP API listening on 0.0.0.0:%s\n", serverPort)')
$src = $src.Replace('fmt.Println("API: http://localhost:8081/status")', 'fmt.Printf("API port: %s\n", serverPort)')

Set-Content -Path $path -Value $src -Encoding utf8
Write-Host "Patched main.go for hosting port and configurable persistent data path." -ForegroundColor Green
Write-Host "Backup: $backup"
Write-Host "Botkeep config: SERVER_PORT is provided by host; set MINGWE_DATA_DIR to the persistent disk mount."
