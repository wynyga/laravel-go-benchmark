# Builds the app and runs it as the benchmark target, separate from the dashboard.
# Process environment variables take precedence over .env, so the same code
# serves on another port against its own database.
$ErrorActionPreference = 'Stop'
Set-Location (Split-Path $PSScriptRoot -Parent)

$settings = @{}
Get-Content .env | Where-Object { $_ -match '^\s*(BENCH_TARGET_[A-Z_]+)=(.*)$' } | ForEach-Object {
    $settings[$Matches[1]] = $Matches[2].Trim('"')
}
if (-not $settings['BENCH_TARGET_URL'] -or -not $settings['BENCH_TARGET_DATABASE_URL']) {
    throw 'Set BENCH_TARGET_URL and BENCH_TARGET_DATABASE_URL in .env first.'
}

New-Item -ItemType Directory -Force storage/bench | Out-Null
go build -o storage/bench/target.exe .
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

$env:SERVER_PORT = ([uri]$settings['BENCH_TARGET_URL']).Port
$env:DATABASE_URL = $settings['BENCH_TARGET_DATABASE_URL']
$env:APP_DEBUG = 'false'
$env:LOG_LEVEL = 'warn'
$env:QUEUE_CONNECTION = 'database'

& ./storage/bench/target.exe migrate --force
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }

& ./storage/bench/target.exe
