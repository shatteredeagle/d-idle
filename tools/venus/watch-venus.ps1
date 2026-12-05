# Owner watchdog for one lab job on the Windows PC (card venuslab). Started detached by tools/labvenus.sh (a CIM process, so it outlives the
# ssh session). Every 60 s it runs capacity-venus.ps1; after two busy answers in a row it stops the job (agentreap of the job's process
# group inside the distro) and notes it in the job's RUN.txt. It ends when the job has written its `rc` line, or after MaxSecs.
param([string]$Job, [string]$Distro, [string]$User, [string]$Dir, [int]$MaxSecs = 30000)
$ErrorActionPreference = 'SilentlyContinue'
$guard = Join-Path $Dir 'capacity-venus.ps1'
$log = Join-Path $Dir "watch-$Job.log"
$t0 = Get-Date; $bad = 0
function InDistro($cmd) { & wsl.exe -d $Distro -u $User -e bash -c $cmd 2>&1 }
while (((Get-Date) - $t0).TotalSeconds -lt $MaxSecs) {
  Start-Sleep -Seconds 60
  $done = InDistro "grep -q '^rc ' `$HOME/venuslab/runs/$Job/RUN.txt 2>/dev/null && echo done"
  if ("$done" -match 'done') { "$(Get-Date -Format s) job ended, watcher exits" | Out-File -Append $log; break }
  $v = & powershell.exe -NoProfile -ExecutionPolicy Bypass -File $guard 2>&1 | Select-Object -Last 1
  if ($LASTEXITCODE -eq 75) { $bad++ } else { $bad = 0 }
  if ($bad -ge 2) {
    "$(Get-Date -Format s) owner activity ($v): stopping $Job" | Out-File -Append $log
    InDistro "echo 'stopped: owner activity ($v)' >> `$HOME/venuslab/runs/$Job/RUN.txt; D2D_PROCS_DIR=`$HOME/venuslab/procs `$HOME/venuslab/tree/$Job/tools/agentreap.sh venuslab-$Job" | Out-Null
    break
  }
}
