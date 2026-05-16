param(
    [Parameter(Position = 0)]
    [ValidateSet("help", "up", "down", "logs", "test", "integration", "smoke", "build")]
    [string]$Command = "help"
)

$ErrorActionPreference = "Stop"

function Show-Help {
    Write-Host "Available commands:"
    Write-Host "  .\scripts\dev.ps1 up           - start Docker Compose stack"
    Write-Host "  .\scripts\dev.ps1 down         - stop Docker Compose stack"
    Write-Host "  .\scripts\dev.ps1 logs         - show Docker Compose logs"
    Write-Host "  .\scripts\dev.ps1 test         - run Go tests"
    Write-Host "  .\scripts\dev.ps1 integration  - run Postgres integration test (requires TEST_DATABASE_URL)"
    Write-Host "  .\scripts\dev.ps1 smoke        - check /health and /swagger/index.html"
    Write-Host "  .\scripts\dev.ps1 build        - build Go API binary"
}

switch ($Command) {
    "help" {
        Show-Help
    }
    "up" {
        docker compose up --build -d
    }
    "down" {
        docker compose down -v
    }
    "logs" {
        docker compose logs -f
    }
    "test" {
        go test ./...
    }
    "integration" {
        go test ./tests -run TestPostgresConstraintsAndReminderDedup -v
    }
    "smoke" {
        Invoke-WebRequest -UseBasicParsing http://localhost:8080/health | Out-Null
        Invoke-WebRequest -UseBasicParsing http://localhost:8080/swagger/index.html | Out-Null
        Write-Host "Smoke test passed"
    }
    "build" {
        if (-not (Test-Path "bin")) {
            New-Item -ItemType Directory -Path "bin" | Out-Null
        }
        go build -o bin/task-api.exe ./cmd/api
    }
}
