package d2dctl

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
)

func siteHere() string { return site() }

// The label is symbolised once per pc, and equals the uncached walk.
func TestSiteCachedOncePerPC(t *testing.T) {
	uncached := func() string {
		var pcs [32]uintptr
		n := runtime.Callers(2, pcs[:])
		frames := runtime.CallersFrames(pcs[:n])
		for {
			f, more := frames.Next()
			if !strings.Contains(f.Function, "/d2dctl.") && f.Function != "" {
				fn := f.Function
				return fmt.Sprintf("%s:%d", fn[strings.LastIndex(fn, "/")+1:], f.Line)
			}
			if !more {
				return "?"
			}
		}
	}
	var first string
	m0 := -1
	for i := 0; i < 51; i++ {
		got := siteHere()
		if i == 0 {
			first = got
		} else if got != first {
			t.Fatalf("label changed: %q vs %q", got, first)
		}
		siteMu.RLock()
		m := siteMiss
		siteMu.RUnlock()
		if i == 0 {
			m0 = m // the loop's own call site is symbolised on iteration 0, never again
		} else if m != m0 {
			t.Fatalf("iteration %d symbolised %d more pcs", i, m-m0)
		}
	}
	if want := uncached(); !chainOn && first != want {
		t.Fatalf("cached %q, uncached %q", first, want)
	}
}

func BenchmarkSite(b *testing.B) {
	for i := 0; i < b.N; i++ {
		siteHere()
	}
}
