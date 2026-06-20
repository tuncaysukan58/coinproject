# CryptoRadar Docker baslatma (Windows)
$ErrorActionPreference = "Stop"
Set-Location $PSScriptRoot

# Yerel servisler port cakismasi yapar (3001, 8000, 11434)
$ports = @(3001, 8000, 11434)
foreach ($p in $ports) {
    $used = Get-NetTCPConnection -LocalPort $p -ErrorAction SilentlyContinue
    if ($used) {
        Write-Host "[!] Port $p kullanimda. Yerel bot/monitor/panel/ollama kapat veya docker portlarini degistir." -ForegroundColor Yellow
    }
}

if (-not (Test-Path ".env")) {
    Copy-Item ".env.docker.example" ".env"
    Write-Host "[!] .env olusturuldu. TELEGRAM_BOT_TOKEN ve TELEGRAM_CHAT_ID doldurun." -ForegroundColor Yellow
    notepad .env
    exit 0
}

Write-Host "[*] Docker servisleri baslatiliyor (ilk sefer Ollama indirimi uzun surebilir)..." -ForegroundColor Cyan
docker compose up -d --build

Write-Host ""
Write-Host "Servis durumu:" -ForegroundColor Green
docker compose ps

Write-Host ""
Write-Host "Panel:  http://localhost:8000/admin" -ForegroundColor Green
Write-Host "Giris:  admin@cryptoradar.local / password"
Write-Host ""
Write-Host "Model indirimi: docker compose logs -f ollama-init" -ForegroundColor Gray
Write-Host "Monitor log:    docker compose logs -f monitor" -ForegroundColor Gray
