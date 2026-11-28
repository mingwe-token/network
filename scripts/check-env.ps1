$ErrorActionPreference = "Stop"
go version
go test ./...
Write-Host "MINGWE workspace checks passed."
