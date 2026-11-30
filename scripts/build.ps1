param(
    [string]$Version = "v0.1.0"
)

$ErrorActionPreference = "Stop"
$env:GOOS = "windows"
$env:GOARCH = "amd64"
go build -ldflags="-s -w -X github.com/pchaher03/contest-guard/internal/cli.Version=$Version" -o contest-guard.exe ./cmd/contest-guard
Write-Host "Built contest-guard.exe ($Version) successfully."