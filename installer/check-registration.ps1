# Exercise the real Windows PowerShell command line and Task Scheduler on a
# disposable runner. No elevation, real services, logon execution or HKLM writes.
$ErrorActionPreference = 'Stop'
if ($env:RUNNER_ENVIRONMENT -ne 'github-hosted') {throw 'Hosted runner required'}
$name = 'PrismRGB-CI-' + [guid]::NewGuid().ToString('N')
$key = 'HKCU:\Software\' + $name
$exe = Join-Path $PSHOME 'powershell.exe'
$source = Get-Content -Raw (Join-Path $PSScriptRoot 'service.ps1')
$source = $source.Replace('PrismRGB-OpenRGB-Logon',$name).Replace('HKLM:\SOFTWARE\PrismRGB',$key)
$source = $source.Replace('HKLM:\SYSTEM\CurrentControlSet\Services\OpenRGB',($key + '\MockService'))
$source = $source.Replace("Join-Path ([Environment]::SystemDirectory) 'sc.exe'","'MockService'")
$source = $source.Replace('New-ScheduledTaskSettingsSet -','New-ScheduledTaskSettingsSet -Disable -')
$source = $source.Replace("-UserId 'S-1-5-18' -LogonType ServiceAccount -RunLevel Highest",'-UserId ([Security.Principal.WindowsIdentity]::GetCurrent().Name) -LogonType Interactive -RunLevel Limited')
$launcher = Get-Content -Raw (Join-Path $PSScriptRoot 'launch.ps1')
$launcher = $launcher.Replace('-WindowStyle Hidden -Verb RunAs','-NoNewWindow').Replace('exit $stage','Write-Host $_; exit $stage')
if ($source -match 'HKLM:|S-1-5-18' -or $source.Contains("'sc.exe'") -or $source -notmatch 'SettingsSet -Disable ' -or $launcher -match 'RunAs') {throw 'Isolation check failed'}
$prelude = @'
function MockService { $global:LASTEXITCODE=0 }
function Get-PnpDevice { [pscustomobject]@{InstanceId='USB\VID_048D&PID_5711';Status='OK'} }
'@
try {
    New-Item -Path ($key + '\MockService') -Force | Out-Null
    # Existing key with no previous mode, as after switching back to delayed.
    New-ItemProperty -Path ($key + '\MockService') -Name Start -Value 2 -PropertyType DWord | Out-Null
    New-ItemProperty -Path ($key + '\MockService') -Name DelayedAutoStart -Value 1 -PropertyType DWord | Out-Null
    foreach ($mode in 'guarded','delayed','adaptive','guarded') {
        $script = $launcher.Replace('__MODE__',$mode).Replace('__POLICY__',($prelude + [Environment]::NewLine + $source))
        & $exe -NoProfile -NonInteractive -Command $script
        if ($LASTEXITCODE -ne 0) {throw "Registration failed ($mode) with exit $LASTEXITCODE"}
        if ($mode -eq 'delayed') {
            if ((Get-ItemProperty -Path $key).USBStartup -or (Get-ScheduledTask -TaskPath '\' -TaskName $name -ErrorAction SilentlyContinue)) {throw 'Restore failed'}
            continue
        }
        $task = Get-ScheduledTask -TaskPath '\' -TaskName $name
        $expected = if ($mode -eq 'guarded') {3} else {2}
        if ($task.Settings.Enabled -or (Get-ItemProperty -Path $key).USBStartup -ne $expected) {throw 'Wrong task or registry state'}
        Write-Host "Verified disabled $mode task, $($task.Actions[0].Arguments.Length) characters"
    }
    # Exercise the actual exit code path without touching any service.
    Remove-Item -Path ($key + '\MockService') -Force
    & $exe -NoProfile -NonInteractive -Command $script
    if ($LASTEXITCODE -ne 45) {throw "Expected service stage, got $LASTEXITCODE"}
    $global:LASTEXITCODE=0
} finally {
    Unregister-ScheduledTask -TaskPath '\' -TaskName $name -Confirm:$false -ErrorAction SilentlyContinue
    Remove-Item -Path $key -Recurse -Force -ErrorAction SilentlyContinue
}
