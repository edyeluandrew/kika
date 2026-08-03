# Kika task runner for PowerShell.
# Your shell's `make` function resolves this file, so you can run:
#   make help
#   make db-up
#   make api-run
#   make web-dev

param(
    [Parameter(Position = 0)]
    [string]$Target = "help",

    [Parameter(ValueFromRemainingArguments = $true)]
    [string[]]$Rest
)

$ErrorActionPreference = "Stop"

$Root = $PSScriptRoot
$ApiDir = Join-Path $Root "services\api"
$WebDir = Join-Path $Root "apps\web"
$ComposeFile = Join-Path $Root "infrastructure\compose.yaml"
$Migrations = Join-Path $ApiDir "db\migrations"
$DefaultDatabaseUrl = "postgres://kika:kika@localhost:5433/kika?sslmode=disable"

function Import-DotEnv {
    param([string]$Path)

    if (-not (Test-Path $Path)) {
        return
    }

    Get-Content $Path | ForEach-Object {
        $line = $_.Trim()
        if (-not $line -or $line.StartsWith("#")) {
            return
        }

        $parts = $line -split "=", 2
        if ($parts.Count -ne 2) {
            return
        }

        $name = $parts[0].Trim()
        $value = $parts[1].Trim().Trim("'").Trim('"')
        Set-Item -Path "Env:$name" -Value $value
    }
}

function Ensure-Command {
    param(
        [string]$Name,
        [string]$InstallHint
    )

    if (-not (Get-Command $Name -ErrorAction SilentlyContinue)) {
        throw "$Name is required. $InstallHint"
    }
}

function Get-DatabaseUrl {
    if ($env:DATABASE_URL -and $env:DATABASE_URL.Trim()) {
        return $env:DATABASE_URL.Trim()
    }
    return $DefaultDatabaseUrl
}

