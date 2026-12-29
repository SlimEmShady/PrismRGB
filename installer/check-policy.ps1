if ($env:RUNNER_ENVIRONMENT -eq 'github-hosted') { & (Join-Path $PSScriptRoot 'check-registration.ps1') }
# Mock Task Scheduler, registry, devices and service operations. No elevated access.
$ErrorActionPreference = 'Stop'
$script:task = $null
$script:values = @{}
$script:start = 2
$script:delayed = 1
$script:bad = $false
$script:command = $null
function Get-ScheduledTask { $script:task }
function Get-ItemProperty {
  param($Path)
  if ($Path -eq 'HKLM:\SOFTWARE\PrismRGB') {return $script:values}
  @{Start=$script:start;DelayedAutoStart=$script:delayed}
}
function New-Item {}
function New-ItemProperty { param($Name,$Value) $script:values[$Name]=$Value }
function Remove-ItemProperty { param($Name) foreach ($n in $Name) {$script:values.Remove($n)} }
function New-ScheduledTaskTrigger { [pscustomobject]@{Delay=''} }
function New-ScheduledTaskPrincipal {}
function New-ScheduledTaskSettingsSet {}
function New-ScheduledTaskAction {param($Execute,$Argument) @{Execute=$Execute;Arguments=$Argument}}
function Register-ScheduledTask {param($Description,$Trigger,$Action)
  $script:task=[pscustomobject]@{Description=$Description;Triggers=@($Trigger);Actions=@($Action)}
  if ($script:bad) {$script:task.Triggers[0].Delay='PT0S'}
}
function Unregister-ScheduledTask { $script:task=$null }
function Test-Path { $true }
function MockService {
  if ($args[0] -eq 'start' -and $args[1] -eq 'OpenRGB') {
    if ($values.BoardBoot -notlike '*,waiting') {throw 'missing gate before start'}
    if ($script:scenario -eq 'race') {$global:LASTEXITCODE=1056; return}
    $script:starts++
    $script:status='Running'
    $global:LASTEXITCODE=0
    return
  }
  $script:command=$args[3]
  if($args[0] -ne 'config' -or $args[1] -ne 'OpenRGB' -or $args[2] -ne 'start='){throw 'unexpected command'}
  if ($script:command -eq 'demand') {$script:start=3} else {$script:start=2}
  $script:delayed=[int]($script:command -eq 'delayed-auto')
  $global:LASTEXITCODE=0
}
function Get-Service { @{Status=$script:status} }
function Get-Process { $script:busy }
function Start-Service { param($Name)
  if ($Name -ne 'OpenRGB') { throw 'unexpected service' }
  $script:starts++
}
function Get-CimInstance { param($ClassName,$Filter)
  if ($ClassName -eq 'Win32_OperatingSystem') {return @{LastBootUpTime=[datetime]'2025-01-01'}}
  if ($ClassName -ne 'Win32_Service' -or $Filter -ne "Name='OpenRGB'") {throw 'unexpected WMI query'}
  @{ProcessId=$script:owner}
}
function Get-NetTCPConnection {param($LocalPort,$State)
  if ($LocalPort -ne 6742 -or $State -ne 'Listen') {throw 'wrong listener'}
  $script:polls++
  if ($scenario -eq 'timeout' -or ($scenario -eq 'late' -and $polls -lt 3)) {return}
  if ($scenario -eq 'foreign') {return @{OwningProcess=900}}
  if ($scenario -eq 'lost' -and $restarts) {return}
  [pscustomobject]@{OwningProcess=$script:owner}
}
function Restart-Service { param($Name)
  if ($Name -ne 'OpenRGB' -or $values.BoardBoot -notlike '*,waiting' -or $polls -lt 2) {throw 'unprotected restart'}
  $script:restarts++
  if ($scenario -eq 'refused') {throw 'restart refused'}
  if ($scenario -ne 'unchanged') {$script:owner++}
}
function Start-Sleep { param($Seconds)
  if ($Seconds -eq 2) {return}
  if ($script:starts -and $scenario -eq 'replaced') {$script:owner++}
  if ($script:starts -and $scenario -eq 'revoked') {$script:values.Clear()}
  if ($Seconds -ne 5) {throw 'wrong interval'}
  $script:sleeps++
}
function Get-PnpDevice {
  $script:reads++
  if ($script:scenario -eq 'empty') {return}
  [pscustomobject]@{InstanceId='USB\HUB';Status='OK'}
  if ($script:scenario -eq 'missing') {return}
  $id = 'USB\VID_048D&PID_5711'
  if ($script:scenario -eq 'moving') {$id += $script:reads}
  if ($script:scenario -eq 'change' -and $script:reads -gt 1) {$id += 'new'}
  $health = if ($script:scenario -eq 'error') {'Error'} else {'OK'}
  [pscustomobject]@{InstanceId=$id;Status=$health}
}
$source=Get-Content -Raw (Join-Path $PSScriptRoot 'service.ps1')
$source=$source.Replace("Join-Path ([Environment]::SystemDirectory) 'sc.exe'","'MockService'").Replace('[Environment]::SystemDirectory','[Environment]::CurrentDirectory').Replace('exit 0','return')
if($source -notmatch 'MockService'){throw 'mock not in place'}
$scriptblock=[scriptblock]::Create($source)
$policy='adaptive'
& $scriptblock
& $scriptblock
if ($script:start -ne 2 -or !$script:delayed -or $values.PreviousStart -ne 'delayed-auto' -or $values.USBStartup -ne 2 -or $task.Triggers[0].Delay -ne 'PT20S') {throw 'adaptive'}
$arg=$task.Actions[0].Arguments
if ($arg -notmatch '(?s)^-NoProfile -NonInteractive -Command "([^"]+)"$') {throw 'unexpected action'}
$action=[scriptblock]::Create($Matches[1])
function Check-Startup($case,$expected,$waits) {
  $script:scenario=$case
  $script:status=if ($case -eq 'pending') {'StartPending'} else {'Stopped'}
  $script:busy=$case -eq 'busy'
  $script:starts=$script:sleeps=$script:reads=$script:restarts=$script:polls=0
  $script:owner=101
  & $action
  if ($starts -ne $expected -or $sleeps -ne $waits) {throw "$case started $starts times after $sleeps waits"}
}
Check-Startup stable 1 2
Check-Startup change 1 3
Check-Startup missing 0 8
Check-Startup moving 0 8
Check-Startup error 0 8
Check-Startup empty 0 8
Check-Startup pending 0 0
Check-Startup busy 0 0
$policy='guarded'
$script:scenario='missing'
# Registration can run without USB access. Execution still requires a healthy IT5711.
$script:reads=0
& $scriptblock
if ($script:reads) {throw 'guarded activation queried USB'}
$script:scenario='stable'
if ($values.USBStartup -ne 3 -or $values.PreviousStart -ne 'delayed-auto') {throw 'upgrade'}
Check-Startup busy 0 0
Check-Startup pending 0 0
Check-Startup missing 0 8
if ($values.BoardBoot -or $values.LastGuardedBoot) {throw 'external service touched'}
function Check-Guard($case,$startsExpected,$waitsExpected,$count,$phase) {
  $values.Remove('LastGuardedBoot')
  $values.Remove('BoardBoot')
  try {Check-Startup $case $startsExpected $waitsExpected} catch {
    if ($case -ne 'refused' -or $_.Exception.Message -ne 'restart refused') {throw}
  }
  if ($restarts -ne $count -or $values.BoardBoot -notlike ('*,' + $phase)) {throw "$case restarted $restarts times, state $($values.BoardBoot)"}
}
Check-Guard stable 1 3 1 ready
Check-Startup sameboot 0 2
if ($restarts -or $values.BoardBoot -notlike '*,ready') {throw 'second logon'}
Check-Guard late 1 3 1 ready
Check-Guard race 0 2 0 skipped
Check-Guard timeout 1 2 0 failed
Check-Guard foreign 1 2 0 failed
Check-Guard replaced 1 3 0 failed
Check-Guard refused 1 3 1 failed
Check-Guard unchanged 1 3 1 failed
Check-Guard lost 1 3 1 failed
$values.Remove('LastGuardedBoot')
Check-Startup revoked 1 3
if ($restarts -or $values.Count) {throw 'revocation'}
& $scriptblock
Check-Guard stable 1 3 1 ready
$policy='restore'
& $scriptblock
if ($task -or $values.Count -or $command -ne 'delayed-auto'){throw 'restore'}
Check-Startup cancelled 0 0
$script:scenario='missing'
$policy='adaptive'
& $scriptblock
Check-Startup missing 1 2
$policy='delayed'
& $scriptblock
if ($task -or $values.Count -or $script:delayed -ne 1){throw 'delayed'}
# Replace the original task without leaving the service in manual mode.
$script:task = [pscustomobject]@{Description='PrismRGB 1 - OpenRGB logon'}
$script:values.PreviousStart = 'auto'
$script:start = 3
$script:delayed = 0
$policy='adaptive'
& $scriptblock
if ($script:start -ne 2 -or !$script:delayed -or $task.Triggers[0].Delay -ne 'PT20S') {throw 'legacy migration'}
$policy='restore'
& $scriptblock
if ($task -or $values.Count -or $command -ne 'auto') {throw 'original startup lost'}
$script:bad=$true
$policy='adaptive'
$failed=$false
try {& $scriptblock} catch {$failed=$true}
if (!$failed -or $task -or $values.USBStartup -or $command -ne 'delayed-auto'){throw 'rollback'}
'OK - adaptive startup, stable and changing USB, service races, restore, rollback'
