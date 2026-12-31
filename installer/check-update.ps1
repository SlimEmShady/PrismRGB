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

$initialProfile = (Get-FileHash "$dir\config.json").Hash
$first = Invoke-PrismSetup
if ($first.Version -like '*-beta.*' -and (Get-FileHash "$dir\config.pre-v2.1.json").Hash -ne $initialProfile) {
    throw 'Preview installer did not preserve the initial configuration'
}
if (!(Test-Path "$dir\last-login.txt")) { throw "Silent install should start the background agent" }
Remove-Item "$dir\last-login.txt"
if (Get-Process -Name PrismRGB-UI -ErrorAction SilentlyContinue) { throw 'Unexpected UI on silent install' }
# Measure the installed background process alone with the UI closed.
$process = Get-Process -Id ([int]($first.Instance.Split('-')[0]))
$startCpu = $process.TotalProcessorTime
$timer = [Diagnostics.Stopwatch]::StartNew()
Start-Sleep -Seconds 8
$process.Refresh()
$cpu = ($process.TotalProcessorTime - $startCpu).TotalSeconds * 100 / ($timer.Elapsed.TotalSeconds * [Environment]::ProcessorCount)
$memory = $process.WorkingSet64 / 1MB
$summary = 'Background agent on Windows, no hardware or UI. CPU {0:N3}% of machine, working set {1:N1} MiB' -f $cpu,$memory
Write-Host $summary
if ($env:GITHUB_STEP_SUMMARY) { Add-Content -Path $env:GITHUB_STEP_SUMMARY -Value $summary }
$second = Invoke-PrismSetup
if ($second.Version -like '*-beta.*' -and (Get-FileHash "$dir\config.pre-v2.1.json").Hash -ne $initialProfile) {
    throw 'Preview reinstall replaced the initial backup'
}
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
# The hidden window receives display notifications independently of WebView.
# Target only this test agent, never the physical display or hardware.
Add-Type -TypeDefinition @'
using System;
using System.Runtime.InteropServices;
public static class PrismIdleTest {
    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    public static extern IntPtr FindWindow(string cls, string title);
    [DllImport("user32.dll")]
    public static extern uint GetWindowThreadProcessId(IntPtr window, out uint pid);
    [StructLayout(LayoutKind.Sequential)]
    struct Setting {
        public Guid Id;
        public uint Size, Status;
    }
    [DllImport("user32.dll", CharSet = CharSet.Unicode)]
    static extern IntPtr SendMessageTimeout(IntPtr window, uint message, IntPtr w,
        ref Setting l, uint flags, uint timeout, out UIntPtr result);
    public static bool Display(IntPtr window, uint status) {
        var setting = new Setting {
            Id = new Guid("2b84c20e-ad23-4ddf-93db-05ffbd7efca5"), Size = 4, Status = status
        };
        UIntPtr result;
        return SendMessageTimeout(window, 0x218, (IntPtr)0x8013, ref setting, 2, 3000, out result) != IntPtr.Zero;
    }
}
'@
function Get-PrismState {
    Invoke-RestMethod -Uri 'http://127.0.0.1:17841/api/state' -Method Post -Headers @{'X-Prism'='1'} -TimeoutSec 2
}
$agent = Get-Process -Id ([int]($second.Instance.Split('-')[0]))
if ($agent.Path -ne "$dir\PrismRGB.exe" -or $ui.Path -ne "$dir\PrismRGB-UI.exe") {throw 'Unexpected test processes'}
$h = [PrismIdleTest]::FindWindow('PrismRGB',$null)
[uint32]$owner = 0
[void][PrismIdleTest]::GetWindowThreadProcessId($h,[ref]$owner)
if ($owner -ne $agent.Id) {throw 'Agent message window unavailable'}
$log = Join-Path $dir 'session.log'
$before = @(Select-String -Path $log -SimpleMatch 'display-change').Count
foreach ($status in 0,1,0,1,0,1) {
    if (![PrismIdleTest]::Display($h,$status)) {throw 'Display notification failed'}
}
Start-Sleep -Seconds 4
$awake = Get-PrismState
if ($awake.Usage.WorkingSet -le 0 -or $awake.Usage.CPU -lt 0) {throw 'Agent diagnostics missing'}
if ($awake.Instance -ne $second.Instance -or $awake.Locked -ne $second.Locked -or @(Select-String -Path $log -SimpleMatch 'display-change').Count -lt ($before + 6)) {
    throw 'Display notifications changed the session or stopped the agent'
}
Write-Host 'OK - display notifications handled by the same agent'
# Force an abnormal exit of our own isolated test agent. The existing UI
# must restore exactly one agent, with no second window or new logon.
$agent.Kill()
if (!$agent.WaitForExit(5000)) {throw 'Test agent did not exit'}
$restored = $null
for ($i=0; $i -lt 50; $i++) {
    try { $restored = Get-PrismState; break } catch { Start-Sleep -Milliseconds 250 }
}
if (!$restored.Instance -or $restored.Instance -eq $second.Instance -or $restored.Config.Profiles[0].Name -ne 'Before update' -or (Test-Path "$dir\last-login.txt")) {
    throw 'Agent was not recovered with the saved profile'
}
Start-Sleep -Seconds 2
if ($ui.HasExited -or @(Get-Process -Name PrismRGB-UI).Count -ne 1 -or (Get-PrismState).Instance -ne $restored.Instance) {throw 'Desktop duplicated or recovery loop'}
if (!(Select-String -Path $log -SimpleMatch 'agent-exit code=') -or !(Select-String -Path $log -SimpleMatch 'agent-recovered')) {throw 'Missing exit diagnostics'}
Write-Host 'OK - desktop recovered its agent after unexpected termination'
Invoke-RestMethod -Uri 'http://127.0.0.1:17841/api/quit' -Method Post -Headers @{'X-Prism'='1'}
if (!$ui.WaitForExit(8000)) {throw 'Quit left a detached desktop'}
Start-Sleep -Seconds 2
if (Get-Process -Name PrismRGB,PrismRGB-UI -ErrorAction SilentlyContinue) {throw 'Unexpected restart after Quit'}
Write-Host 'OK - explicit Quit respected'
