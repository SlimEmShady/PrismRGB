# Only embedded constants are passed to this script. No path from the web UI is used.
$ErrorActionPreference = 'Stop'
$taskName = 'PrismRGB-OpenRGB-Logon'
$key = 'HKLM:\SOFTWARE\PrismRGB'
$serviceKey = 'HKLM:\SYSTEM\CurrentControlSet\Services\OpenRGB'
$sc = Join-Path ([Environment]::SystemDirectory) 'sc.exe'
$marker = 'PrismRGB 1 - OpenRGB logon'
function Set-ServicePolicy([string]$Policy) {
    if ($Policy -notin @('auto','delayed-auto','demand')) {throw 'Mode de lancement inconnu'}
    & $sc config OpenRGB start= $Policy | Out-Null
    if ($LASTEXITCODE -ne 0) {throw ('sc.exe ' + $LASTEXITCODE)}
}
$old = Get-ItemPropertyValue -Path $key -Name PreviousStart -ErrorAction SilentlyContinue
$task = Get-ScheduledTask -TaskPath '\' -TaskName $taskName -ErrorAction SilentlyContinue
if ($task -and $task.Description -ne $marker) {throw 'Nom de tâche déjà utilisé'}
if ($policy -eq 'restore' -or $policy -eq 'delayed') {
    if (Test-Path $serviceKey) {
        if ($policy -eq 'delayed') {Set-ServicePolicy 'delayed-auto'}
        elseif ($old) {Set-ServicePolicy $old}
    }
    if ($task) {Unregister-ScheduledTask -TaskPath '\' -TaskName $taskName -Confirm:$false}
    Remove-ItemProperty -Path $key -Name PreviousStart -ErrorAction SilentlyContinue
    exit 0
}
if ($policy -ne 'fast') {throw 'Option inconnue'}
$service = Get-ItemProperty $serviceKey
if ($service.Start -notin @(2,3)) {throw 'Service absent ou désactivé'}
if (!$old) {
    $old = if ($service.Start -eq 3) {'demand'} elseif ($service.DelayedAutoStart -eq 1) {'delayed-auto'} else {'auto'}
    New-Item -Path $key -Force | Out-Null
    New-ItemProperty -Path $key -Name PreviousStart -PropertyType String -Value $old -Force | Out-Null
}
# System task executes only the OS service controller with fixed arguments.
$trigger = New-ScheduledTaskTrigger -AtLogOn
$trigger.Delay = 'PT10S'
$action = New-ScheduledTaskAction -Execute $sc -Argument 'start OpenRGB'
$principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-18' -LogonType ServiceAccount -RunLevel Highest
$options = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -StartWhenAvailable -ExecutionTimeLimit (New-TimeSpan -Minutes 2)
try {
    Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Description $marker -Trigger $trigger -Action $action -Principal $principal -Settings $options -Force | Out-Null
    $check = Get-ScheduledTask -TaskName $taskName -TaskPath '\'
    if ($check.Triggers[0].Delay -ne 'PT10S' -or $check.Actions[0].Execute -ne $sc -or $check.Actions[0].Arguments -ne 'start OpenRGB') { throw 'Tâche non confirmée' }
    Set-ServicePolicy 'demand'
    if ((Get-ItemProperty $serviceKey).Start -ne 3) {throw 'Démarrage manuel non confirmé'}
} catch {
    if (!$task) {
        Set-ServicePolicy $old
        Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false -ErrorAction SilentlyContinue
        Remove-ItemProperty -Path $key -Name PreviousStart -ErrorAction SilentlyContinue
    }
    throw
}
