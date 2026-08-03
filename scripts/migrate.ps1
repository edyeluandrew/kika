param(
    [Parameter(Position = 0)]
    [string]$Command = "up"
)

$ErrorActionPreference = "Stop"
$Root = Split-Path -Parent $PSScriptRoot
$Migrations = Join-Path $Root "services\api\db\migrations"
$DatabaseUrl = if ($env:DATABASE_URL) { $env:DATABASE_URL } else { "postgres://kika:kika@localhost:5433/kika?sslmode=disable" }

if (-not (Get-Command migrate -ErrorAction SilentlyContinue)) {
    Write-Error "golang-migrate is required. Install with: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
}

& migrate -path $Migrations -database $DatabaseUrl $Command
