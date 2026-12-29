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
if ($source -match 'HKLM:|sc\.exe\x27\)|S-1-5-18' -or $source -notmatch 'SettingsSet -Disable ') {throw 'Isolation check failed'}
$prelude = @'
function MockService { $global:LASTEXITCODE=0 }
function Get-PnpDevice { [pscustomobject]@{InstanceId='USB\VID_048D&PID_5711';Status='OK'} }
'@
try {
    New-Item -Path ($key + '\MockService') -Force | Out-Null
    New-ItemProperty -Path $key -Name PreviousStart -Value 'delayed-auto' -PropertyType String | Out-Null
    New-ItemProperty -Path ($key + '\MockService') -Name Start -Value 2 -PropertyType DWord | Out-Null
    New-ItemProperty -Path ($key + '\MockService') -Name DelayedAutoStart -Value 1 -PropertyType DWord | Out-Null
    foreach ($mode in 'adaptive','guarded') {
        $body = $prelude + [Environment]::NewLine + '$policy=' + [char]39 + $mode + [char]39 + [Environment]::NewLine + $source
        $arg = '-NoProfile -NonInteractive -Command '+[char]34+$body.Replace([string][char]34,([string][char]92+[char]34))+[char]34
        $proc = Start-Process -FilePath $exe -ArgumentList $arg -NoNewWindow -Wait -PassThru
        if ($proc.ExitCode -ne 0) {throw "Registration failed ($mode) with exit $($proc.ExitCode)"}
        $task = Get-ScheduledTask -TaskPath '\' -TaskName $name
        $expected = if ($mode -eq 'guarded') {3} else {2}
        if ($task.Settings.Enabled -or (Get-ItemPropertyValue $key USBStartup) -ne $expected) {throw 'Wrong task or registry state'}
        Write-Host "Verified disabled $mode task, $($task.Actions[0].Arguments.Length) characters"
    }
} finally {
    Unregister-ScheduledTask -TaskPath '\' -TaskName $name -Confirm:$false -ErrorAction SilentlyContinue
    Remove-Item -Path $key -Recurse -Force -ErrorAction SilentlyContinue
}
