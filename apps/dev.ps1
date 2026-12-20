<#
.SYNOPSIS
  Runs docker compose for every app in apps/ that has a docker-compose.yml (new apps are picked up automatically) and for the portal (../portal).
.EXAMPLE
  .\dev.ps1 up              # build and start every app
  .\dev.ps1 up syncer       # only one app
  .\dev.ps1 down            # stop every app (data is kept)
  .\dev.ps1 ps              # status
  .\dev.ps1 logs seller     # follow one app's logs (an app is required)
  .\dev.ps1 build | config  # build images only | validate every compose file
  .\dev.ps1 clean           # stop AND delete volumes (databases + files); asks first
.NOTES
  Ports: portal 8000, seller 8080, ideas 8081, syncer 8082. Needs Docker with the compose plugin.
#>
param(
    [Parameter(Position = 0)][ValidateSet('up', 'down', 'build', 'ps', 'logs', 'config', 'clean', 'help')][string]$Command = 'help',
    [Parameter(Position = 1)][string]$App
)

$ErrorActionPreference = 'Stop'
# every apps/<name>/docker-compose.yml, plus the portal (repo-root portal/), which is not an app
$dirs = @{}
Get-ChildItem -Path $PSScriptRoot -Directory |
    Where-Object { Test-Path (Join-Path $_.FullName 'docker-compose.yml') } |
    ForEach-Object { $dirs[$_.Name] = $_.FullName }
$portal = Join-Path (Split-Path -Parent $PSScriptRoot) 'portal'
if (Test-Path (Join-Path $portal 'docker-compose.yml')) { $dirs['portal'] = $portal }
$apps = @($dirs.Keys | Sort-Object)

if ($Command -eq 'help') { Get-Help $PSCommandPath -Examples; Write-Host "Apps with a compose file: $($apps -join ', ')"; return }

if ($App) {
    if ($apps -notcontains $App) { throw "Unknown app '$App'. Apps: $($apps -join ', ')" }
    $targets = @($App)
} else {
    if ($Command -eq 'logs') { throw "logs needs an app: .\dev.ps1 logs <app>" }
    $targets = $apps
}

if ($Command -eq 'clean') {
    Write-Host "This deletes the databases and stored files of: $($targets -join ', ')"
    if ((Read-Host 'Type yes to continue') -ne 'yes') { Write-Host 'Cancelled.'; return }
}

$failed = @()
foreach ($a in $targets) {
    $file = Join-Path $dirs[$a] 'docker-compose.yml'
    $cargs = @(switch ($Command) {
        'up'     { @('up', '-d', '--build') }
        'down'   { @('down') }
        'build'  { @('build') }
        'ps'     { @('ps') }
        'logs'   { @('logs', '-f', '--tail', '100') }
        'config' { @('config', '-q') }
        'clean'  { @('down', '-v') }
    })
    Write-Host "== $a ($Command)" -ForegroundColor Cyan
    & docker compose -f $file @cargs
    if ($LASTEXITCODE -ne 0) { $failed += $a; Write-Host "!! $a failed" -ForegroundColor Red }
    elseif ($Command -eq 'config') { Write-Host "${a}: compose file OK" }
}
if ($failed.Count) { Write-Host "Failed: $($failed -join ', ')" -ForegroundColor Red; exit 1 }
