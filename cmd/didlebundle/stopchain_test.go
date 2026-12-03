package main

import (
	"os"
	"regexp"
	"strconv"
	"testing"
	"time"

	"d2lod-bot/internal/bot"
)

// The stop chain (supervise.go): bot worst case < supervisor wait < launcher grace, and the supervisor's wait in
// cmd/d2bot is the one this file mirrors (that file is not ours to import, so its literal is read).
func TestStopChain(t *testing.T) {
	src, err := os.ReadFile("../d2bot/supervise.go")
	if err != nil {
		t.Skip("cmd/d2bot not next to this package")
	}
	m := regexp.MustCompile(`time\.After\((\d+) \* time\.Second\)`).FindSubmatch(src)
	if m == nil {
		t.Fatal("the supervisor's kill timeout is no longer a time.After(N * time.Second) in cmd/d2bot/supervise.go; update stopchain_test.go and SupervisorWait")
	}
	n, _ := strconv.Atoi(string(m[1]))
	if got := time.Duration(n) * time.Second; got != SupervisorWait {
		t.Errorf("cmd/d2bot waits %v for its worker, SupervisorWait is %v", got, SupervisorWait)
	}
	if !(bot.ShutdownWorstCase < SupervisorWait && SupervisorWait < DefaultGrace) {
		t.Errorf("chain broken: bot %v, supervisor %v, launcher grace %v", bot.ShutdownWorstCase, SupervisorWait, DefaultGrace)
	}
	if DefaultGrace+stopSlack <= SupervisorWait {
		t.Errorf("didle stop gives up before the launcher's own grace is over")
	}
}
