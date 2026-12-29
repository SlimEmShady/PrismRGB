# Exercise the packaged installer only on disposable Windows runners.
param([Parameter(Mandatory)][string]$Setup)
$ErrorActionPreference = 'Stop'
$dir = Join-Path $env:LOCALAPPDATA 'Programs\PrismRGB'
$rgb = Join-Path $env:LOCALAPPDATA 'Programs\OpenRGB'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted' -or (Test-Path $dir) -or (Test-Path $rgb)) {
    throw 'A clean GitHub-hosted Windows runner is required'
}

# Avoid WinGet and hardware access. External mode never launches the placeholder.
New-Item -ItemType Directory -Path $dir, $rgb -Force | Out-Null
New-Item -ItemType File -Path "$rgb\OpenRGB.exe" | Out-Null
'{"OpenRGBMode":"external","NoUpdates":true,"FPS":24,"Profiles":[{"Name":"Before update","Palette":["#123456"]}],"Maps":{}}' |
    Set-Content "$dir\config.json" -Encoding utf8NoBOM

function Invoke-PrismSetup {
    $process = Start-Process -FilePath $Setup -ArgumentList '/S' -PassThru
    if (!$process.WaitForExit(60000) -or $process.ExitCode -ne 0) {
        throw "Setup failed or timed out ($($process.ExitCode))"
    }
    for ($i = 0; $i -lt 40; $i++) {
        try {
            return Invoke-RestMethod -Uri 'http://127.0.0.1:17841/api/state' -Method Post -Headers @{'X-Prism'='1'} -TimeoutSec 1
        } catch { Start-Sleep -Milliseconds 250 }
    }
    throw 'Agent did not start'
}

$first = Invoke-PrismSetup
if (!(Test-Path "$dir\last-login.txt")) { throw "Silent install should start the background agent" }
Remove-Item "$dir\last-login.txt"
if (Get-Process -Name PrismRGB-UI -ErrorAction SilentlyContinue) { throw 'Unexpected UI on silent install' }
$second = Invoke-PrismSetup
if (Test-Path "$dir\last-login.txt") { throw "Update incorrectly recorded a Windows login" }
if (!$second.Instance -or $first.Instance -eq $second.Instance -or $second.Config.Profiles[0].Name -ne 'Before update') {
    throw 'Expected a new agent with the original profile'
}
for ($i = 0; $i -lt 60; $i++) {
    $ui = Get-Process -Name PrismRGB-UI -ErrorAction SilentlyContinue
    if ($ui.MainWindowHandle -and $ui.MainWindowTitle -eq 'PrismRGB') { break }
    Start-Sleep -Milliseconds 250
}
if (!$ui.MainWindowHandle -or $ui.MainWindowTitle -ne 'PrismRGB') { throw 'Update did not reopen the desktop window' }
Invoke-RestMethod -Uri 'http://127.0.0.1:17841/api/quit' -Method Post -Headers @{'X-Prism'='1'}
