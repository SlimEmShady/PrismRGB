# Only the fixed, embedded policy and an allowlisted mode are substituted by Go.
$ErrorActionPreference = 'Stop'
$body = @'
$policy = '__MODE__'
$stage = 42
try {
__POLICY__
} catch {exit $stage}
exit 0
'@
# Keep both command lines and the task action short. The embedded script uses
# single quotes so there is no second layer of Windows argument escaping.
$lines = foreach ($line in $body.Split([char]10)) {
    $text = $line.Trim()
    if ($text -and !$text.StartsWith('#')) {$text}
}
$body = $lines -join [char]10
if ($body.Contains([char]34)) {exit 42}
$arguments = '-NoProfile -NonInteractive -Command ' + [char]34 + $body + [char]34
try {
    $p = Start-Process -FilePath (Join-Path $PSHOME 'powershell.exe') -ArgumentList $arguments -WindowStyle Hidden -Verb RunAs -Wait -PassThru
    exit $p.ExitCode
} catch {
    $err = $_.Exception
    while ($err) {
        if ($err.NativeErrorCode -eq 1223) {exit 41}
        $err = $err.InnerException
    }
    exit 42
}
