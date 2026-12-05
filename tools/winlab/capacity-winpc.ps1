# Owner-activity guard for the Windows PC (card venuslab): prints one line, exit 0 = free, 75 = the owner is using the PC (start nothing).
$ProgressPreference = 'SilentlyContinue'
# Busy when: a process with a visible window in the interactive session used more than 15 percent of one core in 3 s (a game, a
# foreground app; the terminal, the shell, the explorer and the WSL VM are ignored), or non-WSL CPU is above 40 percent of the PC,
# or the 3D engine of the GPU is above 25 percent, or free Windows RAM is below 8 GB.
$ign = 'explorer','WindowsTerminal','powershell','pwsh','conhost','cmd','sshd','vmmem','vmmemWSL','wslhost','wsl','wslservice','ShellExperienceHost','SearchHost','StartMenuExperienceHost','TextInputHost','ApplicationFrameHost','SystemSettings','LockApp','Idle','System'
$n = [Environment]::ProcessorCount
function snap { $h=@{}; Get-Process | ForEach-Object { try { $h[$_.Id] = @($_.Name, $_.CPU, $_.MainWindowHandle, $_.SessionId) } catch {} }; $h }
$a = snap; Start-Sleep -Seconds 3; $b = snap
$other = 0.0; $fg = ''
foreach ($k in $b.Keys) {
  if (-not $a.ContainsKey($k)) { continue }
  $d = ($b[$k][1] - $a[$k][1]) / 3.0; if ($d -lt 0 -or $null -eq $d) { continue }
  $nm = $b[$k][0]
  if ($ign -contains $nm) { continue }
  $other += $d
  if ($b[$k][2] -ne 0 -and $b[$k][3] -ne 0 -and $d -gt 0.15) { $fg = "$nm=$([int](100*$d))%" }
}
$otherPct = [int](100 * $other / $n)
$gpu = 0
try { $gpu = [int]((Get-Counter '\GPU Engine(*engtype_3D)\Utilization Percentage' -ErrorAction Stop).CounterSamples | Measure-Object CookedValue -Sum).Sum } catch {}
$free = [int]((Get-CimInstance Win32_OperatingSystem).FreePhysicalMemory / 1048576)
$why = ''
if ($fg) { $why += " foreground app $fg;" }
if ($otherPct -gt 40) { $why += " non-WSL cpu $otherPct% > 40%;" }
if ($gpu -gt 25) { $why += " gpu3d $gpu% > 25%;" }
if ($free -lt 8) { $why += " free ram $free GB < 8 GB;" }
if ($why) { "winpc busy:$why"; exit 75 }
"winpc ok: non-WSL cpu $otherPct%, gpu3d $gpu%, free ram $free GB, $n logical cores"; exit 0
