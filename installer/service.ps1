# Embedded policy. No paths, executable names or arguments come from the browser.
$ErrorActionPreference = 'Stop'
$taskName = 'PrismRGB-OpenRGB-Logon'
$key = 'HKLM:\SOFTWARE\PrismRGB'
$serviceKey = 'HKLM:\SYSTEM\CurrentControlSet\Services\OpenRGB'
$sc = Join-Path ([Environment]::SystemDirectory) 'sc.exe'
$marker = 'PrismRGB 2 - OpenRGB logon'
function Set-ServicePolicy([string]$Policy) {
    if ($Policy -notin @('auto','delayed-auto','demand')) {throw 'Mode de lancement inconnu'}
    & $sc config OpenRGB start= $Policy | Out-Null
    if ($LASTEXITCODE -ne 0) {throw ('sc.exe ' + $LASTEXITCODE)}
    if ($Policy -eq 'delayed-auto') {
        $state = Get-ItemProperty $serviceKey
        if ($state.Start -ne 2 -or $state.DelayedAutoStart -ne 1) {throw 'Mode differe non confirme'}
    }
}
$old = Get-ItemPropertyValue -Path $key -Name PreviousStart -ErrorAction SilentlyContinue
$task = Get-ScheduledTask -TaskPath '\' -TaskName $taskName -ErrorAction SilentlyContinue
if ($task -and $task.Description -notin @($marker,'PrismRGB 1 - OpenRGB logon')) {throw 'Nom de tache deja utilise'}
if ($policy -eq 'restore' -or $policy -eq 'delayed') {
    if (Test-Path $serviceKey) {
        if ($policy -eq 'delayed') {Set-ServicePolicy 'delayed-auto'}
        elseif ($old) {Set-ServicePolicy $old}
    }
    if ($task) {Unregister-ScheduledTask -TaskPath '\' -TaskName $taskName -Confirm:$false}
    Remove-ItemProperty -Path $key -Name USBStartup,PreviousStart -ErrorAction SilentlyContinue
    exit 0
}
if ($policy -ne 'adaptive') {throw 'Option inconnue'}
$service = Get-ItemProperty $serviceKey
if ($service.Start -notin @(2,3)) {throw 'Service absent ou desactive'}

# Only remember whether the IT5711 was present, never device IDs or serial numbers.
$devices = @(Get-PnpDevice -Class USB,HIDClass -PresentOnly)
if (!$devices.Count) {throw 'Inventaire USB indisponible'}
$priorMode = Get-ItemPropertyValue -Path $key -Name USBStartup -ErrorAction SilentlyContinue
$requireITE = $priorMode -eq 2 -or [bool]($devices.InstanceId -like '*VID_048D&PID_5711*')
if (!$old) {
    $old = if ($service.Start -eq 3) {'demand'} elseif ($service.DelayedAutoStart -eq 1) {'delayed-auto'} else {'auto'}
    New-Item -Path $key -Force | Out-Null
    New-ItemProperty -Path $key -Name PreviousStart -PropertyType String -Value $old -Force | Out-Null
}

# This fixed action is stored in the task, never loaded from a user-writable file.
# Unavailable PnP data, unstable devices or a busy controller leave startup to Windows.
$guard = {
    $ErrorActionPreference = 'Stop'
    $key = 'HKLM:\SOFTWARE\PrismRGB'
    $mode = Get-ItemPropertyValue -Path $key -Name USBStartup
    if ($mode -notin @(1,2)) {return}
    $stable = 0
    $previous = ''
    for ($i = 0; $i -lt 9; $i++) {
        if ($i) {Start-Sleep -Seconds 5}
        if ((Get-Service -Name OpenRGB).Status -ne 'Stopped') {return}
        if (Get-Process -Name OpenRGB -ErrorAction SilentlyContinue) {return}
        $devices = @(Get-PnpDevice -Class USB,HIDClass -PresentOnly)
        $ids = @($devices.InstanceId | Sort-Object)
        if (!$ids.Count -or ($devices | Where-Object { !$_.InstanceId -or $_.Status -ne 'OK' }) -or ($mode -eq 2 -and !($ids -like '*VID_048D&PID_5711*'))) {
            $stable = 0
            continue
        }
        $snapshot = $ids -join '|'
        if ($snapshot -ne $previous) {$stable = 0}
        $previous = $snapshot
        $stable++
        if ($stable -lt 3) {continue}
        if ((Get-ItemPropertyValue -Path $key -Name USBStartup) -ne $mode) {return}
        $svc = Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Services\OpenRGB'
        if ($svc.Start -ne 2 -or $svc.DelayedAutoStart -ne 1) {return}
        if ((Get-Service -Name OpenRGB).Status -ne 'Stopped') {return}
        if (Get-Process -Name OpenRGB -ErrorAction SilentlyContinue) {return}
        if ([Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners().Port -contains 6742) {return}
        Start-Service -Name OpenRGB
        return
    }
}
$trigger = New-ScheduledTaskTrigger -AtLogOn
$trigger.Delay = 'PT20S'
$exe = Join-Path ([Environment]::SystemDirectory) 'WindowsPowerShell\v1.0\powershell.exe'
$arguments = '-NoProfile -NonInteractive -Command "' + $guard.ToString().Trim() + '"'
$action = New-ScheduledTaskAction -Execute $exe -Argument $arguments
$principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-18' -LogonType ServiceAccount -RunLevel Highest
$options = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 2)
try {
    Set-ServicePolicy 'delayed-auto'
    Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Description $marker -Trigger $trigger -Action $action -Principal $principal -Settings $options -Force | Out-Null
    $check = Get-ScheduledTask -TaskName $taskName -TaskPath '\'
    if ($check.Triggers[0].Delay -ne 'PT20S' -or $check.Actions[0].Execute -ne $exe -or $check.Actions[0].Arguments.Replace([string][char]13,'') -ne $arguments.Replace([string][char]13,'')) {
        throw 'Tache non confirmee'
    }
    $mode = if ($requireITE) {2} else {1}
    New-ItemProperty -Path $key -Name USBStartup -PropertyType DWord -Value $mode -Force | Out-Null
} catch {
    # Never leave a machine dependent on a broken or legacy logon task.
    Remove-ItemProperty -Path $key -Name USBStartup -ErrorAction SilentlyContinue
    Set-ServicePolicy 'delayed-auto'
    Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false -ErrorAction SilentlyContinue
    throw
}
