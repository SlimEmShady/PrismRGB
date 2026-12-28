# Mock Task Scheduler, registry and service operations. No elevated access needed.
$ErrorActionPreference='Stop'
$script:task=$null
$script:record=$null
$script:start=2
$script:delayed=1
$script:bad=$false
$script:command=$null
function Get-ScheduledTask { $script:task }
function Get-ItemPropertyValue { $script:record }
function Get-ItemProperty { @{Start=$script:start;DelayedAutoStart=$script:delayed} }
function New-Item {}
function New-ItemProperty { param($Value) $script:record=$Value }
function Remove-ItemProperty { $script:record=$null }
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
  $script:command=$args[3]
  if($args[0] -ne 'config' -or $args[1] -ne 'OpenRGB' -or $args[2] -ne 'start='){throw 'unexpected command'}
  if ($script:command -eq 'demand') {$script:start=3} else {$script:start=2}
  $script:delayed=[int]($script:command -eq 'delayed-auto')
  $global:LASTEXITCODE=0
}
$source=Get-Content -Raw (Join-Path $PSScriptRoot 'service.ps1')
$source=$source.Replace("Join-Path ([Environment]::SystemDirectory) 'sc.exe'","'MockService'").Replace('exit 0','return')
if($source -notmatch 'MockService'){throw 'mock not in place'}
$scriptblock=[scriptblock]::Create($source)
$policy='fast'
& $scriptblock
& $scriptblock
if ($script:start -ne 3 -or $script:record -ne 'delayed-auto' -or $script:task.Triggers[0].Delay -ne 'PT10S'){throw 'fast'}
$policy='restore'
& $scriptblock
if ($script:task -or $script:record -or $script:command -ne 'delayed-auto'){throw 'restore'}
$policy='fast'
& $scriptblock
$policy='delayed'
& $scriptblock
if ($script:task -or $script:record -or $script:command -ne 'delayed-auto' -or $script:start -ne 2 -or $script:delayed -ne 1){throw 'delayed'}
$script:bad=$true
$policy='fast'
$failed=$false
try {& $scriptblock} catch {$failed=$true}
if (!$failed -or $script:task -or $script:record -or $script:command -ne 'delayed-auto'){throw 'rollback'}
'OK - fast, idempotence, restore, rollback'
