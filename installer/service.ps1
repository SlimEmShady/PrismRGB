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
$stage = 43
# Windows PowerShell throws on an absent value even with SilentlyContinue.
# Read the key as a whole so optional properties can be missing on first use.
$saved = Get-ItemProperty -Path $key -ErrorAction SilentlyContinue
$old = $saved.PreviousStart
$task = Get-ScheduledTask -TaskPath '\' -TaskName $taskName -ErrorAction SilentlyContinue
$stage = 44
if ($task -and $task.Description -notin @($marker,'PrismRGB 1 - OpenRGB logon')) {throw 'Nom de tache deja utilise'}
if ($policy -eq 'restore' -or $policy -eq 'delayed') {
    $stage = 53
    if (Test-Path $serviceKey) {
        if ($policy -eq 'delayed') {Set-ServicePolicy 'delayed-auto'}
        elseif ($old) {Set-ServicePolicy $old}
    }
    if ($task) {Unregister-ScheduledTask -TaskPath '\' -TaskName $taskName -Confirm:$false}
    foreach ($field in 'USBStartup','PreviousStart','BoardBoot','LastGuardedBoot') {
        if ($null -ne $saved.$field) {Remove-ItemProperty -Path $key -Name $field}
    }
    exit 0
}
if ($policy -notin @('adaptive','guarded')) {throw 'Option inconnue'}
$stage = 45
$service = Get-ItemProperty $serviceKey
if ($service.Start -notin @(2,3)) {throw 'Service absent ou desactive'}

# A guarded task always requires a live IT5711 at logon. Activation must
# also work while the controller is asleep or not yet enumerated.
$stage = 46
$mode = 3
if ($policy -eq 'adaptive') {
    $devices = @(Get-PnpDevice -Class USB,HIDClass -PresentOnly)
    if (!$devices.Count) {throw 'Inventaire USB indisponible'}
    $priorMode = $saved.USBStartup
    $mode = if ($priorMode -in @(2,3) -or ($devices.InstanceId -like '*VID_048D&PID_5711*')) {2} else {1}
}
$stage = 47
if (!$old) {
    $old = if ($service.Start -eq 3) {'demand'} elseif ($service.DelayedAutoStart -eq 1) {'delayed-auto'} else {'auto'}
    if (!(Test-Path $key)) {New-Item -Path $key -Force | Out-Null}
    New-ItemProperty -Path $key -Name PreviousStart -PropertyType String -Value $old -Force | Out-Null
}

# This fixed action is stored in the task, never loaded from a user-writable file.
# Unavailable PnP data, unstable devices or a busy controller leave startup to Windows.
$guard = {
    $ErrorActionPreference = 'Stop'
    $key = 'HKLM:\SOFTWARE\PrismRGB'
    $saved = Get-ItemProperty -Path $key -ErrorAction SilentlyContinue
    $mode = $saved.USBStartup
    if ($mode -notin @(1,2,3)) {return}
    $stable = 0
    $previous = ''
    for ($i = 0; $i -lt 9; $i++) {
        if ($i) {Start-Sleep -Seconds 5}
        if ((Get-Service -Name OpenRGB).Status -ne 'Stopped') {return}
        if (Get-Process -Name OpenRGB -ErrorAction SilentlyContinue) {return}
        $devices = @(Get-PnpDevice -Class USB,HIDClass -PresentOnly)
        $ids = @($devices.InstanceId | Sort-Object)
        if (!$ids.Count -or ($devices | Where-Object { !$_.InstanceId -or $_.Status -ne 'OK' }) -or ($mode -in @(2,3) -and !($ids -like '*VID_048D&PID_5711*'))) {
            $stable = 0
            continue
        }
        $snapshot = $ids -join '|'
        if ($snapshot -ne $previous) {$stable = 0}
        $previous = $snapshot
        $stable++
        if ($stable -lt 3) {continue}
        if ((Get-ItemProperty -Path $key -ErrorAction SilentlyContinue).USBStartup -ne $mode) {return}
        $svc = Get-ItemProperty 'HKLM:\SYSTEM\CurrentControlSet\Services\OpenRGB'
        if ($svc.Start -ne 2 -or $svc.DelayedAutoStart -ne 1) {return}
        if ((Get-Service -Name OpenRGB).Status -ne 'Stopped') {return}
        if (Get-Process -Name OpenRGB -ErrorAction SilentlyContinue) {return}
        if ([Net.NetworkInformation.IPGlobalProperties]::GetIPGlobalProperties().GetActiveTcpListeners().Port -contains 6742) {return}
        if ($mode -ne 3) {
            Start-Service -Name OpenRGB
            return
        }

        # Only the task that wins the initial start may restart the service.
        # IgnoreNew serializes logons. Remember the attempt across later sessions.
        $boot = (Get-CimInstance -ClassName Win32_OperatingSystem).LastBootUpTime.Ticks
        if (!$boot -or $saved.LastGuardedBoot -eq $boot) {return}
        function Set-Phase($phase) {
            New-ItemProperty -Path $key -Name BoardBoot -PropertyType String -Value ($stamp + ',' + $phase) -Force | Out-Null
        }
        function Service-Id {
            (Get-CimInstance -ClassName Win32_Service -Filter 'Name=''OpenRGB''').ProcessId
        }
        function Wait-Listener($owner) {
            for ($n = 0; $n -lt 12; $n++) {
                if ((Service-Id) -ne $owner) {return $false}
                if ((Get-Service -Name OpenRGB).Status -eq 'Running') {
                    $listeners = @(Get-NetTCPConnection -LocalPort 6742 -State Listen -ErrorAction SilentlyContinue)
                    if ($listeners.Count) {return !($listeners | Where-Object { $_.OwningProcess -ne $owner })}
                }
                Start-Sleep -Seconds 2
            }
            return $false
        }
        $stamp = [string][DateTimeOffset]::UtcNow.ToUnixTimeMilliseconds()
        if ((Get-ItemProperty -Path $key -ErrorAction SilentlyContinue).USBStartup -ne 3) {return}
        New-ItemProperty -Path $key -Name LastGuardedBoot -PropertyType QWord -Value $boot -Force | Out-Null
        Set-Phase 'waiting'
        $result = 'failed'
        try {
            # Start-Service treats a concurrent start as success. sc.exe distinguishes it.
            & (Join-Path ([Environment]::SystemDirectory) 'sc.exe') start OpenRGB | Out-Null
            if ($LASTEXITCODE -ne 0) {$result = 'skipped'; return}
            $first = Service-Id
            if (!$first -or !(Wait-Listener $first)) {return}
            Start-Sleep -Seconds 5
            if ((Get-ItemProperty -Path $key -ErrorAction SilentlyContinue).USBStartup -ne 3) {return}
            if (!(Wait-Listener $first) -or (Service-Id) -ne $first) {return}
            Restart-Service -Name OpenRGB -ErrorAction Stop
            $second = Service-Id
            if ($second -and $second -ne $first -and (Wait-Listener $second)) {$result = 'ready'}
        } finally {
            if ((Get-ItemProperty -Path $key -ErrorAction SilentlyContinue).USBStartup -eq 3) {Set-Phase $result}
        }
        return
    }
}
$stage = 48
$trigger = New-ScheduledTaskTrigger -AtLogOn
$trigger.Delay = 'PT20S'
$exe = Join-Path ([Environment]::SystemDirectory) 'WindowsPowerShell\v1.0\powershell.exe'
$arguments = '-NoProfile -NonInteractive -Command ' + [char]34 + $guard.ToString().Trim() + [char]34
$action = New-ScheduledTaskAction -Execute $exe -Argument $arguments
$principal = New-ScheduledTaskPrincipal -UserId 'S-1-5-18' -LogonType ServiceAccount -RunLevel Highest
$options = New-ScheduledTaskSettingsSet -MultipleInstances IgnoreNew -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries -ExecutionTimeLimit (New-TimeSpan -Minutes 2)
try {
    $stage = 49
    if ($service.Start -ne 2 -or $service.DelayedAutoStart -ne 1) {Set-ServicePolicy 'delayed-auto'}
    $stage = 50
    Register-ScheduledTask -TaskName $taskName -TaskPath '\' -Description $marker -Trigger $trigger -Action $action -Principal $principal -Settings $options -Force | Out-Null
    $stage = 51
    $check = Get-ScheduledTask -TaskName $taskName -TaskPath '\'
    if ($check.Triggers[0].Delay -ne 'PT20S' -or $check.Actions[0].Execute -ne $exe -or $check.Actions[0].Arguments.Replace([string][char]13,'') -ne $arguments.Replace([string][char]13,'')) {
        throw 'Tache non confirmee'
    }
    $stage = 52
    New-ItemProperty -Path $key -Name USBStartup -PropertyType DWord -Value $mode -Force | Out-Null
    if ((Get-ItemProperty -Path $key -ErrorAction SilentlyContinue).USBStartup -ne $mode) {throw 'Mode non confirme'}
} catch {
    # Never leave a machine dependent on a broken or legacy logon task.
    Remove-ItemProperty -Path $key -Name USBStartup -ErrorAction SilentlyContinue
    Set-ServicePolicy 'delayed-auto'
    Unregister-ScheduledTask -TaskName $taskName -TaskPath '\' -Confirm:$false -ErrorAction SilentlyContinue
    throw
}
