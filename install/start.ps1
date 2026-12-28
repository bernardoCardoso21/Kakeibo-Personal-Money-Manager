# Starts Kakeibo on this computer. Run it through start.cmd. Keep in step with start.sh.
$ErrorActionPreference = 'Stop'
Set-Location -LiteralPath (Split-Path -Parent $PSScriptRoot)

function Get-Setting($Name, $Default) {
    $value = [Environment]::GetEnvironmentVariable($Name)
    if ($value) { $value } else { $Default }
}
$Project = Get-Setting 'KAKEIBO_PROJECT' 'kakeibo-home'
$EnvFile = Get-Setting 'KAKEIBO_ENV_FILE' '.env.install'
$Port = Get-Setting 'KAKEIBO_PORT' '8088'
$Keep = 20
$Url = "http://localhost:$Port"

function Stop-WithMessage($Message) {
    Write-Host ''
    Write-Host $Message -ForegroundColor Yellow
    exit 1
}
function Invoke-Compose { & docker compose -p $Project -f docker-compose.install.yml @args }
# Through cmd: PowerShell 5.1 turns redirected error output into a terminating error.
function Test-Docker($Arguments) {
    & cmd.exe /d /c "docker $Arguments >nul 2>&1"
    $LASTEXITCODE -eq 0
}
function Test-Data { Test-Docker "volume inspect ${Project}_pgdata" }
function New-Secret {
    $bytes = New-Object byte[] 32
    $rng = [Security.Cryptography.RandomNumberGenerator]::Create()
    $rng.GetBytes($bytes)
    $rng.Dispose()
    -join ($bytes | ForEach-Object { $_.ToString('x2') })
}
# No looser than the sign-in form: the account is created once, so an email it refuses locks the user out.
function Get-EmailError($Email) {
    if ($Email -cnotmatch '^[A-Za-z0-9_+-]+(\.[A-Za-z0-9_+-]+)*@([A-Za-z0-9][A-Za-z0-9-]*\.)+[A-Za-z]{2,}\z') {
        'Please use an email like ana@example.com, without accents or spaces.'
    }
}
function Get-PasswordError($Password) {
    if (-not $Password) { "The password can't be empty." }
    elseif ($Password -match "['\\\x00-\x1f\x7f]") { "The password can't contain ' or \. Please choose another one." }
}
function Read-Hidden($Prompt) {
    $secure = Read-Host $Prompt -AsSecureString
    (New-Object Net.NetworkCredential('', $secure)).Password
}

function Initialize-Settings {
    $email = $env:KAKEIBO_EMAIL
    $password = $env:KAKEIBO_PASSWORD
    if ($email -or $password) {
        $problem = Get-EmailError $email
        if (-not $problem) { $problem = Get-PasswordError $password }
        if ($problem) { Stop-WithMessage $problem }
    }
    else {
        Write-Host 'Welcome to Kakeibo! Choose the email and password you will sign in with.'
        Write-Host 'They stay on this computer.'
        while ($true) {
            $email = Read-Host 'Email'
            $problem = Get-EmailError $email
            if (-not $problem) { break }
            Write-Host $problem
        }
        while ($true) {
            $password = Read-Hidden 'Password'
            $problem = Get-PasswordError $password
            if ($problem) { Write-Host $problem; continue }
            if ((Read-Hidden 'Same password again') -ceq $password) { break }
            Write-Host 'The two passwords are different. Please try again.'
        }
    }
    # Compose reads single-quoted values literally, so $ and # in a password are safe.
    $text = "OWNER_EMAIL='$email'`nOWNER_PASSWORD='$password'`nJWT_SECRET='$(New-Secret)'`nJOB_SECRET='$(New-Secret)'`n"
    $path = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($EnvFile)
    [IO.File]::WriteAllText($path, $text, (New-Object Text.UTF8Encoding($false)))
}

function Backup-Data {
    $file = "backups/$Project-$(Get-Date -Format 'yyyyMMdd-HHmmss').dump"
    Write-Host 'Backing up your data...'
    New-Item -ItemType Directory -Force backups | Out-Null
    Invoke-Compose up -d --wait postgres
    if ($LASTEXITCODE -eq 0) { Invoke-Compose exec -T postgres pg_dump -U kakeibo -d kakeibo -Fc -f /tmp/kakeibo.dump }
    if ($LASTEXITCODE -eq 0) { Invoke-Compose cp postgres:/tmp/kakeibo.dump $file }
    if ($LASTEXITCODE -ne 0 -or -not (Test-Path -LiteralPath $file) -or (Get-Item -LiteralPath $file).Length -eq 0) {
        Stop-WithMessage 'The backup failed, so Kakeibo was not started. Your data has not been changed.'
    }
    Get-ChildItem backups -Filter "$Project-*.dump" | Sort-Object Name -Descending |
        Select-Object -Skip $Keep | Remove-Item -Force
}

if (-not (Get-Command docker -ErrorAction SilentlyContinue)) {
    Stop-WithMessage 'Docker Desktop is not installed. Get it from https://www.docker.com/products/docker-desktop/ and run this again.'
}
if (-not (Test-Docker 'info')) {
    Stop-WithMessage 'Docker is not running. Open Docker Desktop, wait until it says it is running, and run this again.'
}

if (-not (Test-Path -LiteralPath $EnvFile)) {
    if (Test-Data) {
        Stop-WithMessage "This computer already has Kakeibo data, but the settings file $EnvFile is missing from this folder.`nCopy $EnvFile from your previous Kakeibo folder into this one and run this again.`nIf you no longer have it, docs/install.md explains how to make a new one."
    }
    Initialize-Settings
}
if (Test-Data) { Backup-Data }

Write-Host 'Starting Kakeibo. The first time, this can take several minutes...'
Invoke-Compose up -d --build --wait
if ($LASTEXITCODE -ne 0) {
    Stop-WithMessage "Kakeibo could not start.`nIf the message above mentions a port, another program is using port $Port. Close it and run this again.`nFor details: docker compose -p $Project -f docker-compose.install.yml logs"
}

$owner = (Select-String -LiteralPath $EnvFile -Pattern "^OWNER_EMAIL='(.*)'").Matches[0].Groups[1].Value
Write-Host ''
Write-Host "Kakeibo is running at $Url" -ForegroundColor Green
Write-Host "Sign in with $owner"
if ($env:KAKEIBO_NO_BROWSER -ne '1') { Start-Process $Url }
exit 0