function Show-Help {
    @"
Kika development commands

Daily local workflow (no Docker required for the apps):
  make setup             Copy env examples and install web deps
  make web-dev           Start Next.js (http://localhost:3100)
  make api-run           Start Go API (http://localhost:8080)
  make health            Check /health and /ready

Frontend:
  make web-install       Install frontend dependencies
  make web-build         Build frontend for production
  make web-lint          Lint frontend
  make web-typecheck     Typecheck frontend
  make web-test          Run frontend tests

API:
  make api-deps          Download Go module dependencies
  make api-test          Run Go tests
  make api-lint          Lint Go code with go vet
  make api-build         Build API binary
  make worker-run        Run worker bootstrap entrypoint

Optional database / Docker (only if you need local Postgres):
  make db-up             Start local PostgreSQL via Docker Compose
  make db-down           Stop local PostgreSQL
  make db-migrate        Apply SQL migrations
  make db-migrate-down   Rollback last migration
  make sqlc              Generate sqlc code
  make compose-up        Start full local compose stack
  make compose-down      Stop compose stack
  make docker-api-build  Build API Docker image

Other:
  make help              Show this help
  make ci                Run CI checks locally
"@ | Write-Host
}

function Invoke-Setup {
    $apiEnv = Join-Path $ApiDir ".env"
    $apiExample = Join-Path $ApiDir ".env.example"
    $webEnv = Join-Path $WebDir ".env.local"
    $webExample = Join-Path $WebDir ".env.example"

    if (-not (Test-Path $apiEnv) -and (Test-Path $apiExample)) {
        Copy-Item $apiExample $apiEnv
        Write-Host "Created services/api/.env"
    }

    if (-not (Test-Path $webEnv) -and (Test-Path $webExample)) {
        Copy-Item $webExample $webEnv
        Write-Host "Created apps/web/.env.local"
    }

    Invoke-WebInstall
}

function Invoke-WebInstall {
    Push-Location $WebDir
    try { npm install } finally { Pop-Location }
}

function Invoke-WebDev {
    Push-Location $WebDir
    try { npm run dev } finally { Pop-Location }
}

function Invoke-WebBuild {
    Push-Location $WebDir
    try { npm run build } finally { Pop-Location }
}

function Invoke-WebLint {
    Push-Location $WebDir
    try { npm run lint } finally { Pop-Location }
}

function Invoke-WebTypecheck {
    Push-Location $WebDir
    try { npx tsc --noEmit } finally { Pop-Location }
}

function Invoke-WebTest {
    Push-Location $WebDir
    try { npm run test } finally { Pop-Location }
}

function Invoke-ApiDeps {
    Push-Location $ApiDir
    try { go mod tidy } finally { Pop-Location }
}

function Invoke-ApiRun {
    Import-DotEnv (Join-Path $ApiDir ".env")
    if (-not $env:DATABASE_URL) {
        $env:DATABASE_URL = $DefaultDatabaseUrl
    }
    if (-not $env:HTTP_ADDR) { $env:HTTP_ADDR = ":8080" }
    if (-not $env:APP_ENV) { $env:APP_ENV = "development" }
    if (-not $env:LOG_LEVEL) { $env:LOG_LEVEL = "info" }
    if (-not $env:CORS_ALLOWED_ORIGINS) { $env:CORS_ALLOWED_ORIGINS = "http://localhost:3100" }
    if (-not $env:JWT_SECRET) { $env:JWT_SECRET = "dev-only-kika-secret-change-me-32chars" }

    Push-Location $ApiDir
    try { go run ./cmd/api } finally { Pop-Location }
}

function Invoke-ApiTest {
    Push-Location $ApiDir
    try { go test ./... } finally { Pop-Location }
}

function Invoke-ApiLint {
    Push-Location $ApiDir
    try { go vet ./... } finally { Pop-Location }
}

function Invoke-ApiBuild {
    $binDir = Join-Path $Root "bin"
    New-Item -ItemType Directory -Force -Path $binDir | Out-Null
    Push-Location $ApiDir
    try { go build -o (Join-Path $binDir "kika-api.exe") ./cmd/api } finally { Pop-Location }
}

function Invoke-WorkerRun {
    Import-DotEnv (Join-Path $ApiDir ".env")
    if (-not $env:DATABASE_URL) {
        $env:DATABASE_URL = $DefaultDatabaseUrl
    }

    Push-Location $ApiDir
    try { go run ./cmd/worker } finally { Pop-Location }
}

function Invoke-DbUp {
    docker compose -f $ComposeFile up -d postgres
}

function Invoke-DbDown {
    docker compose -f $ComposeFile stop postgres
}

function Invoke-DbMigrate {
    Ensure-Command -Name "migrate" -InstallHint "Install with: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    Import-DotEnv (Join-Path $ApiDir ".env")
    $databaseUrl = Get-DatabaseUrl
    Push-Location $Root
    try { & migrate -path "./services/api/db/migrations" -database $databaseUrl up } finally { Pop-Location }
}

function Invoke-DbMigrateDown {
    Ensure-Command -Name "migrate" -InstallHint "Install with: go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    $databaseUrl = Get-DatabaseUrl
    Push-Location $Root
    try { & migrate -path "./services/api/db/migrations" -database $databaseUrl down 1 } finally { Pop-Location }
}

function Invoke-Sqlc {
    Ensure-Command -Name "sqlc" -InstallHint "Install with: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest"
    Push-Location (Join-Path $ApiDir "db")
    try { sqlc generate } finally { Pop-Location }
}

function Invoke-ComposeUp {
    docker compose -f $ComposeFile up -d --build
}

function Invoke-ComposeDown {
    docker compose -f $ComposeFile down
}

function Invoke-DockerApiBuild {
    $dockerfile = Join-Path $Root "infrastructure\docker\api.Dockerfile"
    docker build -f $dockerfile -t kika-api:local $ApiDir
}

function Invoke-Health {
    curl.exe -s http://localhost:8080/health
    Write-Host ""
    curl.exe -s http://localhost:8080/ready
    Write-Host ""
}

function Invoke-Ci {
    Invoke-ApiDeps
    Invoke-ApiLint
    Invoke-ApiTest
    Invoke-WebInstall
    Invoke-WebLint
    Invoke-WebTypecheck
    Invoke-WebTest
    Invoke-WebBuild
}

$targets = @{
    "help"              = { Show-Help }
    "setup"             = { Invoke-Setup }
    "web-install"       = { Invoke-WebInstall }
    "web-dev"           = { Invoke-WebDev }
    "web-build"         = { Invoke-WebBuild }
    "web-lint"          = { Invoke-WebLint }
    "web-typecheck"     = { Invoke-WebTypecheck }
    "web-test"          = { Invoke-WebTest }
    "api-deps"          = { Invoke-ApiDeps }
    "api-run"           = { Invoke-ApiRun }
    "api-test"          = { Invoke-ApiTest }
    "api-lint"          = { Invoke-ApiLint }
    "api-build"         = { Invoke-ApiBuild }
    "worker-run"        = { Invoke-WorkerRun }
    "db-up"             = { Invoke-DbUp }
    "db-down"           = { Invoke-DbDown }
    "db-migrate"        = { Invoke-DbMigrate }
    "db-migrate-down"   = { Invoke-DbMigrateDown }
    "sqlc"              = { Invoke-Sqlc }
    "compose-up"        = { Invoke-ComposeUp }
    "compose-down"      = { Invoke-ComposeDown }
    "docker-api-build"  = { Invoke-DockerApiBuild }
    "health"            = { Invoke-Health }
    "ci"                = { Invoke-Ci }
}

if (-not $targets.ContainsKey($Target)) {
    Write-Error "Unknown target '$Target'. Run: make help"
    exit 1
}

& $targets[$Target]
