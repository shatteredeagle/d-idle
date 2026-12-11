# Portable shims so the lab shell tools run on Linux (GNU) and macOS (BSD) alike. Source it; it defines functions only.
# Linux behaviour is unchanged: each helper execs the GNU tool when it exists and falls back to perl or python3 -I otherwise.
# PT_FORCE_FALLBACK=1 makes every helper take its fallback path (tests use it on Linux).
#   pt_timeout [-k SECS] SECS CMD...   EXECS timeout/gtimeout, else a perl one-liner (forwards TERM); exit 124 on timeout, like GNU.
#                                      Like pt_setsid it replaces the calling shell: use `pt_timeout ... &` or `( pt_timeout ... )`, so $! is the timeout itself
#   pt_date [-d SPEC] [+FMT]           GNU date, else python3 -I (PT_NOW=EPOCH is its fake clock); SPEC: @EPOCH, today|tomorrow|yesterday [HH:MM], HH:MM, [YYYY-MM-DD] [today|tomorrow|yesterday] [HH:MM]
#   pt_setsid CMD...                   EXECS setsid (else perl POSIX::setsid + exec), replacing the calling shell: call it as `pt_setsid cmd &`
#                                      or in a subshell so $! is the new session leader; the caller must not be a group leader
#   pt_starttime PID                   a stable token for "this incarnation of PID" (/proc starttime, else ps lstart with _ for blanks)
#   pt_nproc                           nproc, else getconf _NPROCESSORS_ONLN / sysctl -n hw.ncpu

_pt_gnu() { [ -z "${PT_FORCE_FALLBACK:-}" ] && command -v "$1" >/dev/null 2>&1; }

pt_timeout() {
	if _pt_gnu timeout; then exec timeout "$@"; fi
	if _pt_gnu gtimeout; then exec gtimeout "$@"; fi
	local k=0
	if [ "${1:-}" = -k ]; then k=$2; shift 2; fi
	local secs=$1; shift
	exec perl -e '
		my ($secs, $k, @cmd) = @ARGV;
		my $pid = fork(); die "fork: $!" unless defined $pid;
		if (!$pid) { exec @cmd or do { print STDERR "pt_timeout: cannot run $cmd[0]\n"; exit 127 } }
		my $to = 0;
		$SIG{TERM} = sub { kill "TERM", $pid; waitpid($pid, 0); exit 143 };
		$SIG{ALRM} = sub { $to = 1; kill "TERM", $pid; if ($k > 0) { $SIG{ALRM} = sub { kill "KILL", $pid }; alarm $k } };
		alarm $secs if $secs > 0;
		waitpid($pid, 0);
		my $st = $?;
		exit 124 if $to;
		exit($st & 127 ? 128 + ($st & 127) : $st >> 8);
	' -- "$secs" "$k" "$@"
}

pt_date() {
	if _pt_gnu date && date --version >/dev/null 2>&1; then date "$@"; return; fi
	python3 -I -c '
import sys, os, time, re, datetime
a = sys.argv[1:]
spec = None; fmt = None
i = 0
while i < len(a):
    if a[i] == "-d": spec = a[i + 1]; i += 2
    elif a[i].startswith("+"): fmt = a[i][1:]; i += 1
    else: sys.exit("pt_date: unsupported argument " + a[i])
time.tzset()
now = int(os.environ.get("PT_NOW") or time.time())
if fmt is None: fmt = "%a %b %e %H:%M:%S %Z %Y"
if spec is None: t = now
elif re.fullmatch(r"@-?\d+", spec): t = int(spec[1:])
else:
    m = re.fullmatch(r"(?:(\d{4})-(\d\d)-(\d\d))?\s*(today|tomorrow|yesterday)?\s*(?:(\d{1,2}):(\d\d))?", spec.strip())
    if not m or not spec.strip(): sys.exit("pt_date: invalid date \x27%s\x27" % spec)
    y, mo, d, rel, hh, mm = m.groups()
    n = time.localtime(now)
    day = datetime.date(int(y), int(mo), int(d)) if y else datetime.date(n.tm_year, n.tm_mon, n.tm_mday)
    if rel == "tomorrow": day += datetime.timedelta(days=1)
    elif rel == "yesterday": day -= datetime.timedelta(days=1)
    if hh is not None: h, mi, sec = int(hh), int(mm), 0
    elif y: h, mi, sec = 0, 0, 0
    else: h, mi, sec = n.tm_hour, n.tm_min, n.tm_sec
    t = time.mktime((day.year, day.month, day.day, h, mi, sec, 0, 0, -1))
print(time.strftime(fmt, time.localtime(t)))
' "$@"
}

pt_setsid() {
	if _pt_gnu setsid; then exec setsid "$@"; fi
	exec perl -MPOSIX -e 'POSIX::setsid() or die "setsid: $!"; exec @ARGV or die "exec: $!"' -- "$@"
}

pt_starttime() {
	local s
	if [ -z "${PT_FORCE_FALLBACK:-}" ] && [ -r "/proc/$$/stat" ]; then
		s=$(cat "/proc/$1/stat" 2>/dev/null) || return 1; s=${s##*) }; set -- $s; echo "${20}"
	else
		s=$(LC_ALL=C ps -o lstart= -p "$1" 2>/dev/null) || return 1; [ -n "$s" ] || return 1; echo "${s// /_}"
	fi
}

pt_nproc() { if _pt_gnu nproc; then nproc; else getconf _NPROCESSORS_ONLN 2>/dev/null || sysctl -n hw.ncpu; fi; }
