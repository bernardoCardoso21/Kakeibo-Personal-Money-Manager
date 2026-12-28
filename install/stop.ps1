# Stops Kakeibo and keeps your data. Run it through stop.cmd. Keep in step with stop.sh.
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)
$project = if ($env:KAKEIBO_PROJECT) { $env:KAKEIBO_PROJECT } else { 'kakeibo-home' }
$envFile = if ($env:KAKEIBO_ENV_FILE) { $env:KAKEIBO_ENV_FILE } else { '.env.install' }

if (-not (Test-Path -LiteralPath $envFile)) {
    Write-Host 'Kakeibo has not been started from this folder, so there is nothing to stop.'
    exit 0
}
& docker compose -p $project -f docker-compose.install.yml stop
if ($LASTEXITCODE -ne 0) {
    Write-Host 'Kakeibo could not be stopped. Check that Docker Desktop is running.' -ForegroundColor Yellow
    exit 1
}
Write-Host 'Kakeibo has stopped. Your data is kept.'
exit 0
