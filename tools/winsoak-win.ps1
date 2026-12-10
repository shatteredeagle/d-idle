# Windows side of tools/winsoak.sh (card winsmoke): starts the bundle, samples it, stops it. Runs on the test PC, as the owner,
# from a scheduled task (an ssh session's children die with the session). Writes the SAME samples.log lines as tools/macsoak.sh,
# so `tools/macsoak.sh --verdict-only DIR` on the head box judges the folder. No token and no credential is ever written.
# U: written without a Windows shell to test against; the first live run (docs/probes/windows-smoke-2026-12-09.md) is its test.
param(
  [Parameter(Mandatory)][string]$Bundle,   # folder holding didle.exe
  [Parameter(Mandatory)][string]$Game,     # game folder (copy of the owner's 1.14d files)
  [Parameter(Mandatory)][string]$Out,      # folder for samples.log
  [string]$Name = 'Winsoak', [string]$Class = 'Sorceress',
  [int]$Samples = 30, [int]$Interval = 60, [int]$Settle = 45
)
$ErrorActionPreference = 'Continue'
$didle = Join-Path $Bundle 'didle.exe'
$data = Join-Path $Bundle 'data'
$log = Join-Path $Out 'samples.log'
New-Item -ItemType Directory -Force $Out | Out-Null
function Note([string]$m) { Add-Content -LiteralPath $log -Value ("{0} {1}" -f (Get-Date -Format 'yyyy-MM-dd HH:mm:ss'), $m) -Encoding ASCII }
function Epoch { [int][double]::Parse((Get-Date -UFormat %s)) }
function Jv([string]$text, [string]$key) { if ($text -match ('"' + $key + '": *"?([^",}]*)')) { $Matches[1] } else { '' } }
function InBundle { Get-CimInstance Win32_Process | Where-Object { $_.ExecutablePath -and $_.ExecutablePath.StartsWith($Bundle, [StringComparison]::OrdinalIgnoreCase) } }
function Token($dash) {
  if ($dash -match '[?&]t=([^&" ]+)') { return $Matches[1] }
  $f = Join-Path $data 'watch.token'
  if (Test-Path $f) { return ((Get-Content -LiteralPath $f -TotalCount 1) -replace '\s', '') }
  ''
}
function Api([string]$method, [int]$port, [string]$path, [string]$dash) {
  $h = @{ Authorization = "Bearer $(Token $dash)"; Origin = "http://127.0.0.1:$port" }
  try { (Invoke-WebRequest -UseBasicParsing -TimeoutSec 10 -Method $method -Headers $h -Uri "http://127.0.0.1:$port$path").Content } catch { $null }
}
function BotLogDir {
  $f = Get-ChildItem -Path (Join-Path $data 'instances') -Recurse -Filter 'bot.log' -ErrorAction SilentlyContinue | Sort-Object LastWriteTime -Descending | Select-Object -First 1
  if ($f) { $f.DirectoryName }
}
function AllLogText($ld) { Get-ChildItem -Path $ld -Filter '*.log*' -ErrorAction SilentlyContinue | ForEach-Object { Get-Content -LiteralPath $_.FullName -ErrorAction SilentlyContinue } }

Set-Content -LiteralPath $log -Value '' -Encoding ASCII
(& $didle --version | Select-Object -First 1) | ForEach-Object { Add-Content -LiteralPath $log -Value $_ -Encoding ASCII }
Note "start: $Name $Class game=$Game plan=default"
Note "start ts=$(Epoch)"
# an extracted zip has no stop file; the data folder is the bundle's own (--data), never the owner's Documents
$startOut = & $didle --background --game $Game --name $Name --class $Class --data $data 2>&1
$startOut | ForEach-Object { Add-Content -LiteralPath $log -Value ($_ -replace '([?&]t=)[^&" ]+', '${1}REDACTED') -Encoding ASCII }
if ($LASTEXITCODE -ne 0) { Note 'start failed'; exit 1 }
$brFile = Join-Path $Out 'br.first'
$flagsWanted = @('--vault-pay', '--read-combat', '--item-verbs')
for ($i = 1; $i -le $Samples; $i++) {
  Start-Sleep -Seconds $Interval
  Note "sample $i of $Samples"
  $st = (& $didle status --json 2>&1) -join "`n"
  Add-Content -LiteralPath $log -Value ($st -replace '([?&]t=)[^&" ]+', '${1}REDACTED') -Encoding ASCII
  $procs = @(InBundle)
  if ($procs.Count -gt 0) {
    foreach ($p in $procs) {
      $gp = Get-Process -Id $p.ProcessId -ErrorAction SilentlyContinue
      $rss = if ($gp) { [int]($gp.WorkingSet64 / 1KB) } else { 0 }
      $base = [IO.Path]::GetFileNameWithoutExtension($p.ExecutablePath)   # no .exe, so macsoak's /d2d$ rule matches
      Add-Content -LiteralPath $log -Value ("{0} {1} {2} {3}/{4}" -f $p.ProcessId, $rss, '0', ($Bundle -replace '\\', '/'), $base) -Encoding ASCII
    }
  } else { Note 'no bundle process' }
  Note "status level=$(Jv $st 'level') attention=$(Jv $st 'attention')"
  $ld = BotLogDir; $prog = ''; $rel = 0; $lkb = ''
  if ($ld) {
    $m = Get-Content -LiteralPath (Join-Path $ld 'bot.log') -ErrorAction SilentlyContinue | Where-Object { $_ -match '"msg":"minute"' } | Select-Object -Last 1
    if ($m) { $prog = "clvl=$(Jv $m 'clvl') area=$(Jv $m 'area') kills=$(Jv $m 'kills') deaths=$(Jv $m 'deaths') xp=$(Jv $m 'xp')" }
    $txt = @(AllLogText $ld)
    $rel = @($txt | Where-Object { $_ -match 'relaunch reason=' }).Count
    $lkb = [int]((Get-ChildItem -Path $ld -Recurse -File -ErrorAction SilentlyContinue | Measure-Object Length -Sum).Sum / 1KB)
  }
  Note ("progress ts=$(Epoch) " + $(if ($prog) { $prog } else { 'unavailable' }))
  $freeMB = [int]((Get-PSDrive -Name ($Bundle.Substring(0, 1))).Free / 1MB)
  Note "disk datafreeMB=$freeMB homefreeMB=$freeMB logkb=$(if ($lkb -ne '') { $lkb } else { 'unknown' })"
  # plan line from GET /api/hero/build on the watch port (token from the status link or watch.token; never written)
  $dash = Jv $st 'dashboard'; $wp = if ($st -match '"Watch": *(\d+)') { [int]$Matches[1] } else { 0 }
  $planLine = 'unavailable'
  if ($wp -gt 0) {
    $b = Api 'GET' $wp '/api/hero/build' $dash
    if ($b) {
      $stt = if ($b -match '"state": *\{([^}]*)\}') { $Matches[1] } else { '' }
      $un = if ($b -match '"unspent": *\{([^}]*)\}') { $Matches[1] } else { '' }
      $src = Jv $stt 'source'
      if ((Jv $stt 'locked') -eq 'true') { if ($src -ne 'default') { $src = 'chosen' } } else { $src = 'none' }
      $planLine = "name=$(Jv $stt 'build') source=$src stat=$(Jv $un 'stat') skill=$(Jv $un 'skill')"
    }
  }
  Note "plan $planLine ts=$(Epoch)"
  $d2d = @($procs | Where-Object { $_.Name -eq 'd2d.exe' })
  Note "d2d pids=$($d2d.Count) relaunch total=$rel"
  # tripwire inputs, same names as macsoak; an empty value stays empty so the checkpoint fails closed
  $aa = ''; $mc = ''; $df = ''
  if ($ld) {
    $txt = @(AllLogText $ld)
    if (-not (Test-Path $brFile) -and ($txt | Where-Object { $_ -match 'blood raven: attempt [0-9]+/[0-9]+ end\(killed\)|merc: claiming the free rogue' })) { Set-Content -LiteralPath $brFile -Value (Epoch) -Encoding ASCII }
    $aa = @($txt | Where-Object { $_ -match 'auto-alloc: clvl' }).Count
    $ze = $txt | Where-Object { $_ -match '"msg":"zone entry"' } | Select-Object -Last 1
    if ($ze) { $mc = Jv $ze 'merc'; $df = Jv $ze 'def' }
  }
  $fl = @(); $args_ = ($d2d | ForEach-Object { $_.CommandLine }) -join ' '
  foreach ($f in $flagsWanted) { if ($args_ -like "*$f*") { $fl += $f } }
  $br = if (Test-Path $brFile) { (Get-Content -LiteralPath $brFile -TotalCount 1) } else { '' }
  $meas = if ($env:D2BOT_RUN) { 1 } else { 0 }
  Note "trip ts=$(Epoch) autoalloc=$aa merc=$mc def=$df br=$br measured=$meas flags=$($fl -join ',')"
  if (Test-Path (Join-Path $Out 'stop.now')) { Note 'stop requested by the head box'; break }
}
Note 'stopping'
& $didle stop 2>&1 | ForEach-Object { Add-Content -LiteralPath $log -Value ([string]$_) -Encoding ASCII }  # not *>>: that writes UTF-16 into an ASCII file
Note "stop exit $LASTEXITCODE"
Start-Sleep -Seconds $Settle
# the tray helper (`didle.exe --data D tray run`) stays by design on every platform (cmd/didlebundle/tray_model.go Persistent=true; V on
# Windows, docs/probes/windows-smoke-0.1.6-2026-12-10.md); macsoak's verdict ignores a ' tray run' line the same way
$left = @(InBundle | Where-Object { $_.CommandLine -notmatch ' tray run\s*$' })
if ($left.Count -gt 0) { $left | ForEach-Object { Add-Content -LiteralPath $log -Value ("{0} {1}" -f $_.ProcessId, $_.CommandLine) -Encoding ASCII } } else { Note 'after stop: no bundle process left' }
$ld = BotLogDir
if ($ld) { Get-ChildItem -Path $ld -Filter 'bot.log*' | ForEach-Object { Copy-Item -LiteralPath $_.FullName -Destination (Join-Path $Out ('d2bot.' + ($_.Name -replace '^bot\.', ''))) -ErrorAction SilentlyContinue } }
Set-Content -LiteralPath (Join-Path $Out 'done') -Value (Epoch) -Encoding ASCII
